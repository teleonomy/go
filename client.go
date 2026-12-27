package teleonomy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const defaultBaseURL = "https://api.teleonomy.com"

// maxErrorBody bounds what is read of a refusal, which a proxy may have written.
const maxErrorBody = 1 << 20

// Config configures a [Client]. The zero value calls the production API
// without a token.
type Config struct {
	// Token is the bearer token sent with every request. It is omitted when empty.
	Token string

	// BaseURL is the API origin, https://api.teleonomy.com when empty. It must
	// be an HTTPS origin, or an HTTP origin on localhost, 127.0.0.1 or [::1].
	// Set it only to an origin you trust with the token.
	BaseURL string

	// HTTPClient sends the requests. NewClient copies it and leaves the original
	// unchanged. The copy refuses redirects whatever its CheckRedirect says.
	// When nil, requests use [http.DefaultTransport] and no timeout but the
	// context's.
	HTTPClient *http.Client
}

// NewClient returns a client for the API origin in config. It is safe for
// concurrent use.
func NewClient(config Config) (*Client, error) {
	origin, err := parseOrigin(config.BaseURL)
	if err != nil {
		return nil, err
	}
	for _, c := range []byte(config.Token) {
		if c <= ' ' || c > '~' {
			return nil, errors.New("teleonomy: the token contains a space, a control character or a non-ASCII character")
		}
	}
	httpClient := http.Client{}
	if config.HTTPClient != nil {
		httpClient = *config.HTTPClient
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return newClient(&transport{origin: origin, token: config.Token, http: httpClient}), nil
}

func parseOrigin(baseURL string) (string, error) {
	if baseURL == "" {
		return defaultBaseURL, nil
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		// The parse error repeats its input, which can hold a password.
		return "", errors.New("teleonomy: the base URL is not a valid URL")
	}
	host := u.Hostname()
	local := host == "localhost" || host == "127.0.0.1" || host == "::1"
	port, portErr := strconv.ParseUint(u.Port(), 10, 16)
	switch {
	case host == "", u.User != nil, u.Opaque != "",
		u.Path != "" && u.Path != "/", u.RawQuery != "", u.ForceQuery, u.Fragment != "",
		u.Scheme != "https" && (u.Scheme != "http" || !local),
		u.Port() != "" && (portErr != nil || port == 0):
		return "", errors.New("teleonomy: expected an HTTPS API origin or a local HTTP server")
	}
	return u.Scheme + "://" + strings.TrimSuffix(u.Host, ":"), nil
}

// transport holds what every service shares. It is not modified after
// NewClient returns.
type transport struct {
	origin string
	token  string
	http   http.Client
}

// request describes one request. path is the contract's path template, whose
// parameters ids fills in order.
type request struct {
	method string
	path   string
	ids    []string
	query  url.Values
	body   any

	// emptyBody accepts a successful response without a body, for a result
	// that has no fields.
	emptyBody bool
}

// call sends op and decodes its JSON object into a new T.
func call[T any](ctx context.Context, t *transport, op request) (*T, error) {
	status, data, err := t.send(ctx, op)
	if err != nil {
		return nil, err
	}
	result := new(T)
	if len(data) == 0 {
		if op.emptyBody {
			return result, nil
		}
		return nil, invalidResponse(status, nil)
	}
	err = json.Unmarshal(data, result)
	object := bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("{"))
	switch {
	case !object && json.Valid(data):
		return nil, invalidResponse(status, err)
	case err != nil:
		return nil, invalidResponse(0, err)
	}
	return result, nil
}

// callEmpty sends op, whose result has no fields.
func callEmpty(ctx context.Context, t *transport, op request) error {
	op.emptyBody = true
	_, err := call[struct{}](ctx, t, op)
	return err
}

// send returns the status and body of a 2xx response. It turns every other
// outcome into an error.
func (t *transport) send(ctx context.Context, op request) (int, []byte, error) {
	path, err := fillPath(op.path, op.ids)
	if err != nil {
		return 0, nil, err
	}
	target := t.origin + path
	if len(op.query) > 0 {
		target += "?" + op.query.Encode()
	}
	var body io.Reader
	if op.body != nil {
		data, err := json.Marshal(op.body)
		if err != nil {
			return 0, nil, fmt.Errorf("teleonomy: encode the request body: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, op.method, target, body)
	if err != nil {
		return 0, nil, fmt.Errorf("teleonomy: build the request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if t.token != "" {
		req.Header.Set("Authorization", "Bearer "+t.token)
	}
	if err := contextError(ctx); err != nil {
		return 0, nil, err
	}

	resp, err := t.http.Do(req)
	if err != nil {
		return 0, nil, requestError(ctx, err)
	}
	// The body was read, or its read error was returned. Closing adds nothing.
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return 0, nil, requestError(ctx, fmt.Errorf("refused a redirect (HTTP %d)", resp.StatusCode))
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		if err != nil {
			return 0, nil, requestError(ctx, err)
		}
		return 0, nil, httpError(resp.StatusCode, data)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, requestError(ctx, err)
	}
	return resp.StatusCode, data, nil
}

// fillPath puts ids into a path template. An ID is one path segment: it is
// refused if it could name another path, and otherwise percent-encoded, which
// also keeps a colon from selecting a custom method.
func fillPath(template string, ids []string) (string, error) {
	var path strings.Builder
	for _, id := range ids {
		before, rest, _ := strings.Cut(template, "{")
		name, after, _ := strings.Cut(rest, "}")
		if id == "" || id == "." || id == ".." || strings.ContainsAny(id, `\/?#`) {
			return "", fmt.Errorf("teleonomy: %q is not a resource ID for %s", id, name)
		}
		path.WriteString(before)
		path.WriteString(strings.ReplaceAll(url.QueryEscape(id), "+", "%20"))
		template = after
	}
	path.WriteString(template)
	return path.String(), nil
}

// contextError reports a context that has already ended, or nil.
func contextError(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	return requestError(ctx, context.Cause(ctx))
}

// requestError classifies an error of the transport. Cancellation passes
// through because the caller asked for it.
func requestError(ctx context.Context, err error) error {
	// A context with a custom cause can end with an error that hides why.
	if ended := ctx.Err(); ended != nil && !errors.Is(err, ended) {
		err = fmt.Errorf("%w: %w", ended, err)
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("teleonomy: request canceled: %w", err)
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return &Error{Code: timeout.code, Message: timeout.message, cause: err}
	}
	return &Error{Code: "network_error", Message: "Could not reach the service.", cause: err}
}
