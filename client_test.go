package teleonomy_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	teleonomy "github.com/teleonomy/go"
)

// serve starts a server and returns a client for it.
func serve(t *testing.T, handler http.HandlerFunc) *teleonomy.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := teleonomy.NewClient(teleonomy.Config{Token: "fixture", BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func reply(w http.ResponseWriter, body string) { _, _ = io.WriteString(w, body) }

func TestItemsLoadPagesOnDemand(t *testing.T) {
	var calls atomic.Int32
	client := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		reply(w, `{"machines": [{"name": "a"}, {"name": "b"}], "nextPageToken": "more"}`)
	})
	items := client.Machines.ListItems(t.Context(), "p", nil)
	if n := calls.Load(); n != 0 {
		t.Fatalf("%d requests before the loop, want 0", n)
	}
	for machine, err := range items {
		if err != nil || machine.GetName() != "a" {
			t.Fatalf("first item = %q, %v", machine.GetName(), err)
		}
		break
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d requests after stopping in the first page, want 1", n)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var last error
	for _, err := range client.Machines.ListItems(ctx, "p", nil) {
		last = err
		cancel()
	}
	if !errors.Is(last, context.Canceled) {
		t.Errorf("error after canceling within a page = %v, want context.Canceled", last)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("%d requests, want 2: cancellation must not load another page", n)
	}

	if _, err := client.Machines.ListAll(t.Context(), "p", &teleonomy.ListMachinesOptions{PageToken: new("start")}); err == nil {
		t.Error("ListAll accepted a PageToken, which would skip earlier pages")
	}
}

func TestContextErrors(t *testing.T) {
	arrived := make(chan struct{}, 1)
	client := serve(t, func(_ http.ResponseWriter, r *http.Request) {
		arrived <- struct{}{}
		<-r.Context().Done()
	})
	cause := errors.New("the caller's reason")

	t.Run("cancellation passes through", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		go func() {
			<-arrived
			cancel(cause)
		}()
		_, err := client.Machines.Get(ctx, "p", "m")
		if !errors.Is(err, context.Canceled) || !errors.Is(err, cause) {
			t.Errorf("error = %v, want context.Canceled and its cause", err)
		}
		var apiErr *teleonomy.Error
		if errors.As(err, &apiErr) {
			t.Errorf("cancellation became %v", apiErr)
		}
		// The context has ended, so no request may reach the server.
		if _, err := client.Machines.Get(ctx, "p", "m"); !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
		if len(arrived) != 0 {
			t.Error("a canceled context still sent a request")
		}
	})
	t.Run("a deadline is a timeout error", func(t *testing.T) {
		ctx, cancel := context.WithTimeoutCause(t.Context(), 20*time.Millisecond, cause)
		defer cancel()
		_, err := client.Machines.Get(ctx, "p", "m")
		var apiErr *teleonomy.Error
		if !errors.As(err, &apiErr) || apiErr.Code != "timeout" || apiErr.Status != 0 {
			t.Errorf("error = %v, want the code timeout", err)
		}
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, cause) {
			t.Errorf("error = %v, want context.DeadlineExceeded and its cause", err)
		}
	})
}

// The server handles the write and closes the connection that an earlier
// request left open. The transport repeats a GET in this case.
func TestWriteIsNotReplayedOnAReusedConnection(t *testing.T) {
	writes := map[string]func(*teleonomy.Client) error{
		"POST with a body": func(c *teleonomy.Client) error {
			_, err := c.Machines.Create(t.Context(), "p", teleonomy.Machine{})
			return err
		},
		"POST without a body": func(c *teleonomy.Client) error {
			_, err := c.Machines.Start(t.Context(), "p", "m")
			return err
		},
		"PATCH": func(c *teleonomy.Client) error {
			_, err := c.Machines.Update(t.Context(), "p", "m", teleonomy.Machine{}, nil)
			return err
		},
		"DELETE": func(c *teleonomy.Client) error {
			return c.Volumes.Delete(t.Context(), "p", "v")
		},
	}
	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var opened string
			var received int
			client := serve(t, func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.Method == http.MethodGet {
					opened = r.RemoteAddr
					reply(w, "{}")
					return
				}
				received++
				if r.RemoteAddr != opened {
					t.Errorf("the write used a new connection, so the test proves nothing")
				}
				_, _ = io.Copy(io.Discard, r.Body)
				panic(http.ErrAbortHandler)
			})
			if _, err := client.Machines.Get(t.Context(), "p", "m"); err != nil {
				t.Fatal(err)
			}
			err := write(client)
			var apiErr *teleonomy.Error
			if !errors.As(err, &apiErr) || apiErr.Code != "network_error" || apiErr.Unwrap() == nil {
				t.Errorf("error = %v, want network_error with its cause", err)
			}
			mu.Lock()
			defer mu.Unlock()
			if received != 1 {
				t.Errorf("the server received the write %d times, want once", received)
			}
		})
	}
}

func TestTokenStaysWithTheConfiguredOrigin(t *testing.T) {
	var leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked.Add(1) }))
	defer other.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "Bearer fixture" {
			t.Errorf("Authorization = %q", auth)
		}
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer origin.Close()

	followed := errors.New("the caller's policy ran")
	mine := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return followed }}
	client, err := teleonomy.NewClient(teleonomy.Config{Token: "fixture", BaseURL: origin.URL, HTTPClient: mine})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Machines.Create(t.Context(), "p", teleonomy.Machine{})
	var apiErr *teleonomy.Error
	if !errors.As(err, &apiErr) || apiErr.Code != "network_error" || errors.Is(err, followed) {
		t.Errorf("error = %v, want network_error for the redirect", err)
	}
	if leaked.Load() != 0 {
		t.Error("the redirect target received a request")
	}
	if err := mine.CheckRedirect(nil, nil); !errors.Is(err, followed) {
		t.Error("NewClient changed the caller's http.Client")
	}
}

func TestNewClientRefusesUnsafeConfig(t *testing.T) {
	for _, baseURL := range []string{
		"http://api.example.test", "http://localhost.example.test", "ftp://localhost", "localhost:8080", "https://", "/v1",
		"https://user:secret@api.example.test", "https://api.example.test/v1", "https://api.example.test?a=b",
		"https://api.example.test#a", "https://api.example.test:99999", "https://api.example.test\\@other.test", "https://user:secret@%",
	} {
		_, err := teleonomy.NewClient(teleonomy.Config{BaseURL: baseURL})
		if err == nil {
			t.Errorf("NewClient accepted the base URL %q", baseURL)
		} else if strings.Contains(err.Error(), "secret") {
			t.Errorf("the error repeats the password: %v", err)
		}
	}
	for _, baseURL := range []string{"", "https://api.example.test/", "https://api.example.test:8443", "http://localhost:8080", "http://127.0.0.1", "http://[::1]:80"} {
		if _, err := teleonomy.NewClient(teleonomy.Config{BaseURL: baseURL}); err != nil {
			t.Errorf("NewClient refused %q: %v", baseURL, err)
		}
	}
	if _, err := teleonomy.NewClient(teleonomy.Config{Token: "private\n"}); err == nil || strings.Contains(err.Error(), "private") {
		t.Errorf("error for a token with a line break = %v, want one without the token", err)
	}
}

// A colon separates a resource from a custom method such as :stop.
func TestIDCannotSelectAnotherMethod(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if want := "/v1/projects/p/machines/m%3AdownloadFile%20%25"; r.RequestURI != want {
			t.Errorf("request URI = %s, want %s", r.RequestURI, want)
		}
		reply(w, "{}")
	})
	if _, err := client.Machines.Get(t.Context(), "p", "m:downloadFile %"); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidResponses(t *testing.T) {
	for body, status := range map[string]int{
		"null": 200, "[]": 200, `"text"`: 200, "": 200,
		"<html>": 0, `{"name": 1}`: 0, `{"createTime": "yesterday"}`: 0,
	} {
		client := serve(t, func(w http.ResponseWriter, _ *http.Request) { reply(w, body) })
		machine, err := client.Machines.Get(t.Context(), "p", "m")
		var apiErr *teleonomy.Error
		if machine != nil || !errors.As(err, &apiErr) || apiErr.Code != "invalid_response" || apiErr.Status != status {
			t.Errorf("body %q: %v, %v, want invalid_response with status %d", body, machine, err, status)
		}
	}
}

func TestMalformedErrorFieldsLeaveTheOthers(t *testing.T) {
	for metadata, want := range map[string]map[string]string{
		`"text"`: nil, `["a"]`: nil, `{"run": "r", "count": 2, "none": null}`: {"run": "r"},
	} {
		client := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			reply(w, `{"error": {"code": "BUSY", "message": " ", "metadata": `+metadata+`}}`)
		})
		_, err := client.Machines.Get(t.Context(), "p", "m")
		var apiErr *teleonomy.Error
		if !errors.As(err, &apiErr) || apiErr.Code != "BUSY" || apiErr.Message != "The request conflicts with the current resource state." || !maps.Equal(apiErr.Metadata, want) {
			t.Errorf("metadata %s: %#v, want %v", metadata, apiErr, want)
		}
	}
}

func TestFieldsKeepTheirPresence(t *testing.T) {
	for _, c := range []struct {
		body any
		want string
	}{
		{teleonomy.Machine{}, `{}`},
		{teleonomy.Machine{DisplayName: new(""), CPUs: new(0), StaleGuestVersion: new(false), Mounts: []teleonomy.Mount{}},
			`{"displayName":"","cpus":0,"staleGuestVersion":false,"mounts":[]}`},
		{teleonomy.CallFunctionRequest{}, `{}`},
		{teleonomy.CallFunctionRequest{Body: json.RawMessage("null")}, `{"body":null}`},
		{teleonomy.CallFunctionRequest{Body: json.RawMessage(`{"n":9007199254740993}`)}, `{"body":{"n":9007199254740993}}`},
		{teleonomy.Machine{MemoryUsedBytes: teleonomy.Null[string](), CPUsUsed: teleonomy.NewNullable(teleonomy.Double(math.Inf(1)))},
			`{"memoryUsedBytes":null,"cpusUsed":"Infinity"}`},
		{teleonomy.AddVersionRequest{EncryptedSecret: []byte{0xfb, 0xff}}, `{"encryptedSecret":"+/8="}`},
	} {
		first, err := json.Marshal(c.body)
		if err != nil || string(first) != c.want {
			t.Errorf("%T = %s, %v, want %s", c.body, first, err, c.want)
		}
	}

	const newer = `{"state":"STATE_NEW","newField":{"a":1},"memoryUsedBytes":null,"cpusUsed":0.5,"memoryLimitBytes":"9007199254740993"}`
	var machine teleonomy.Machine
	if err := json.Unmarshal([]byte(newer), &machine); err != nil {
		t.Fatal(err)
	}
	if machine.GetState() != "STATE_NEW" || machine.GetMemoryLimitBytes() != "9007199254740993" {
		t.Errorf("state %q, memory limit %q", machine.GetState(), machine.GetMemoryLimitBytes())
	}
	if used, ok := machine.CPUsUsed.Get(); !ok || used != 0.5 {
		t.Errorf("CPUsUsed = %v, %v", used, ok)
	}
	if !machine.MemoryUsedBytes.IsNull() || machine.MemoryReservedBytes.IsNull() {
		t.Error("null and absent fields must stay distinct")
	}
	var run teleonomy.Run
	if err := json.Unmarshal([]byte(`{"result":null}`), &run); err != nil || string(run.Result) != "null" {
		t.Errorf("result = %q, %v, want null", run.Result, err)
	}
	if name := (*teleonomy.Function)(nil).GetCron().GetSchedule(); name != "" {
		t.Errorf("a getter on nil = %q", name)
	}
}

func TestDuration(t *testing.T) {
	for d, want := range map[time.Duration]teleonomy.Duration{
		0: "0s", 10 * time.Second: "10s", -time.Millisecond: "-0.001s", 90*time.Minute + 1: "5400.000000001s",
		math.MinInt64: "-9223372036.854775808s",
	} {
		got := teleonomy.NewDuration(d)
		back, err := got.TimeDuration()
		if got != want || err != nil || back != d {
			t.Errorf("NewDuration(%d) = %s, back %d, %v, want %s", d, got, back, err, want)
		}
	}
}

func TestClientIsSafeForConcurrentUse(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"name": %q}`, r.URL.Path)
	})
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			id := fmt.Sprintf("m%d", i)
			machine, err := client.Machines.Get(t.Context(), "p", id)
			if err != nil || !strings.HasSuffix(machine.GetName(), "/"+id) {
				t.Errorf("%s got %q, %v", id, machine.GetName(), err)
			}
		})
	}
	group.Wait()
}
