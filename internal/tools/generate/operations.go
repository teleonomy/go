package main

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	operationID   = regexp.MustCompile(`\.([A-Za-z]+)Service\.([A-Za-z0-9]+)$`)
	pathParameter = regexp.MustCompile(`\{(\w+)\}`)
	httpMethods   = map[string]string{
		"get": "http.MethodGet", "post": "http.MethodPost", "patch": "http.MethodPatch",
		"put": "http.MethodPut", "delete": "http.MethodDelete",
	}
)

// indexEntry is one operation in operations.json, whose shape every SDK shares.
type indexEntry struct {
	id     string
	Method string `json:"method"`
	Path   string `json:"path"`
	Symbol string `json:"symbol"`
	Stage  string `json:"stage,omitempty"`
}

// resources writes the services, their methods and the reference rows.
type resources struct {
	models  *models
	groups  []string
	methods map[string]symbols
	bodies  map[string]*bytes.Buffer
	options bytes.Buffer
	index   []indexEntry
	rows    []string
}

// queryField is one field of an options struct.
type queryField struct {
	field, name, doc string
	required         bool
	t                goType
}

func (f queryField) encode() string {
	value := "o." + f.field
	if !f.required {
		value = "*" + value
	}
	switch f.t.name {
	case "string":
		return value
	case "bool":
		return "strconv.FormatBool(" + value + ")"
	case "int":
		return "strconv.Itoa(" + value + ")"
	case "time.Time":
		return "o." + f.field + ".Format(time.RFC3339Nano)"
	}
	return "string(" + value + ")"
}

func (r *resources) add(path, verb string, op *operation) error {
	match := operationID.FindStringSubmatch(op.ID)
	if match == nil {
		return fmt.Errorf("missing or unsupported operation ID %q", op.ID)
	}
	if slices.ContainsFunc(r.index, func(e indexEntry) bool { return e.id == op.ID }) {
		return errors.New("duplicate operation ID")
	}
	service, rpc := match[1], match[2]
	group, ok := services[service]
	if !ok {
		return fmt.Errorf("choose a Client field for service %s", service)
	}
	httpMethod, ok := httpMethods[verb]
	if !ok {
		return fmt.Errorf("unsupported method %s", verb)
	}
	if op.Stage != "" && op.Stage != "alpha" {
		return fmt.Errorf("unsupported stage %q", op.Stage)
	}
	if r.methods[group] == nil {
		r.groups = append(r.groups, group)
		r.methods[group] = symbols{}
		r.bodies[group] = &bytes.Buffer{}
	}
	name := methodName(service, group, rpc)
	if err := r.methods[group].add(name, op.ID); err != nil {
		return fmt.Errorf("%s: %w", group, err)
	}

	var ids, inPath []string
	for _, key := range pathParameter.FindAllStringSubmatch(path, -1) {
		ids = append(ids, argName(key[1]))
		inPath = append(inPath, key[1])
	}
	query, err := r.query(op, inPath)
	if err != nil {
		return err
	}

	params, args, request := []string{"ctx context.Context"}, []string{"ctx"}, []string{"method: " + httpMethod, fmt.Sprintf("path: %q", path)}
	if len(ids) > 0 {
		for _, id := range ids {
			if slices.Contains([]string{"ctx", "body", "opts", "s"}, id) {
				return fmt.Errorf("choose an argument name for path parameter %s", id)
			}
		}
		params = append(params, strings.Join(ids, ", ")+" string")
		args = append(args, ids...)
		request = append(request, "ids: []string{"+strings.Join(ids, ", ")+"}")
	}
	doc := slices.Clone(args)
	if op.RequestBody != nil {
		body, err := r.body(op.RequestBody)
		if err != nil {
			return err
		}
		params = append(params, "body "+body)
		args = append(args, "body")
		doc = append(doc, "body "+body)
		request = append(request, "body: body")
	}
	options := goName(rpc) + "Options"
	optionsRequired := slices.ContainsFunc(query, func(f queryField) bool { return f.required })
	if len(query) > 0 {
		if err := r.writeOptions(options, group+"."+name, query, optionsRequired); err != nil {
			return err
		}
		pointer := "*"
		if optionsRequired {
			pointer = ""
		}
		params = append(params, "opts "+pointer+options)
		doc = append(doc, "opts "+pointer+options)
		request = append(request, "query: opts.query()")
	}

	response, err := op.Responses["200"].json()
	if err != nil {
		return err
	}
	result, target, err := r.models.message(response)
	if err != nil {
		return err
	}
	results, resultDoc := "(*"+result+", error)", "`*"+result+"`"
	callee := "call[" + result + "]"
	switch {
	case result == "":
		results, resultDoc, callee = "error", "none", "callEmpty"
	case len(target.Properties.keys) == 0:
		request = append(request, "emptyBody: true")
	}

	out := r.bodies[group]
	summary := op.Summary
	if op.Stage == "alpha" {
		summary = "Alpha: requires a deployment that enables it. " + summary
	}
	fmt.Fprintf(out, "\n// %s sends %s %s.\n//\n", name, strings.ToUpper(verb), path)
	writeComment(out, strings.TrimSuffix(summary, ".")+".", "")
	if op.Description != "" {
		out.WriteString("//\n")
		writeComment(out, op.Description, "")
	}
	fmt.Fprintf(out, "func (s *%sService) %s(%s) %s {\nreturn %s(ctx, s.transport, request{\n%s,\n})\n}\n",
		group, name, strings.Join(params, ", "), results, callee, strings.Join(request, ",\n"))

	entry := indexEntry{id: op.ID, Method: strings.ToUpper(verb), Path: path, Symbol: group + "." + name, Stage: op.Stage}
	r.index = append(r.index, entry)
	mark := ""
	if op.Stage != "" {
		mark = " (" + op.Stage + ")"
	}
	signature := strings.Join(doc, ", ") + ")`"
	r.rows = append(r.rows, fmt.Sprintf("| `%s(%s | `%s %s` | %s | `%s`%s |", entry.Symbol, signature, entry.Method, path, resultDoc, op.ID, mark))
	return r.pages(group, name, signature, params, args, options, optionsRequired, result, target, query)
}

// pages adds the helpers that read every page of a list.
func (r *resources) pages(group, name, signature string, params, args []string, options string, optionsRequired bool, result string, target *schema, query []queryField) error {
	paged := slices.ContainsFunc(query, func(f queryField) bool { return f.name == "pageToken" })
	if !paged || target.Properties.values["nextPageToken"] == nil {
		return nil
	}
	var lists []string
	for _, key := range target.Properties.keys {
		if slices.Equal(target.Properties.values[key].Type, types{"array"}) {
			lists = append(lists, key)
		}
	}
	if len(lists) != 1 || optionsRequired {
		return errors.New("choose a page collection")
	}
	list := target.Properties.values[lists[0]]
	itemType, err := r.models.fieldType(list, result+goName(lists[0]))
	if err != nil {
		return err
	}
	item, field := strings.TrimPrefix(itemType.name, "[]"), goName(lists[0])
	for _, helper := range []string{name + "Items", name + "All"} {
		if err := r.methods[group].add(helper, "a page helper"); err != nil {
			return fmt.Errorf("%s: %w", group, err)
		}
	}
	out := r.bodies[group]
	arguments := strings.Join(args, ", ")
	fmt.Fprintf(out, `
// %[2]sItems iterates over the %[7]s of every page. It loads a page when the
// loop needs it and stops after the first error. PageToken must be nil.
func (s *%[1]sService) %[2]sItems(%[3]s) iter.Seq2[%[4]s, error] {
	var page %[5]s
	if opts != nil {
		page = *opts
	}
	return iterateItems(ctx, page.PageToken, func(pageToken *string) ([]%[4]s, *string, error) {
		next := page
		next.PageToken = pageToken
		result, err := s.%[2]s(%[6]s, &next)
		if err != nil {
			return nil, nil, err
		}
		return result.%[8]s, result.NextPageToken, nil
	})
}

// %[2]sAll returns the %[7]s of every page in memory, or the first error.
// PageToken must be nil.
func (s *%[1]sService) %[2]sAll(%[3]s) ([]%[4]s, error) {
	return collect(s.%[2]sItems(%[6]s, opts))
}
`, group, name, strings.Join(params, ", "), item, options, arguments, lists[0], field)
	r.rows = append(r.rows,
		fmt.Sprintf("| `%s.%sItems(%s | Paginated helper | `iter.Seq2[%s, error]` | |", group, name, signature, item),
		fmt.Sprintf("| `%s.%sAll(%s | Paginated helper | `[]%s` | |", group, name, signature, item))
	return nil
}

// body returns the type of a request body: a resource, or a request message
// that the contract writes inline.
func (r *resources) body(m *message) (string, error) {
	s, err := m.json()
	if err != nil {
		return "", err
	}
	if s.Ref != "" {
		name, _, err := r.models.message(s)
		if err == nil && name == "" {
			err = errors.New("unsupported empty request body")
		}
		return name, err
	}
	if !strings.HasSuffix(s.Title, "Request") || !slices.Equal(s.Type, types{"object"}) {
		return "", fmt.Errorf("unsupported request body %q", s.Title)
	}
	name := goName(s.Title)
	return name, r.models.object(name, s.Title, s)
}

// query returns the query parameters and checks the path parameters.
func (r *resources) query(op *operation, inPath []string) ([]queryField, error) {
	var fields []queryField
	var path []string
	members := symbols{}
	for _, p := range op.Parameters {
		if p.In == "path" && p.Required && slices.Equal(p.Schema.Type, types{"string"}) {
			path = append(path, p.Name)
			continue
		}
		if p.In != "query" {
			return nil, fmt.Errorf("unsupported parameter %s in %s", p.Name, p.In)
		}
		t, err := r.models.fieldType(&p.Schema, "")
		if err != nil {
			return nil, fmt.Errorf("query parameter %s: %w", p.Name, err)
		}
		if !t.pointer || t.message || t.name == "Double" {
			return nil, fmt.Errorf("query parameter %s: unsupported type %s", p.Name, t)
		}
		if err := members.add(goName(p.Name), p.Name); err != nil {
			return nil, err
		}
		fields = append(fields, queryField{field: goName(p.Name), name: p.Name, doc: p.Description, required: p.Required, t: t})
	}
	slices.Sort(path)
	expected := slices.Clone(inPath)
	slices.Sort(expected)
	if !slices.Equal(path, expected) {
		return nil, fmt.Errorf("path parameters %v do not match the path", path)
	}
	return fields, nil
}

func (r *resources) writeOptions(name, method string, query []queryField, required bool) error {
	if err := r.models.symbols.add(name, method); err != nil {
		return err
	}
	service, methodName, _ := strings.Cut(method, ".")
	out := &r.options
	fmt.Fprintf(out, "\n// %s holds the query parameters of [%sService.%s].\ntype %s struct {\n", name, service, methodName, name)
	var encode strings.Builder
	for _, f := range query {
		if f.doc != "" {
			writeComment(out, f.doc, "")
		}
		if f.required {
			writeComment(out, "", "Required.")
			fmt.Fprintf(out, "%s %s\n", f.field, f.t.name)
			fmt.Fprintf(&encode, "query.Set(%q, %s)\n", f.name, f.encode())
			continue
		}
		fmt.Fprintf(out, "%s %s\n", f.field, f.t)
		fmt.Fprintf(&encode, "if o.%s != nil {\nquery.Set(%q, %s)\n}\n", f.field, f.name, f.encode())
	}
	out.WriteString("}\n")
	receiver, guard := "*"+name, "if o == nil {\nreturn nil\n}\n"
	if required {
		receiver, guard = name, ""
	}
	fmt.Fprintf(out, "\nfunc (o %s) query() url.Values {\n%squery := url.Values{}\n%sreturn query\n}\n", receiver, guard, encode.String())
	return nil
}

// write returns the generated Go source without its header.
func (r *resources) write() (string, error) {
	var out strings.Builder
	out.WriteString("\n// Client calls the Teleonomy API. Create it with [NewClient]. Each field holds\n// the operations of one service.\ntype Client struct {\n")
	for _, group := range r.groups {
		if err := r.models.symbols.add(group+"Service", "a service"); err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "%s *%sService\n", group, group)
	}
	out.WriteString("}\n\nfunc newClient(t *transport) *Client {\nreturn &Client{\n")
	for _, group := range r.groups {
		fmt.Fprintf(&out, "%s: &%sService{transport: t},\n", group, group)
	}
	out.WriteString("}\n}\n")
	for _, group := range r.groups {
		fmt.Fprintf(&out, "\n// %sService holds the operations of [Client].%s.\ntype %sService struct{ transport *transport }\n", group, group, group)
		out.Write(r.bodies[group].Bytes())
	}
	out.Write(r.options.Bytes())
	return out.String(), nil
}
