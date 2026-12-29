package main

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const durationPattern = `^-?[0-9]+(\.[0-9]{1,9})?s$`

// wellKnown gives the schemas that have a handwritten or standard Go type.
var wellKnown = map[string]goType{
	"google.protobuf.Duration":  {name: "Duration", pointer: true},
	"google.protobuf.Timestamp": {name: "time.Time", pointer: true},
	"google.protobuf.Value":     {name: "json.RawMessage"},
}

const emptySchema = "google.protobuf.Empty"

// goType is a field's type. A pointer field is nil when absent. The other
// types have an absent value of their own.
type goType struct {
	name    string
	pointer bool
	note    string
	message bool
}

func (t goType) String() string {
	if t.pointer {
		return "*" + t.name
	}
	return t.name
}

// models writes the types that operations reach.
type models struct {
	schemas *ordered[schema]
	symbols symbols
	out     bytes.Buffer
	done    map[string]bool
	queue   []string
}

// symbols holds the package's exported names.
type symbols map[string]string

func (s symbols) add(name, source string) error {
	if other, ok := s[name]; ok {
		return fmt.Errorf("duplicate symbol %s for %s and %s", name, other, source)
	}
	s[name] = source
	return nil
}

// ref resolves a reference and queues its schema.
func (m *models) ref(reference string) (string, *schema, error) {
	name, ok := strings.CutPrefix(reference, "#/components/schemas/")
	target := m.schemas.values[name]
	if !ok || target == nil {
		return "", nil, fmt.Errorf("unsupported reference %q", reference)
	}
	return name, target, nil
}

// message returns the type of a schema that must be a reference to an object.
func (m *models) message(s *schema) (string, *schema, error) {
	name, target, err := m.ref(s.Ref)
	if err != nil {
		return "", nil, err
	}
	if _, known := wellKnown[name]; known || !slices.Equal(target.Type, types{"object"}) {
		return "", nil, fmt.Errorf("expected an object, got %s", name)
	}
	if name == emptySchema {
		return "", target, nil
	}
	m.queue = append(m.queue, name)
	goName, err := typeName(name)
	return goName, target, err
}

// fieldType returns the Go type of s. nested names the type of an inline
// object, which is written at once.
func (m *models) fieldType(s *schema, nested string) (goType, error) {
	if s.Ref != "" {
		if len(s.Type) > 0 || s.OneOf != nil || s.Properties.keys != nil {
			return goType{}, errors.New("unsupported keywords beside $ref")
		}
		name, target, err := m.ref(s.Ref)
		if err != nil {
			return goType{}, err
		}
		if known, ok := wellKnown[name]; ok {
			return known, nil
		}
		m.queue = append(m.queue, name)
		goName, err := typeName(name)
		return goType{name: goName, pointer: true, message: target.Enum == nil}, err
	}
	if s.OneOf != nil {
		return doubleType(s)
	}
	if s.Enum != nil {
		return goType{}, errors.New("unsupported inline enum")
	}
	kind := strings.Join(s.Type, "|") + ":" + s.Format
	if s.Pattern != "" {
		if kind == "string:" && s.Pattern == durationPattern {
			return wellKnown["google.protobuf.Duration"], nil
		}
		return goType{}, fmt.Errorf("unsupported pattern %q", s.Pattern)
	}
	switch kind {
	case "string:":
		return goType{name: "string", pointer: true}, nil
	case "string:int64":
		return goType{name: "string", pointer: true, note: "A 64-bit integer in decimal."}, nil
	case "string|null:int64":
		return goType{name: "Nullable[string]", note: "A 64-bit integer in decimal."}, nil
	case "string:byte":
		return goType{name: "[]byte", note: "Encoded as base64."}, nil
	case "string:date-time":
		return wellKnown["google.protobuf.Timestamp"], nil
	case "integer:", "integer:int32":
		return goType{name: "int", pointer: true}, nil
	case "boolean:":
		return goType{name: "bool", pointer: true}, nil
	case "boolean|null:":
		return goType{name: "Nullable[bool]"}, nil
	case "array:":
		if s.Items == nil {
			return goType{}, errors.New("unsupported array without items")
		}
		item, err := m.fieldType(s.Items, nested)
		if err != nil {
			return goType{}, err
		}
		if !item.pointer {
			return goType{}, fmt.Errorf("unsupported array of %s", item.name)
		}
		return goType{name: "[]" + item.name}, nil
	case "object:":
		return m.objectType(s, nested)
	}
	return goType{}, fmt.Errorf("unsupported type %q", kind)
}

func (m *models) objectType(s *schema, nested string) (goType, error) {
	if s.Properties.keys != nil {
		if err := m.object(nested, "an inline object", s); err != nil {
			return goType{}, err
		}
		return goType{name: nested, pointer: true, message: true}, nil
	}
	switch extra := s.AdditionalProperties; {
	case extra != nil && extra.any:
		return goType{name: "json.RawMessage", note: "A JSON object."}, nil
	case extra != nil && extra.values != nil && slices.Equal(extra.values.Type, types{"string"}) && extra.values.Format == "":
		return goType{name: "map[string]string"}, nil
	}
	return goType{}, errors.New("unsupported object without properties")
}

// doubleType accepts the contract's floating-point union: a number, one of
// three strings and sometimes null.
func doubleType(s *schema) (goType, error) {
	number, special, null := false, false, false
	for _, option := range s.OneOf {
		switch kind := strings.Join(option.Type, "|"); {
		case kind == "number" && option.Format == "double":
			number = true
		case kind == "string" && slices.Equal(option.Enum, []string{"NaN", "Infinity", "-Infinity"}):
			special = true
		case kind == "null":
			null = true
		default:
			return goType{}, errors.New("unsupported oneOf")
		}
	}
	if !number || !special {
		return goType{}, errors.New("unsupported oneOf")
	}
	if null {
		return goType{name: "Nullable[Double]"}, nil
	}
	return goType{name: "Double", pointer: true}, nil
}

// object writes a struct and the getters of its pointer fields.
func (m *models) object(name, source string, s *schema) error {
	if err := m.symbols.add(name, source); err != nil {
		return err
	}
	if s.Not.Kind != 0 && !strings.Contains(s.Description, "At most one of ") {
		return errors.New("unsupported not: its description does not state the rule")
	}
	if s.AdditionalProperties != nil && (s.AdditionalProperties.any || s.AdditionalProperties.values != nil) {
		return errors.New("unsupported object with both named and other properties")
	}
	for _, required := range s.Required {
		if s.Properties.values[required] == nil {
			return fmt.Errorf("required property %s is not defined", required)
		}
	}
	var fields, getters bytes.Buffer
	members := symbols{}
	for _, property := range s.Properties.keys {
		p := s.Properties.values[property]
		field := goName(property)
		t, err := m.fieldType(p, name+field)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", source, property, err)
		}
		if err := members.add(field, property); err != nil {
			return err
		}
		var notes []string
		if t.note != "" {
			notes = append(notes, t.note)
		}
		if slices.Contains(s.Required, property) {
			notes = append(notes, "Required.")
		}
		if p.ReadOnly {
			notes = append(notes, "Output only.")
		}
		if p.WriteOnly {
			notes = append(notes, "Input only.")
		}
		writeComment(&fields, p.Description, strings.Join(notes, " "))
		fmt.Fprintf(&fields, "%s %s `json:\"%s,omitzero\"`\n", field, t, property)
		if !t.pointer {
			continue
		}
		if err := members.add("Get"+field, property); err != nil {
			return err
		}
		if t.message {
			fmt.Fprintf(&getters, "\n// Get%[2]s returns %[2]s, or nil when x is nil.\nfunc (x *%[1]s) Get%[2]s() *%[3]s {\nif x == nil {\nreturn nil\n}\nreturn x.%[2]s\n}\n", name, field, t.name)
		} else {
			fmt.Fprintf(&getters, "\n// Get%[2]s returns the value of %[2]s, or its zero value when absent.\nfunc (x *%[1]s) Get%[2]s() %[3]s {\nif x == nil || x.%[2]s == nil {\nvar zero %[3]s\nreturn zero\n}\nreturn *x.%[2]s\n}\n", name, field, t.name)
		}
	}
	m.out.WriteByte('\n')
	writeTypeComment(&m.out, name, source, s.Description)
	fmt.Fprintf(&m.out, "type %s struct {\n%s}\n%s", name, fields.String(), getters.String())
	return nil
}

func (m *models) enum(name, source string, s *schema) error {
	if !slices.Equal(s.Type, types{"string"}) {
		return errors.New("unsupported enum type")
	}
	if err := m.symbols.add(name, source); err != nil {
		return err
	}
	m.out.WriteByte('\n')
	writeTypeComment(&m.out, name, source, s.Description)
	fmt.Fprintf(&m.out, "type %s string\n\n// The values of %s that this version knows.\nconst (\n", name, name)
	prefix := enumPrefix(source)
	for _, value := range s.Enum {
		short, ok := strings.CutPrefix(value, prefix)
		if !ok || short == "" {
			return fmt.Errorf("enum value %s does not start with %s", value, prefix)
		}
		constant := name + goName(short)
		if err := m.symbols.add(constant, value); err != nil {
			return err
		}
		fmt.Fprintf(&m.out, "%s %s = %q\n", constant, name, value)
	}
	m.out.WriteString(")\n")
	return nil
}

// flush writes every queued schema and those that they refer to.
func (m *models) flush() error {
	for len(m.queue) > 0 {
		source := m.queue[0]
		m.queue = m.queue[1:]
		if m.done[source] {
			continue
		}
		m.done[source] = true
		s := m.schemas.values[source]
		name, err := typeName(source)
		if err != nil {
			return err
		}
		if s.Enum != nil {
			err = m.enum(name, source, s)
		} else if slices.Equal(s.Type, types{"object"}) {
			err = m.object(name, source, s)
		} else {
			err = errors.New("unsupported schema")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", source, err)
		}
	}
	return nil
}

func writeTypeComment(out *bytes.Buffer, name, source, description string) {
	if words := strings.Fields(description); len(words) == 0 || words[0] != name {
		writeComment(out, fmt.Sprintf("%s is the contract's %s.", name, source), "")
		if description != "" {
			out.WriteString("//\n")
		}
	}
	writeComment(out, description, "")
}

// writeComment writes the contract's text as Go comment lines, then note on a
// line of its own. The contract indents continuation lines by one space, which
// would turn them into a code block.
func writeComment(out *bytes.Buffer, text, note string) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if note != "" {
		if lines[0] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, note)
	}
	blank := true
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if !blank {
				out.WriteString("//\n")
			}
			blank = true
			continue
		}
		blank = false
		out.WriteString("// " + line + "\n")
	}
}
