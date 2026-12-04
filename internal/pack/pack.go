// Package pack validates v0.1 awareness manifests and writes local exports.
package pack

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

const SchemaVersion = "0.1"
const maxManifestBytes = 256 << 10

//go:embed schema.json
var schemaDocument []byte

var compileSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	const resource = "urn:ploos:awareness-pack:v0.1"
	compiler := jsonschema.NewCompiler()
	compiler.LoadURL = func(string) (io.ReadCloser, error) {
		return nil, errors.New("external schema resolution is disabled")
	}
	if err := compiler.AddResource(resource, bytes.NewReader(schemaDocument)); err != nil {
		return nil, err
	}
	return compiler.Compile(resource)
})

type localized map[string]string

type named struct {
	ID   string    `json:"id"`
	Name localized `json:"name"`
}

type Pack struct {
	SchemaVersion         string          `json:"schema_version"`
	Status                string          `json:"status,omitempty"`
	Category              string          `json:"category"`
	License               string          `json:"license"`
	Priority              string          `json:"priority"`
	Tags                  []string        `json:"tags"`
	ID                    string          `json:"id"`
	Version               string          `json:"version"`
	Name                  localized       `json:"name"`
	Description           localized       `json:"description"`
	Publisher             publisher       `json:"publisher"`
	Languages             []string        `json:"languages"`
	GeographicScope       GeographicScope `json:"geographic_scope"`
	Dependencies          []Dependency    `json:"dependencies"`
	InformationCategories []named         `json:"information_categories"`
	Sources               []Source        `json:"sources"`
	DashboardSections     []section       `json:"dashboard_sections"`
	NotificationRules     []notification  `json:"notification_rules"`
	Configuration         []requirement   `json:"configuration_requirements,omitempty"`
}

type publisher struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type GeographicScope struct {
	Kind    string    `json:"kind"`
	Country string    `json:"country,omitempty"`
	Name    localized `json:"name,omitempty"`
}

type Dependency struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

type section struct {
	named
	Categories []string `json:"categories"`
}

type requirement struct {
	named
	Kind        string    `json:"kind"`
	Required    bool      `json:"required"`
	Description localized `json:"description"`
}

type notification struct {
	Priority string   `json:"priority"`
	ID       string   `json:"id"`
	Event    string   `json:"event"`
	Sources  []string `json:"sources"`
}

type Source struct {
	named
	Type              string       `json:"type"`
	URL               string       `json:"url"`
	LocalizedURLs     localized    `json:"localized_urls,omitempty"`
	Category          string       `json:"category"`
	Attribution       attribution  `json:"attribution"`
	License           license      `json:"license"`
	Verification      verification `json:"verification"`
	Priority          string       `json:"priority"`
	Tags              []string     `json:"tags,omitempty"`
	RefreshMinutes    int          `json:"refresh_minutes,omitempty"`
	StaleAfterMinutes int          `json:"stale_after_minutes,omitempty"`
	RetentionDays     int          `json:"retention_days,omitempty"`
	Configuration     []string     `json:"configuration,omitempty"`
}

type attribution struct {
	Publisher string `json:"publisher"`
	URL       string `json:"url"`
}

type license struct {
	Identifier string `json:"identifier"`
	TermsURL   string `json:"terms_url"`
	Notes      string `json:"notes,omitempty"`
}

type verification struct {
	Status      string `json:"status"`
	Method      string `json:"method,omitempty"`
	EvidenceURL string `json:"evidence_url,omitempty"`
	ReviewedOn  string `json:"reviewed_on,omitempty"`
}

// Read parses exactly one bounded YAML document and validates its shape and meaning.
func Read(r io.Reader) (Pack, error) {
	var result Pack
	data, err := io.ReadAll(io.LimitReader(r, maxManifestBytes+1))
	if err != nil {
		return result, err
	}
	if len(data) > maxManifestBytes {
		return result, errors.New("manifest exceeds 256 KiB")
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return result, errors.New("expected a valid YAML document")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return result, errors.New("expected exactly one YAML document")
	}
	value, err := jsonValue(document.Content[0], 0)
	if err != nil {
		return result, err
	}
	schema, err := compileSchema()
	if err != nil {
		return result, fmt.Errorf("compile embedded schema: %w", err)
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
			return result, fmt.Errorf("schema violation at %s", strings.Join(slices.Compact(violations), ", "))
		}
		return result, errors.New("schema validation failed")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return result, err
	}
	return result, result.validate()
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
