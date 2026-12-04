// Package profile validates declarative awareness profiles and composes packs.
package profile

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"slices"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/Ploos-AS/Ploos-Awareness/internal/manifest"
	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

const Version = "0.1"

//go:embed schema.json
var schemaDocument []byte

var compileSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	return manifest.Compile("urn:ploos:awareness-profile:v0.1", schemaDocument)
})

type Profile struct {
	SchemaVersion         string               `json:"schema_version"`
	ID                    string               `json:"id"`
	Version               string               `json:"version"`
	Status                string               `json:"status"`
	Name                  map[string]string    `json:"name"`
	Description           map[string]string    `json:"description"`
	Packs                 []pack.Dependency    `json:"packs"`
	PreferredLanguage     string               `json:"preferred_language"`
	Timezone              string               `json:"timezone"`
	GeographicScope       pack.GeographicScope `json:"geographic_scope"`
	EnabledCategories     *[]string            `json:"enabled_categories,omitempty"`
	DisabledSources       []string             `json:"disabled_sources,omitempty"`
	PriorityOverrides     map[string]string    `json:"source_priority_overrides,omitempty"`
	RefreshOverrides      map[string]int       `json:"refresh_interval_overrides,omitempty"`
	DashboardSectionOrder []string             `json:"dashboard_section_order,omitempty"`
	Notifications         Notifications        `json:"notification_preferences"`
	Retention             Retention            `json:"retention_preferences"`
	checksum              string
}

type Notifications struct {
	Enabled         bool   `json:"enabled"`
	MinimumPriority string `json:"minimum_priority"`
}

type Retention struct {
	MaxDays int `json:"max_days,omitempty"`
}

func Read(r io.Reader) (Profile, error) {
	var p Profile
	schema, err := compileSchema()
	if err != nil {
		return p, fmt.Errorf("compile embedded profile schema: %w", err)
	}
	hash := sha256.New()
	if err := manifest.Decode(io.TeeReader(r, hash), schema, &p); err != nil {
		return p, err
	}
	p.checksum = hex.EncodeToString(hash.Sum(nil))
	if _, err := time.LoadLocation(p.Timezone); err != nil {
		return p, fmt.Errorf("unknown IANA timezone %q", p.Timezone)
	}
	languages := slices.Sorted(maps.Keys(p.Name))
	if !slices.Contains(languages, p.PreferredLanguage) {
		return p, fmt.Errorf("preferred_language %s needs a profile translation", p.PreferredLanguage)
	}
	if !slices.Equal(languages, slices.Sorted(maps.Keys(p.Description))) {
		return p, fmt.Errorf("name and description must use the same languages")
	}
	if p.GeographicScope.Name != nil && !slices.Equal(languages, slices.Sorted(maps.Keys(p.GeographicScope.Name))) {
		return p, fmt.Errorf("geographic_scope.name must use the profile languages")
	}
	selected := make(map[string]bool)
	for _, root := range p.Packs {
		if selected[root.ID] {
			return p, fmt.Errorf("multiple selections for pack %s", root.ID)
		}
		selected[root.ID] = true
	}
	if p.Notifications.MinimumPriority == "" {
		p.Notifications.MinimumPriority = "normal"
	}
	return p, nil
}
