package registry

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
)

// Filter matches release metadata. Nonempty criteria are combined with AND.
type Filter struct {
	Category     string
	Scope        string
	Country      string
	ScopeName    string
	Language     string
	Verification string
	Status       string
	Text         string
}

func (r *Registry) Search(f Filter) []Release {
	found := make([]Release, 0)
	for _, release := range r.releases {
		if f.matches(release) {
			found = append(found, release)
		}
	}
	return found
}

func (f Filter) matches(p Release) bool {
	if f.Category != "" && f.Category != p.Category ||
		f.Scope != "" && f.Scope != p.GeographicScope.Kind ||
		f.Country != "" && !strings.EqualFold(f.Country, p.GeographicScope.Country) ||
		f.Language != "" && !slices.Contains(p.Languages, f.Language) ||
		f.Status != "" && f.Status != p.Status {
		return false
	}
	if f.ScopeName != "" {
		match := false
		for _, name := range p.GeographicScope.Name {
			match = match || strings.EqualFold(f.ScopeName, name)
		}
		if !match {
			return false
		}
	}
	if f.Verification != "" {
		match := f.Verification == "none" && len(p.Sources) == 0
		for _, source := range p.Sources {
			match = match || source.Verification.Status == f.Verification
		}
		if !match {
			return false
		}
	}
	if f.Text == "" {
		return true
	}
	query := strings.ToLower(f.Text)
	for _, value := range append([]string{p.ID, p.Publisher.Name}, p.Tags...) {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}
	for _, translations := range []map[string]string{p.Name, p.Description} {
		for _, value := range translations {
			if strings.Contains(strings.ToLower(value), query) {
				return true
			}
		}
	}
	return false
}

// Statistics counts source records across all versions, once per record.
type Statistics struct {
	PackCount          int                    `json:"pack_count"`
	VersionCount       int                    `json:"version_count"`
	SourceCount        int                    `json:"source_count"`
	VerifiedSources    int                    `json:"verified_sources"`
	UnverifiedSources  int                    `json:"unverified_sources"`
	Languages          []string               `json:"languages"`
	GeographicCoverage []pack.GeographicScope `json:"geographic_coverage"`
	Categories         []string               `json:"categories"`
}

func (r *Registry) Statistics() Statistics {
	stats := Statistics{PackCount: len(r.versions), VersionCount: len(r.releases)}
	languages := make(map[string]bool)
	categories := make(map[string]bool)
	scopes := make(map[string]pack.GeographicScope)
	for _, release := range r.releases {
		for _, language := range release.Languages {
			languages[language] = true
		}
		categories[release.Category] = true
		scope := release.GeographicScope
		key, _ := json.Marshal(scope) // Only string fields and string maps.
		scopes[string(key)] = scope
		stats.SourceCount += len(release.Sources)
		for _, source := range release.Sources {
			if source.Verification.Status == "verified" {
				stats.VerifiedSources++
			} else {
				stats.UnverifiedSources++
			}
		}
	}
	stats.Languages = keys(languages)
	stats.Categories = keys(categories)
	stats.GeographicCoverage = make([]pack.GeographicScope, 0, len(scopes))
	for _, key := range keys(scopes) {
		stats.GeographicCoverage = append(stats.GeographicCoverage, scopes[key])
	}
	return stats
}

func keys[V any](values map[string]V) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	slices.Sort(result)
	return result
}

type Catalog struct {
	RegistryVersion string     `json:"registry_version"`
	Statistics      Statistics `json:"statistics"`
	Releases        []Release  `json:"releases"`
}

// Catalog returns the deterministic registry export.
func (r *Registry) Catalog() Catalog {
	return Catalog{Version, r.Statistics(), slices.Clone(r.releases)}
}
