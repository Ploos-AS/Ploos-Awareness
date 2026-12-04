package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
)

type Lockfile struct {
	LockVersion    string       `json:"lock_version"`
	ProfileID      string       `json:"profile_id"`
	ProfileVersion string       `json:"profile_version"`
	ProfileStatus  string       `json:"profile_status"`
	ProfileSHA256  string       `json:"profile_sha256"`
	Packs          []LockedPack `json:"packs"`
}

func (r Resolved) Lock() Lockfile {
	locked := make([]LockedPack, 0, len(r.Packs))
	for _, pack := range r.Packs {
		locked = append(locked, pack.LockedPack)
	}
	return Lockfile{Version, r.Profile.ID, r.Profile.Version, r.Profile.Status, r.Profile.checksum, locked}
}

// ValidateLock checks that the supplied file exactly matches the generated lock.
func (r Resolved) ValidateLock(reader io.Reader) error {
	var expected bytes.Buffer
	if err := WriteJSON(&expected, r.Lock()); err != nil {
		return err
	}
	actual, err := io.ReadAll(io.LimitReader(reader, int64(expected.Len())+1))
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, expected.Bytes()) {
		return errors.New("lockfile differs from the canonical lock for this profile and pack manifests")
	}
	return nil
}

func WriteJSON(w io.Writer, data any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

type Report[T any] struct {
	SchemaVersion  string `json:"schema_version"`
	ProfileID      string `json:"profile_id"`
	ProfileVersion string `json:"profile_version"`
	ProfileStatus  string `json:"profile_status"`
	Sources        []T    `json:"sources"`
}

func report[T any](r Resolved, sources []T) Report[T] {
	return Report[T]{Version, r.Profile.ID, r.Profile.Version, r.Profile.Status, sources}
}

func (r Resolved) Inventory() Report[Source] { return report(r, r.Sources) }

type Provenance struct {
	Ref           string               `json:"ref"`
	Pack          LockedPack           `json:"pack"`
	PackLanguages []string             `json:"pack_languages"`
	PackScope     pack.GeographicScope `json:"pack_geographic_scope"`
	Type          string               `json:"type"`
	Language      string               `json:"language,omitempty"`
	URL           string               `json:"url"`
	LocalizedURLs map[string]string    `json:"localized_urls,omitempty"`
	EffectiveURL  string               `json:"effective_url"`
	Attribution   pack.Attribution     `json:"attribution"`
	Verification  pack.Verification    `json:"verification"`
}

func (r Resolved) Provenance() Report[Provenance] {
	lines := make([]Provenance, 0, len(r.Sources))
	for _, source := range r.Sources {
		lines = append(lines, Provenance{source.Ref, source.Pack, source.PackLanguages, source.PackScope,
			source.Declared.Type, source.Declared.Language, source.Declared.URL, source.Declared.LocalizedURLs, source.EffectiveURL,
			source.Declared.Attribution, source.Declared.Verification})
	}
	return report(r, lines)
}

type SourceLicense struct {
	Ref           string           `json:"ref"`
	Pack          LockedPack       `json:"pack"`
	Attribution   pack.Attribution `json:"attribution"`
	License       pack.License     `json:"license"`
	RetentionDays int              `json:"retention_days,omitempty"`
}

type LicensingReport struct {
	Report[SourceLicense]
	Packs []PackMetadata `json:"packs"`
}

func (r Resolved) Licensing() LicensingReport {
	lines := make([]SourceLicense, 0, len(r.Sources))
	for _, source := range r.Sources {
		lines = append(lines, SourceLicense{source.Ref, source.Pack, source.Declared.Attribution,
			source.Declared.License, source.RetentionDays})
	}
	return LicensingReport{report(r, lines), r.Packs}
}

// WriteOPML reuses the pack exporter, which admits verified direct feeds only.
func (r Resolved) WriteOPML(w io.Writer) error {
	if r.Profile.Status != "deployable" {
		return errors.New("illustrative profiles cannot export deployable OPML")
	}
	active := make(map[string][]pack.Source)
	for _, source := range r.Sources {
		active[source.Pack.ID] = append(active[source.Pack.ID], source.Declared)
	}
	packs := make([]pack.Pack, 0, len(r.releases))
	for _, release := range r.releases {
		p := release.Pack
		p.Sources = active[release.ID]
		packs = append(packs, p)
	}
	return pack.WriteOPML(w, packs, r.Profile.PreferredLanguage)
}
