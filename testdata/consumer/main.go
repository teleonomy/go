// Command consumer checks the published module from outside its repository.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	teleonomy "github.com/teleonomy/go"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/projects/prj_demo/machines" || r.Header.Get("Authorization") != "Bearer fixture" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"machines": [{"name": "sample"}]}`)
	}))
	defer server.Close()

	client, err := teleonomy.NewClient(teleonomy.Config{Token: "fixture", BaseURL: server.URL})
	if err != nil {
		log.Fatal(err)
	}
	machines, err := client.Machines.ListAll(context.Background(), "prj_demo", nil)
	if err != nil {
		log.Fatal(err)
	}
	if len(machines) != 1 || machines[0].GetName() != "sample" {
		log.Fatalf("unexpected machines: %v", machines)
	}
	fmt.Println("The consumer listed one machine.")
}
