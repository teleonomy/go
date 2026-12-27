package main

import (
	"bytes"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// spec is the part of the contract that the SDK is generated from. Decoding
// rejects every keyword that these types do not name, so a new kind of schema
// stops the generation instead of being ignored.
type spec struct {
	OpenAPI    string           `yaml:"openapi"`
	Info       yaml.Node        `yaml:"info"`
	Servers    []server         `yaml:"servers"`
	Security   yaml.Node        `yaml:"security"`
	Tags       yaml.Node        `yaml:"tags"`
	Components components       `yaml:"components"`
	Paths      ordered[methods] `yaml:"paths"`
}

type server struct {
	URL         string `yaml:"url"`
	Description string `yaml:"description"`
}

type components struct {
	SecuritySchemes yaml.Node       `yaml:"securitySchemes"`
	Schemas         ordered[schema] `yaml:"schemas"`
}

type methods = ordered[operation]

type operation struct {
	ID          string              `yaml:"operationId"`
	Summary     string              `yaml:"summary"`
	Description string              `yaml:"description"`
	Tags        []string            `yaml:"tags"`
	Stage       string              `yaml:"x-teleonomy-stage"`
	Parameters  []parameter         `yaml:"parameters"`
	RequestBody *message            `yaml:"requestBody"`
	Responses   map[string]*message `yaml:"responses"`
}

type parameter struct {
	Name        string `yaml:"name"`
	In          string `yaml:"in"`
	Description string `yaml:"description"`
	Required    bool   `yaml:"required"`
	Schema      schema `yaml:"schema"`
}

type message struct {
	Description string             `yaml:"description"`
	Required    bool               `yaml:"required"`
	Content     map[string]content `yaml:"content"`
}

type content struct {
	Schema schema `yaml:"schema"`
}

// json returns the schema of the only content type the SDK handles.
func (m *message) json() (*schema, error) {
	if m == nil || len(m.Content) != 1 {
		return nil, errors.New("expected one JSON body")
	}
	c, ok := m.Content["application/json"]
	if !ok {
		return nil, errors.New("expected one JSON body")
	}
	return &c.Schema, nil
}

type schema struct {
	Ref                  string          `yaml:"$ref"`
	Type                 types           `yaml:"type"`
	Format               string          `yaml:"format"`
	Pattern              string          `yaml:"pattern"`
	Title                string          `yaml:"title"`
	Description          string          `yaml:"description"`
	Examples             yaml.Node       `yaml:"examples"`
	ReadOnly             bool            `yaml:"readOnly"`
	WriteOnly            bool            `yaml:"writeOnly"`
	Enum                 []string        `yaml:"enum"`
	Properties           ordered[schema] `yaml:"properties"`
	Required             []string        `yaml:"required"`
	Items                *schema         `yaml:"items"`
	OneOf                []schema        `yaml:"oneOf"`
	AdditionalProperties *additional     `yaml:"additionalProperties"`
	// Not holds the rule that at most one of some fields may be set. The server
	// checks it, and the description states it.
	Not yaml.Node `yaml:"not"`
}

// types is a type keyword: one name or a list.
type types []string

func (t *types) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*t = types{node.Value}
		return nil
	}
	var list []string
	if err := node.Decode(&list); err != nil {
		return err
	}
	*t = list
	return nil
}

// additional is additionalProperties: a boolean or the schema of the values.
type additional struct {
	any    bool
	values *schema
}

func (a *additional) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&a.any)
	}
	a.values = &schema{}
	return decodeStrict(node, a.values)
}

// ordered is a mapping that keeps the contract's order.
type ordered[T any] struct {
	keys   []string
	values map[string]*T
}

func (o *ordered[T]) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: expected a mapping", node.Line)
	}
	o.values = map[string]*T{}
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if o.values[key] != nil {
			return fmt.Errorf("line %d: duplicate key %q", node.Content[i].Line, key)
		}
		value := new(T)
		if err := decodeStrict(node.Content[i+1], value); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		o.keys = append(o.keys, key)
		o.values[key] = value
	}
	return nil
}

// decodeStrict decodes node and rejects unknown keywords. A node's own Decode
// drops that setting, which a custom unmarshaler therefore has to restore.
func decodeStrict(node *yaml.Node, into any) error {
	data, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	return decoder.Decode(into)
}

func parseSpec(source []byte) (*spec, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)
	var s spec
	if err := decoder.Decode(&s); err != nil {
		return nil, err
	}
	if len(s.Servers) != 1 || s.Servers[0].URL != "https://api.teleonomy.com" {
		return nil, errors.New("expected the public Teleonomy API specification")
	}
	return &s, nil
}
