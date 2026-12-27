package teleonomy_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	teleonomy "github.com/teleonomy/go"
)

// newStub returns a client for a local server with two pages of machines.
func newStub() (*teleonomy.Client, func()) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPatch:
			body, _ := io.ReadAll(r.Body)
			fmt.Printf("%s %s\n", r.URL.RawQuery, body)
			fmt.Fprint(w, `{"name": "projects/prj_demo/machines/mch_1"}`)
		case r.URL.Path != "/v1/projects/prj_demo/machines":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error": {"code": "not_found", "message": "No such machine."}}`)
		case r.URL.Query().Get("pageToken") == "":
			fmt.Fprint(w, `{"machines": [{"name": "projects/prj_demo/machines/mch_1", "state": "STATE_RUNNING"}], "nextPageToken": "next"}`)
		default:
			fmt.Fprint(w, `{"machines": [{"name": "projects/prj_demo/machines/mch_2", "state": "STATE_STOPPED"}]}`)
		}
	}))
	client, err := teleonomy.NewClient(teleonomy.Config{Token: "example", BaseURL: server.URL})
	if err != nil {
		log.Fatal(err)
	}
	return client, server.Close
}

func Example() {
	client, stop := newStub()
	defer stop()

	machines, err := client.Machines.ListAll(context.Background(), "prj_demo", nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, machine := range machines {
		fmt.Println(machine.GetName(), machine.GetState())
	}
	// Output:
	// projects/prj_demo/machines/mch_1 STATE_RUNNING
	// projects/prj_demo/machines/mch_2 STATE_STOPPED
}

func ExampleMachinesService_ListItems() {
	client, stop := newStub()
	defer stop()

	opts := &teleonomy.ListMachinesOptions{PageSize: new(1)}
	for machine, err := range client.Machines.ListItems(context.Background(), "prj_demo", opts) {
		if err != nil {
			log.Fatal(err)
		}
		if machine.GetState() == teleonomy.MachineStateRunning {
			fmt.Println(machine.GetName())
			break
		}
	}
	// Output: projects/prj_demo/machines/mch_1
}

// The mask names the field to change and new("") clears it.
func ExampleMachinesService_Update() {
	client, stop := newStub()
	defer stop()

	_, err := client.Machines.Update(context.Background(), "prj_demo", "mch_1",
		teleonomy.Machine{DisplayName: new("")},
		&teleonomy.UpdateMachineOptions{UpdateMask: new("displayName")})
	if err != nil {
		log.Fatal(err)
	}
	// Output: updateMask=displayName {"displayName":""}
}

func ExampleError() {
	client, stop := newStub()
	defer stop()

	_, err := client.Machines.Get(context.Background(), "prj_demo", "mch_missing")
	var apiErr *teleonomy.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Code)
	}
	// Output: 404 not_found
}
