# Teleonomy Go SDK

A client for the public Teleonomy REST API. The module `github.com/teleonomy/go` contains the `teleonomy` package, the [method reference](REFERENCE.md) and a machine-readable [operation index](operations.json). It depends only on the standard library.

## Install

Use Go 1.26 or newer in a project that has a `go.mod` file.

```sh
go get github.com/teleonomy/go
```

The package name differs from the last element of its path, so import it by name as below.

## List your machines

Set `TELEONOMY_TOKEN` to a project-scoped service token and `TELEONOMY_PROJECT` to the project's ID. Keep tokens out of source files.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	teleonomy "github.com/teleonomy/go"
)

func main() {
	client, err := teleonomy.NewClient(teleonomy.Config{Token: os.Getenv("TELEONOMY_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	machines, err := client.Machines.ListAll(ctx, os.Getenv("TELEONOMY_PROJECT"), nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, machine := range machines {
		fmt.Println(machine.GetName(), machine.GetState())
	}
}
```

The default API origin is `https://api.teleonomy.com`. Set `BaseURL` only to an origin you trust with your token. Use `HTTPClient` to supply an `*http.Client` with your own transport. The SDK works on a copy of it and never follows redirects. A client is safe for concurrent use.

Pass the context, then path IDs in order, then a body where required, then options. Options shown with `*` in the reference can be nil. For one page, call `client.Machines.List(ctx, project, &teleonomy.ListMachinesOptions{PageSize: new(10)})` and pass its `NextPageToken` back as `PageToken`. Methods ending in `All` collect the entire result in memory. They reject repeated page tokens.

## Set, clear and omit fields

A nil field is omitted. A pointer to a zero value is sent. Go 1.26 accepts a value in `new`, so this call clears the display name:

```go
machine, err := client.Machines.Update(ctx, project, id,
	teleonomy.Machine{DisplayName: new("")},
	&teleonomy.UpdateMachineOptions{UpdateMask: new("displayName")})
```

Read a pointer field with its `Get` method, which returns the zero value when the field is absent. The SDK does not check that required fields are set. The API refuses the request.

| Contract | Go |
|---|---|
| 64-bit integer | `*string` in decimal, as on the wire |
| Timestamp | `*time.Time` |
| Duration | `*teleonomy.Duration`, made with `teleonomy.NewDuration` |
| Bytes | `[]byte`, encoded as base64 |
| Any JSON value | `json.RawMessage`, where nil is omitted and `null` is sent |
| Field that can be null; set it with `teleonomy.NewNullable(value)` | `teleonomy.Nullable[T]` |
| Enum | A string type with constants |

An enum value from a newer server is returned unchanged. Response fields that this version does not know are ignored. The API refuses unknown fields in a request, so the SDK does not carry them into a later write.

## Handle errors

A refused, failed or timed-out request returns a `*teleonomy.Error`. Inspect `Status` and `Code`. `Metadata` has what some codes need: when `Functions.Call` ends with `RUN_NOT_FINISHED`, `Metadata["run"]` names the run to wait for. A network error has status zero.

```go
var apiErr *teleonomy.Error
switch {
case errors.As(err, &apiErr):
	fmt.Println(apiErr.Status, apiErr.Code, apiErr.Message)
case errors.Is(err, context.Canceled):
	fmt.Println("canceled")
}
```

A passed deadline has the code `timeout` and also matches `context.DeadlineExceeded`. Cancellation reaches the caller as `context.Canceled`. An invalid resource ID returns another error before any request.

The SDK never retries a request. When a reused connection turns out to be closed, Go's own HTTP transport can send a `GET` again. It sends a write again only if no byte of it was written or, over HTTP/2, if the server reported that it did not process it. After a timeout or a network error on a write, check the resource.

## Build and test

Run `go generate . && go test ./...`, then `go -C internal/tools test ./...`. The source includes the public OpenAPI snapshot. The generator in `internal/tools` is a separate module, so its dependencies do not reach users of the SDK. It writes the models, service methods, reference and operation index from the same document. The reference records the SHA-256 digest. To update the client, replace the snapshot with a reviewed public contract, generate and rerun the tests. Generation fails on a service, name or schema it cannot map. Review exported names and schema changes before releasing.

## Contract updates

The public contract comes from [teleonomy/openapi](https://github.com/teleonomy/openapi). Verify the pinned copy with `shasum -a 256 -c openapi.yaml.sha256`. The sync workflow checks for changes daily and on demand. Set the repository variable `SDK_APP_CLIENT_ID` to the private GitHub App client ID. Configure workload federation for `teleonomy/go`, workflow `sync.yml`, branch `main`. The App needs Contents and Pull requests write access. Manual dispatch checks token scope even when the contract is unchanged. The generation job has no write credentials. A maintainer can also copy both contract files from the same reviewed revision, run the commands above and submit the contract, checksum and generated files together.

## Read large collections

```go
for machine, err := range client.Machines.ListItems(ctx, project, nil) {
	if err != nil {
		return err
	}
	fmt.Println(machine.GetName())
}
```

`ListItems` loads one page at a time. Breaking out of the loop avoids fetching further pages. Methods ending in `Items` accept the same options as the corresponding `All` helper. `PageToken` must be nil in both.

## Choose an environment

The API origin selects the environment. A token authenticates requests to that origin. The SDK never infers the environment from a token. When `BaseURL` is empty the client connects to production. For tests against another deployment, require its URL, project and token together. Compare the URL with an independently configured trusted origin before constructing the client.

```go
func testClient(trustedOrigin string) (client *teleonomy.Client, project string, err error) {
	baseURL, project, token := os.Getenv("TELEONOMY_API_URL"), os.Getenv("TELEONOMY_PROJECT"), os.Getenv("TELEONOMY_TOKEN")
	origin, err := url.Parse(baseURL)
	if err != nil || baseURL == "" || baseURL != trustedOrigin || strings.EqualFold(origin.Hostname(), "api.teleonomy.com") || project == "" || token == "" {
		return nil, "", errors.New("expected a configured test environment")
	}
	client, err = teleonomy.NewClient(teleonomy.Config{BaseURL: baseURL, Token: token})
	return client, project, err
}
```

## Releasing

A release is a semantic version tag on a public commit. Create the GitHub environment `release` and restrict it to the main branch. Run Release SDK on main with an unreleased version such as `v0.1.0`. The default run tests the module, resolves it from a fresh consumer and checks the version. Enable Publish to create the tag and a GitHub release with the contract digest, then resolve the version from the public module proxy. The proxy keeps versions it has served, so never move or reuse a tag.

## Functions, skills and agent configuration

Use `client.Functions`, `client.Skills` and `client.AgentConfig` with an explicit API origin that serves these alpha operations.
See [the generated reference](REFERENCE.md) for methods and parameters.
