// Package pack validates v0.1 awareness manifests and writes local exports.
package pack

import (
	_ "embed"
	"fmt"
	"io"
	"sync"

	"github.com/Ploos-AS/Ploos-Awareness/internal/manifest"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

const SchemaVersion = "0.1"

//go:embed schema.json
var schemaDocument []byte

var compileSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	return manifest.Compile("urn:ploos:awareness-pack:v0.1", schemaDocument)
})

type localized map[string]string

type named struct {
	ID   string    `json:"id"`
	Name localized `json:"name"`
}

type Pack struct {
	SchemaVersion         string                     `json:"schema_version"`
	Status                string                     `json:"status,omitempty"`
	Category              string                     `json:"category"`
	License               string                     `json:"license"`
	Priority              string                     `json:"priority"`
	Tags                  []string                   `json:"tags"`
	ID                    string                     `json:"id"`
	Version               string                     `json:"version"`
	Name                  localized                  `json:"name"`
	Description           localized                  `json:"description"`
	Publisher             publisher                  `json:"publisher"`
	Languages             []string                   `json:"languages"`
	GeographicScope       GeographicScope            `json:"geographic_scope"`
	Dependencies          []Dependency               `json:"dependencies"`
	InformationCategories []named                    `json:"information_categories"`
	Sources               []Source                   `json:"sources"`
	DashboardSections     []section                  `json:"dashboard_sections"`
	NotificationRules     []notification             `json:"notification_rules"`
	Configuration         []ConfigurationRequirement `json:"configuration_requirements,omitempty"`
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

type ConfigurationRequirement struct {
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
	Language          string       `json:"language,omitempty"`
	Type              string       `json:"type"`
	URL               string       `json:"url"`
	LocalizedURLs     localized    `json:"localized_urls,omitempty"`
	Category          string       `json:"category"`
	Attribution       Attribution  `json:"attribution"`
	License           License      `json:"license"`
	Verification      Verification `json:"verification"`
	Priority          string       `json:"priority"`
	Tags              []string     `json:"tags,omitempty"`
	RefreshMinutes    int          `json:"refresh_minutes,omitempty"`
	StaleAfterMinutes int          `json:"stale_after_minutes,omitempty"`
	RetentionDays     int          `json:"retention_days,omitempty"`
	Configuration     []string     `json:"configuration,omitempty"`
}

type Attribution struct {
	Publisher string `json:"publisher"`
	URL       string `json:"url"`
}

type License struct {
	Identifier string `json:"identifier"`
	TermsURL   string `json:"terms_url"`
	Notes      string `json:"notes,omitempty"`
}

type Verification struct {
	Status      string `json:"status"`
	Method      string `json:"method,omitempty"`
	EvidenceURL string `json:"evidence_url,omitempty"`
	ReviewedOn  string `json:"reviewed_on,omitempty"`
}

// Read validates a pack manifest's structure and semantics.
func Read(r io.Reader) (Pack, error) {
	var result Pack
	schema, err := compileSchema()
	if err != nil {
		return result, fmt.Errorf("compile embedded pack schema: %w", err)
	}
	if err := manifest.Decode(r, schema, &result); err != nil {
		return result, err
	}
	return result, result.validate()
}
