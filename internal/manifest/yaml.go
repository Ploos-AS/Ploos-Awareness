// Package manifest decodes bounded, strictly validated YAML into Go records.
package manifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

const MaxBytes = 256 << 10

// Compile registers the embedded schema and forbids external schema resolution.
func Compile(resource string, data []byte) (*jsonschema.Schema, error) {
	compiler := jsonschema.NewCompiler()
	compiler.LoadURL = func(string) (io.ReadCloser, error) {
		return nil, errors.New("external schema resolution is disabled")
	}
	if err := compiler.AddResource(resource, bytes.NewReader(data)); err != nil {
		return nil, err
	}
	return compiler.Compile(resource)
}

// Decode accepts one bounded YAML document in the JSON data model.
func Decode(r io.Reader, schema *jsonschema.Schema, result any) error {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return err
	}
	if len(data) > MaxBytes {
		return errors.New("manifest exceeds 256 KiB")
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil || len(document.Content) != 1 {
		return errors.New("expected a valid YAML document")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("expected exactly one YAML document")
	}
	value, err := jsonValue(document.Content[0], 0)
	if err != nil {
		return err
	}
	if err := schema.Validate(value); err != nil {
		var validation *jsonschema.ValidationError
		if errors.As(err, &validation) {
			var violations []string
			var schemaViolations func(*jsonschema.ValidationError)
			schemaViolations = func(node *jsonschema.ValidationError) {
				if len(node.Causes) == 0 {
					where := node.InstanceLocation
					if where == "" {
						where = "/"
					}
					violations = append(violations, where+" ("+strings.TrimPrefix(node.KeywordLocation, "/")+")")
				}
				for _, cause := range node.Causes {
					schemaViolations(cause)
				}
			}
			schemaViolations(validation)
			slices.Sort(violations)
			return fmt.Errorf("schema violation at %s", strings.Join(slices.Compact(violations), ", "))
		}
		return errors.New("schema validation failed")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

// Convert YAML to the JSON data model without resolving aliases, merge keys,
// custom tags, or YAML's implicit coercion of map keys.
func jsonValue(node *yaml.Node, depth int) (any, error) {
	invalid := func(reason string) (any, error) {
		return nil, fmt.Errorf("YAML line %d: %s", node.Line, reason)
	}
	if depth > 32 || node.Anchor != "" || node.Style&yaml.TaggedStyle != 0 {
		return invalid("excessive nesting, YAML anchor, or explicit tag")
	}
	switch {
	case node.Kind == yaml.MappingNode && node.Tag == "!!map":
		object := make(map[string]any)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || key.Anchor != "" ||
				key.Style&yaml.TaggedStyle != 0 || key.Value == "<<" {
				return invalid("mapping keys must be plain string values without anchors or merge keys")
			}
			if _, exists := object[key.Value]; exists {
				return invalid("duplicate mapping key")
			}
			value, err := jsonValue(node.Content[i+1], depth+1)
			if err != nil {
				return nil, err
			}
			object[key.Value] = value
		}
		return object, nil
	case node.Kind == yaml.SequenceNode && node.Tag == "!!seq":
		items := make([]any, 0, len(node.Content))
		for _, child := range node.Content {
			item, err := jsonValue(child, depth+1)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	case node.Kind == yaml.ScalarNode:
		switch node.Tag {
		case "!!str":
			if strings.TrimSpace(node.Value) == "" || strings.ContainsFunc(node.Value, func(r rune) bool {
				return r < 32 && r != '\n' && r != '\t' && r != '\r' || r == 0xfffe || r == 0xffff
			}) {
				return invalid("empty string or unsupported control character")
			}
			return node.Value, nil
		case "!!bool":
			if node.Value == "true" || node.Value == "false" {
				return node.Value == "true", nil
			}
		case "!!int":
			number, err := strconv.Atoi(node.Value)
			if err == nil && strconv.Itoa(number) == node.Value {
				return number, nil
			}
		}
	}
	return invalid("use mappings, lists, strings, decimal integers, or true/false")
}
