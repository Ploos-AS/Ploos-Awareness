package profile

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
	"github.com/Ploos-AS/Ploos-Awareness/internal/registry"
)

type LockedPack struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type PackMetadata struct {
	LockedPack
	Status        string                          `json:"status"`
	License       string                          `json:"license"`
	Configuration []pack.ConfigurationRequirement `json:"configuration_requirements,omitempty"`
}

type Category struct {
	Ref  string            `json:"ref"`
	Name map[string]string `json:"name"`
}

type Section struct {
	Ref        string            `json:"ref"`
	Name       map[string]string `json:"name"`
	Categories []string          `json:"categories"`
}

type Source struct {
	Ref            string               `json:"ref"`
	Pack           LockedPack           `json:"pack"`
	PackLanguages  []string             `json:"pack_languages"`
	PackScope      pack.GeographicScope `json:"pack_geographic_scope"`
	Declared       pack.Source          `json:"declared"`
	EffectiveURL   string               `json:"effective_url"`
	Priority       string               `json:"priority"`
	RefreshMinutes int                  `json:"refresh_minutes,omitempty"`
	RetentionDays  int                  `json:"retention_days,omitempty"`
}

type Rule struct {
	Ref      string   `json:"ref"`
	Event    string   `json:"event"`
	Priority string   `json:"priority"`
	Sources  []string `json:"sources"`
}

type Resolved struct {
	Profile           Profile        `json:"profile"`
	Packs             []PackMetadata `json:"packs"`
	Categories        []Category     `json:"information_categories"`
	Sources           []Source       `json:"sources"`
	DashboardSections []Section      `json:"dashboard_sections"`
	NotificationRules []Rule         `json:"notification_rules"`
	releases          []registry.Release
}

// Compose resolves all roots together, then narrows the resulting pack data.
func Compose(p Profile, index *registry.Registry) (Resolved, error) {
	result := Resolved{Profile: p, Packs: []PackMetadata{}, Categories: []Category{},
		Sources: []Source{}, DashboardSections: []Section{}, NotificationRules: []Rule{}}
	releases, err := index.ResolveSelection(p.Packs)
	if err != nil {
		return result, err
	}
	slices.SortFunc(releases, func(a, b registry.Release) int { return cmp.Compare(a.ID, b.ID) })
	result.releases = releases

	packs := make([]pack.Pack, 0, len(releases))
	categories := make(map[string]Category)
	sourceRefs := make(map[string]bool)
	for _, release := range releases {
		if p.Status == "deployable" && release.Status != "usable" {
			return result, fmt.Errorf("deployable profile includes illustrative pack %s@%s", release.ID, release.Version)
		}
		if release.GeographicScope.Country != "" && p.GeographicScope.Country != "" &&
			release.GeographicScope.Country != p.GeographicScope.Country {
			return result, fmt.Errorf("pack %s conflicts with the profile's country", release.ID)
		}
		packs = append(packs, release.Pack)
		result.Packs = append(result.Packs, PackMetadata{
			LockedPack: locked(release), Status: release.Status, License: release.License,
			Configuration: release.Configuration,
		})
		for _, category := range release.InformationCategories {
			ref := qualify(release.ID, category.ID)
			categories[ref] = Category{ref, category.Name}
		}
		for _, source := range release.Sources {
			sourceRefs[qualify(release.ID, source.ID)] = true
		}
	}
	// Check every declared endpoint before applying filters or overrides.
	if err := pack.Compose(packs); err != nil {
		return result, err
	}

	enabled, err := enabledCategories(p.EnabledCategories, categories)
	if err != nil {
		return result, err
	}
	for _, ref := range slices.Sorted(maps.Keys(enabled)) {
		result.Categories = append(result.Categories, categories[ref])
	}
	disabled := make(map[string]bool)
	for _, ref := range p.DisabledSources {
		if !sourceRefs[ref] {
			return result, fmt.Errorf("unknown disabled source %s", ref)
		}
		disabled[ref] = true
	}
	active := make(map[string]Source)
	for _, release := range releases {
		for _, source := range release.Sources {
			ref := qualify(release.ID, source.ID)
			if disabled[ref] || !enabled[qualify(release.ID, source.Category)] {
				continue
			}
			effective, err := effectiveSource(p, release, source)
			if err != nil {
				return result, fmt.Errorf("source %s: %w", ref, err)
			}
			active[ref] = effective
		}
	}
	if err := validateOverrideTargets(p, sourceRefs, active); err != nil {
		return result, err
	}
	for _, ref := range slices.Sorted(maps.Keys(active)) {
		result.Sources = append(result.Sources, active[ref])
	}

	result.DashboardSections, err = orderSections(releases, enabled, p.DashboardSectionOrder)
	if err != nil {
		return result, err
	}
	result.NotificationRules = notificationRules(p, releases, active)
	result.Profile.Packs = slices.Clone(p.Packs)
	slices.SortFunc(result.Profile.Packs, func(a, b pack.Dependency) int { return cmp.Compare(a.ID, b.ID) })
	result.Profile.DisabledSources = slices.Sorted(slices.Values(p.DisabledSources))
	if p.EnabledCategories != nil {
		sorted := slices.Sorted(slices.Values(*p.EnabledCategories))
		if sorted == nil {
			sorted = []string{}
		}
		result.Profile.EnabledCategories = &sorted
	}
	return result, nil
}

func locked(r registry.Release) LockedPack { return LockedPack{r.ID, r.Version, r.SHA256} }

func qualify(packID, localID string) string { return packID + "/" + localID }

func enabledCategories(selection *[]string, known map[string]Category) (map[string]bool, error) {
	result := make(map[string]bool)
	if selection == nil {
		for ref := range known {
			result[ref] = true
		}
		return result, nil
	}
	for _, ref := range *selection {
		if _, exists := known[ref]; !exists {
			return nil, fmt.Errorf("unknown enabled category %s", ref)
		}
		result[ref] = true
	}
	return result, nil
}

func validateOverrideTargets(p Profile, known map[string]bool, active map[string]Source) error {
	for _, keys := range [][]string{slices.Sorted(maps.Keys(p.PriorityOverrides)), slices.Sorted(maps.Keys(p.RefreshOverrides))} {
		for _, ref := range keys {
			if !known[ref] {
				return fmt.Errorf("unknown override source %s", ref)
			}
			if _, exists := active[ref]; !exists {
				return fmt.Errorf("override targets inactive source %s", ref)
			}
		}
	}
	return nil
}

func effectiveSource(p Profile, release registry.Release, source pack.Source) (Source, error) {
	ref := qualify(release.ID, source.ID)
	result := Source{Ref: ref, Pack: locked(release), PackLanguages: release.Languages,
		PackScope: release.GeographicScope, Declared: source, EffectiveURL: source.URL,
		Priority: source.Priority, RefreshMinutes: source.RefreshMinutes, RetentionDays: source.RetentionDays}
	if localized := source.LocalizedURLs[p.PreferredLanguage]; localized != "" {
		result.EffectiveURL = localized
	}
	if priority, ok := p.PriorityOverrides[ref]; ok {
		result.Priority = priority
	}
	if interval, ok := p.RefreshOverrides[ref]; ok {
		if source.Type == "manual-link" || interval < source.RefreshMinutes || interval > source.StaleAfterMinutes {
			return result, fmt.Errorf("refresh interval must stay between the declared refresh and freshness thresholds of a polled source")
		}
		result.RefreshMinutes = interval
	}
	if result.RetentionDays > 0 && p.Retention.MaxDays > 0 {
		result.RetentionDays = min(result.RetentionDays, p.Retention.MaxDays)
		if result.RetentionDays*1440 < source.StaleAfterMinutes {
			return result, fmt.Errorf("retention cap expires content before its declared freshness threshold")
		}
	}
	return result, nil
}

func orderSections(releases []registry.Release, enabled map[string]bool, order []string) ([]Section, error) {
	visible := make(map[string]Section)
	for _, release := range releases {
		for _, descriptor := range release.DashboardSections {
			ref := qualify(release.ID, descriptor.ID)
			section := Section{Ref: ref, Name: descriptor.Name}
			for _, id := range descriptor.Categories {
				category := qualify(release.ID, id)
				if enabled[category] {
					section.Categories = append(section.Categories, category)
				}
			}
			if len(section.Categories) > 0 {
				visible[ref] = section
			}
		}
	}
	result := make([]Section, 0, len(visible))
	for _, ref := range order {
		section, exists := visible[ref]
		if !exists {
			return nil, fmt.Errorf("unknown or inactive dashboard section %s", ref)
		}
		result = append(result, section)
		delete(visible, ref)
	}
	for _, ref := range slices.Sorted(maps.Keys(visible)) {
		result = append(result, visible[ref])
	}
	return result, nil
}

func priorityRank(value string) int {
	return slices.Index([]string{"low", "normal", "high"}, value)
}

func notificationRules(p Profile, releases []registry.Release, active map[string]Source) []Rule {
	result := make([]Rule, 0)
	if p.Status != "deployable" || !p.Notifications.Enabled {
		return result
	}
	for _, release := range releases {
		for _, declared := range release.NotificationRules {
			if priorityRank(declared.Priority) < priorityRank(p.Notifications.MinimumPriority) {
				continue
			}
			rule := Rule{Ref: qualify(release.ID, declared.ID), Event: declared.Event, Priority: declared.Priority}
			for _, source := range declared.Sources {
				ref := qualify(release.ID, source)
				if entry, ok := active[ref]; ok && entry.Declared.Verification.Status == "verified" {
					rule.Sources = append(rule.Sources, ref)
				}
			}
			if len(rule.Sources) > 0 {
				slices.Sort(rule.Sources)
				result = append(result, rule)
			}
		}
	}
	slices.SortFunc(result, func(a, b Rule) int { return cmp.Compare(a.Ref, b.Ref) })
	return result
}
