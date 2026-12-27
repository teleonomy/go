package teleonomy_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	teleonomy "github.com/teleonomy/go"
)

type fixtureRequest struct {
	Method string            `json:"method"`
	Path   string            `json:"path"`
	Query  map[string]string `json:"query"`
	JSON   any               `json:"json"`
}

type fixture struct {
	Name      string                     `json:"name"`
	Operation string                     `json:"operation"`
	Mode      string                     `json:"mode"`
	Path      []string                   `json:"path"`
	Query     map[string]json.RawMessage `json:"query"`
	Body      json.RawMessage            `json:"body"`
	Exchanges []struct {
		Request fixtureRequest `json:"request"`
		Respond struct {
			Status   int             `json:"status"`
			JSON     json.RawMessage `json:"json"`
			Text     string          `json:"text"`
			Location string          `json:"location"`
			Drop     bool            `json:"drop"`
		} `json:"respond"`
	} `json:"exchanges"`
	Expect struct {
		Result  any            `json:"result"`
		Items   any            `json:"items"`
		Error   map[string]any `json:"error"`
		Refused bool           `json:"refused"`
	} `json:"expect"`
}

func readJSON(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// The same cases run in every language's SDK, against a real HTTP server.
func TestSharedHTTPFixtures(t *testing.T) {
	var fixtures struct {
		Token string    `json:"token"`
		Cases []fixture `json:"cases"`
	}
	readJSON(t, "http-fixtures.json", &fixtures)
	var index map[string]struct{ Symbol string }
	readJSON(t, "operations.json", &index)
	if len(fixtures.Cases) == 0 {
		t.Fatal("no fixtures")
	}

	for _, c := range fixtures.Cases {
		t.Run(c.Name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []fixtureRequest
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got := fixtureRequest{Method: r.Method, Path: r.URL.Path, Query: map[string]string{}}
				for key, values := range r.URL.Query() {
					got.Query[key] = strings.Join(values, ",")
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read the request: %v", err)
				}
				if len(body) > 0 {
					if err := json.Unmarshal(body, &got.JSON); err != nil {
						t.Errorf("request body %q: %v", body, err)
					}
				}
				if auth := r.Header.Get("Authorization"); auth != "Bearer "+fixtures.Token {
					t.Errorf("Authorization = %q", auth)
				}
				mu.Lock()
				defer mu.Unlock()
				seen = append(seen, got)
				if len(seen) > len(c.Exchanges) {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				respond := c.Exchanges[len(seen)-1].Respond
				if respond.Drop {
					panic(http.ErrAbortHandler)
				}
				if respond.JSON != nil {
					w.Header().Set("Content-Type", "application/json")
				}
				if respond.Location != "" {
					w.Header().Set("Location", respond.Location)
				}
				w.WriteHeader(respond.Status)
				_, _ = w.Write(append([]byte(respond.Text), respond.JSON...))
			}))
			defer server.Close()
			client, err := teleonomy.NewClient(teleonomy.Config{Token: fixtures.Token, BaseURL: server.URL})
			if err != nil {
				t.Fatal(err)
			}

			result, err := callFixture(t, client, index[c.Operation].Symbol, c)
			checkOutcome(t, c, result, err)

			mu.Lock()
			defer mu.Unlock()
			want := []fixtureRequest{}
			for _, exchange := range c.Exchanges {
				want = append(want, exchange.Request)
			}
			if len(seen) != len(want) || (len(want) > 0 && !reflect.DeepEqual(seen, want)) {
				t.Errorf("requests\n got %+v\nwant %+v", seen, want)
			}
		})
	}
}

func checkOutcome(t *testing.T, c fixture, result any, err error) {
	t.Helper()
	var apiErr *teleonomy.Error
	isAPIError := errors.As(err, &apiErr)
	switch {
	case c.Expect.Refused:
		if err == nil || isAPIError {
			t.Errorf("error = %v, want one that is not a *teleonomy.Error", err)
		}
	case c.Expect.Error != nil:
		if !isAPIError {
			t.Fatalf("error = %v, want a *teleonomy.Error", err)
		}
		got := map[string]any{"status": float64(apiErr.Status), "code": apiErr.Code, "message": apiErr.Message}
		metadata := map[string]any{}
		for key, value := range apiErr.Metadata {
			metadata[key] = value
		}
		got["metadata"] = metadata
		for key, want := range c.Expect.Error {
			if !reflect.DeepEqual(got[key], want) {
				t.Errorf("error %s = %v, want %v", key, got[key], want)
			}
		}
	default:
		if err != nil {
			t.Fatal(err)
		}
		want := c.Expect.Result
		if c.Mode == "all" {
			want = c.Expect.Items
		}
		if !reflect.DeepEqual(result, want) {
			t.Errorf("result = %v, want %v", result, want)
		}
	}
}

// callFixture calls a method by its symbol and returns its result as JSON.
func callFixture(t *testing.T, client *teleonomy.Client, symbol string, c fixture) (any, error) {
	t.Helper()
	group, name, _ := strings.Cut(symbol, ".")
	if c.Mode == "all" {
		name += "All"
	}
	method := reflect.ValueOf(client).Elem().FieldByName(group).MethodByName(name)
	args := []reflect.Value{reflect.ValueOf(context.Background())}
	for _, id := range c.Path {
		args = append(args, reflect.ValueOf(id))
	}
	if c.Body != nil {
		body := reflect.New(method.Type().In(len(args)))
		if err := json.Unmarshal(c.Body, body.Interface()); err != nil {
			t.Fatal(err)
		}
		args = append(args, body.Elem())
	}
	if len(args) < method.Type().NumIn() {
		opts := reflect.New(method.Type().In(len(args)).Elem())
		for key, value := range c.Query {
			field := opts.Elem().FieldByNameFunc(func(name string) bool { return strings.EqualFold(name, key) })
			if err := json.Unmarshal(value, field.Addr().Interface()); err != nil {
				t.Fatal(err)
			}
		}
		args = append(args, opts)
	}
	results := method.Call(args)
	err, _ := results[len(results)-1].Interface().(error)
	if err != nil || len(results) == 1 {
		return map[string]any{}, err
	}
	data, err := json.Marshal(results[0].Interface())
	if err != nil {
		t.Fatal(err)
	}
	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result, nil
}
