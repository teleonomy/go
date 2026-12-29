package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	teleonomy "github.com/teleonomy/go"
	"go.yaml.in/yaml/v3"
)

// node is a contract object read without the generator's own types, so that a
// mistake in them cannot hide here.
type node = map[string]any

func child(n node, keys ...string) node {
	for _, key := range keys {
		n, _ = n[key].(node)
	}
	return n
}

// Every operation sends its documented method, path, query and body. Each call
// sets every field that its types have.
func TestEveryOperationMatchesTheContract(t *testing.T) {
	source, err := os.ReadFile(contract)
	if err != nil {
		t.Fatal(err)
	}
	var api node
	if err := yaml.Unmarshal(source, &api); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../../operations.json")
	if err != nil {
		t.Fatal(err)
	}
	var index map[string]struct{ Method, Path, Symbol, Stage string }
	if err := json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}

	type received struct {
		method, uri, contentType string
		body                     []byte
	}
	requests := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- received{r.Method, r.RequestURI, r.Header.Get("Content-Type"), body}
		_, _ = io.WriteString(w, "{}")
	}))
	defer server.Close()
	client, err := teleonomy.NewClient(teleonomy.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}

	count := 0
	for path, item := range child(api, "paths") {
		for verb, value := range item.(node) {
			count++
			op := value.(node)
			id := op["operationId"].(string)
			entry := index[id]
			stage, _ := op["x-teleonomy-stage"].(string)
			if entry.Method != strings.ToUpper(verb) || entry.Path != path || entry.Stage != stage {
				t.Errorf("%s: index has %+v", id, entry)
			}
			group, name, _ := strings.Cut(entry.Symbol, ".")
			method := reflect.ValueOf(client).Elem().FieldByName(group).MethodByName(name)
			args := []reflect.Value{reflect.ValueOf(t.Context())}
			wantURI := path
			for _, match := range pathParameter.FindAllStringSubmatch(path, -1) {
				args = append(args, reflect.ValueOf(match[1]+"_id"))
				wantURI = strings.Replace(wantURI, match[0], match[1]+"_id", 1)
			}
			for i := len(args); i < method.Type().NumIn(); i++ {
				args = append(args, filled(t, method.Type().In(i)))
			}
			results := method.Call(args)
			if err, _ := results[len(results)-1].Interface().(error); err != nil {
				t.Errorf("%s: %v", id, err)
				continue
			}
			got := <-requests
			uri, query, _ := strings.Cut(got.uri, "?")
			if got.method != strings.ToUpper(verb) || uri != wantURI {
				t.Errorf("%s sent %s %s", id, got.method, uri)
			}
			checkQuery(t, id, op, query)
			checkBody(t, id, api, op, got.contentType, got.body)
		}
	}
	if count == 0 || count != len(index) {
		t.Errorf("the contract has %d operations and the index %d", count, len(index))
	}
}

func checkQuery(t *testing.T, id string, op node, query string) {
	t.Helper()
	var want, got []string
	parameters, _ := op["parameters"].([]any)
	for _, p := range parameters {
		if p.(node)["in"] == "query" {
			want = append(want, p.(node)["name"].(string))
		}
	}
	if query != "" {
		for pair := range strings.SplitSeq(query, "&") {
			name, value, _ := strings.Cut(pair, "=")
			if value == "" {
				t.Errorf("%s: query parameter %s has no value", id, name)
			}
			got = append(got, name)
		}
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: query %v, want %v", id, got, want)
	}
}

func checkBody(t *testing.T, id string, api, op node, contentType string, body []byte) {
	t.Helper()
	schema := child(op, "requestBody", "content", "application/json", "schema")
	if schema == nil {
		if len(body) != 0 || contentType != "" {
			t.Errorf("%s: unexpected body %s", id, body)
		}
		return
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil || contentType != "application/json" {
		t.Errorf("%s: body %s of type %q: %v", id, body, contentType, err)
		return
	}
	checkValue(t, id, api, schema, value)
}

// checkValue compares the names and JSON types of a value with its schema.
func checkValue(t *testing.T, at string, api, schema node, value any) {
	t.Helper()
	if ref, ok := schema["$ref"].(string); ok {
		schema = child(api, "components", "schemas", strings.TrimPrefix(ref, "#/components/schemas/"))
	}
	switch value := value.(type) {
	case node:
		properties := child(schema, "properties")
		if properties == nil {
			return
		}
		for name, property := range properties {
			if value[name] == nil {
				t.Errorf("%s.%s is missing", at, name)
				continue
			}
			checkValue(t, at+"."+name, api, property.(node), value[name])
		}
		for name := range value {
			if properties[name] == nil {
				t.Errorf("%s.%s is not in the contract", at, name)
			}
		}
	case []any:
		checkValue(t, at+"[]", api, child(schema, "items"), value[0])
	default:
		want := schema["type"]
		if union, ok := schema["oneOf"].([]any); ok {
			want = union[0].(node)["type"]
		}
		if list, ok := want.([]any); ok {
			want = list[0]
		}
		got := map[reflect.Kind]string{reflect.String: "string", reflect.Bool: "boolean", reflect.Float64: "number"}[reflect.TypeOf(value).Kind()]
		if got != want && (got != "number" || want != "integer") {
			t.Errorf("%s is a %s, want %v", at, got, want)
		}
	}
}

// filled returns a value of type typ with every exported field set.
func filled(t *testing.T, typ reflect.Type) reflect.Value {
	t.Helper()
	value := reflect.New(typ).Elem()
	switch value.Interface().(type) {
	case time.Time:
		value.Set(reflect.ValueOf(time.Unix(1, 0).UTC()))
		return value
	case json.RawMessage:
		value.SetBytes([]byte(`{"any":true}`))
		return value
	case teleonomy.Nullable[string]:
		value.Set(reflect.ValueOf(teleonomy.NewNullable("1")))
		return value
	case teleonomy.Nullable[bool]:
		value.Set(reflect.ValueOf(teleonomy.NewNullable(true)))
		return value
	case teleonomy.Nullable[teleonomy.Double]:
		value.Set(reflect.ValueOf(teleonomy.NewNullable(teleonomy.Double(0.5))))
		return value
	}
	switch typ.Kind() {
	case reflect.Pointer:
		value.Set(reflect.New(typ.Elem()))
		value.Elem().Set(filled(t, typ.Elem()))
	case reflect.Struct:
		for i := range typ.NumField() {
			value.Field(i).Set(filled(t, typ.Field(i).Type))
		}
	case reflect.Slice:
		value.Set(reflect.Append(value, filled(t, typ.Elem())))
	case reflect.Map:
		value.Set(reflect.MakeMap(typ))
		value.SetMapIndex(filled(t, typ.Key()), filled(t, typ.Elem()))
	case reflect.String:
		value.SetString("1")
	case reflect.Int:
		value.SetInt(1)
	case reflect.Uint8:
		value.SetUint(1)
	case reflect.Bool:
		value.SetBool(true)
	case reflect.Float64:
		value.SetFloat(0.5)
	default:
		t.Fatalf("no sample for %s", typ)
	}
	return value
}
