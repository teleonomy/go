// Package teleonomy is a client for the public Teleonomy REST API.
//
// Create a [Client] with a service token and call the operations through its
// service fields:
//
//	client, err := teleonomy.NewClient(teleonomy.Config{Token: os.Getenv("TELEONOMY_TOKEN")})
//	if err != nil {
//		return err
//	}
//	machines, err := client.Machines.ListAll(ctx, project, nil)
//
// # Fields
//
// A field left nil is omitted from the request. A pointer to a zero value is
// sent, so new("") clears a name and new(false) sends false. The Get methods
// return the value of a pointer field, or its zero value when the field is
// absent. The server checks which fields are required.
//
// Four kinds of values keep their wire form. A 64-bit integer is a decimal
// string. Arbitrary JSON is an [encoding/json.RawMessage], where nil omits the
// field and "null" sends null. A [Duration] is a string of seconds. An enum is
// a string type, so a value added by a newer server is returned unchanged.
//
// Response fields that this version does not know are ignored. The API refuses
// unknown fields in a request, so the client does not carry them from a
// response into a later write.
//
// # Errors
//
// A refused, failed or timed-out request returns an [Error]. A canceled
// context returns an error that matches [context.Canceled] and is not an Error.
// An invalid resource ID or an unencodable body returns an error before any
// request.
//
// # Retries
//
// The client never repeats a request and never follows a redirect. When a
// reused connection turns out to be closed, [net/http.Transport] itself may
// send a GET again. It sends any other method again only if no byte of the
// request was written or, over HTTP/2, if the server reported that it did not
// process the request. After any other failed write the outcome is unknown, so
// read the resource before trying again.
package teleonomy

//go:generate go run -C internal/tools ./generate ../..
