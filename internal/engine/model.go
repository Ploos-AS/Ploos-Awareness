// Package engine defines the local information engine's stable domain model.
package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const ItemSchemaVersion = "0.1"

type ItemKind string

const (
	KindNews          ItemKind = "news"
	KindAnnouncement  ItemKind = "public_announcement"
	KindWeather       ItemKind = "weather"
	KindTraffic       ItemKind = "traffic"
	KindWarning       ItemKind = "public_warning"
	KindEvent         ItemKind = "event"
	KindOperational   ItemKind = "operational_status"
	KindWebsiteChange ItemKind = "website_change"
)

// Optional is an explicit known/unknown value. Unknown values serialize with known:false.
type Optional[T any] struct {
	Known bool `json:"known"`
	Value T    `json:"value,omitempty"`
}

func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Known {
		return []byte(`{"known":false}`), nil
	}
	return json.Marshal(struct {
		Known bool `json:"known"`
		Value T    `json:"value"`
	}{Known: true, Value: o.Value})
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	var value struct {
		Known bool `json:"known"`
		Value *T   `json:"value"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value.Known && value.Value == nil {
		return errors.New("known optional value requires value")
	}
	if !value.Known && value.Value != nil {
		return errors.New("unknown optional value cannot carry value")
	}
	o.Known = value.Known
	var zero T
	o.Value = zero
	if value.Value != nil {
		o.Value = *value.Value
	}
	return nil
}

type Provenance struct {
	PackID             string `json:"pack_id"`
	PackVersion        string `json:"pack_version"`
	PackSHA256         string `json:"pack_sha256"`
	SourceID           string `json:"source_id"`
	VerificationStatus string `json:"verification_status"`
}
type Attribution struct {
	Publisher string `json:"publisher"`
	URL       string `json:"url"`
}
type Licensing struct {
	Identifier string `json:"identifier"`
	TermsURL   string `json:"terms_url"`
	Notes      string `json:"notes,omitempty"`
}
type GeoRelevance struct {
	Known   bool   `json:"known"`
	Scope   string `json:"scope,omitempty"`
	Country string `json:"country,omitempty"`
	Name    string `json:"name,omitempty"`
}
type Item struct {
	SchemaVersion       string              `json:"schema_version"`
	ID                  string              `json:"id"`
	Identity            string              `json:"identity"`
	SourceID            string              `json:"source_id"`
	Publisher           string              `json:"publisher"`
	Title               string              `json:"title"`
	Summary             Optional[string]    `json:"summary"`
	CanonicalURL        Optional[string]    `json:"canonical_url"`
	Category            string              `json:"category"`
	Kind                ItemKind            `json:"kind"`
	GeographicRelevance GeoRelevance        `json:"geographic_relevance"`
	Language            Optional[string]    `json:"language"`
	PublishedAt         Optional[time.Time] `json:"published_at"`
	RetrievedAt         time.Time           `json:"retrieved_at"`
	ExpiresAt           Optional[time.Time] `json:"expires_at"`
	Severity            Optional[string]    `json:"severity"`
	Provenance          Provenance          `json:"provenance"`
	Attribution         Attribution         `json:"attribution"`
	License             Licensing           `json:"licensing"`
	Origin              string              `json:"origin"`
}

func StableItemID(source, identity string) string {
	sum := sha256.Sum256([]byte(source + "\x00" + identity))
	return hex.EncodeToString(sum[:])
}
func (i Item) Validate() error {
	if i.SchemaVersion != ItemSchemaVersion {
		return fmt.Errorf("unsupported item schema version %q", i.SchemaVersion)
	}
	if i.SourceID == "" || i.Publisher == "" || strings.TrimSpace(i.Title) == "" || i.Category == "" {
		return errors.New("source_id, publisher, title and category are required")
	}
	switch i.Kind {
	case KindNews, KindAnnouncement, KindWeather, KindTraffic, KindWarning, KindEvent, KindOperational, KindWebsiteChange:
	default:
		return fmt.Errorf("invalid item kind %q", i.Kind)
	}
	if i.RetrievedAt.IsZero() {
		return errors.New("retrieved_at is required")
	}
	identity := i.Identity
	if i.CanonicalURL.Known {
		identity = i.CanonicalURL.Value
	}
	if identity == "" || i.ID == "" || i.ID != StableItemID(i.SourceID, identity) {
		return errors.New("item id does not match stable source identity")
	}
	if i.CanonicalURL.Known {
		if err := validateItemURL(i.CanonicalURL.Value); err != nil {
			return err
		}
	}
	if i.PublishedAt.Known && i.PublishedAt.Value.IsZero() {
		return errors.New("known published_at must have a timestamp")
	}
	if !i.PublishedAt.Known && !i.PublishedAt.Value.IsZero() {
		return errors.New("unknown published_at must not carry a timestamp")
	}
	if i.ExpiresAt.Known && i.ExpiresAt.Value.Before(i.RetrievedAt) {
		return errors.New("expires_at cannot precede retrieved_at")
	}
	if !i.Severity.Known && i.Severity.Value != "" {
		return errors.New("unknown severity must not carry a value")
	}
	if i.Severity.Known && strings.TrimSpace(i.Severity.Value) == "" {
		return errors.New("known severity must have a value")
	}
	if !i.ExpiresAt.Known && !i.ExpiresAt.Value.IsZero() {
		return errors.New("unknown expires_at must not carry a timestamp")
	}
	if !i.Summary.Known && i.Summary.Value != "" || !i.Language.Known && i.Language.Value != "" || !i.CanonicalURL.Known && i.CanonicalURL.Value != "" {
		return errors.New("unknown optional values must not carry a value")
	}
	if !i.GeographicRelevance.Known && (i.GeographicRelevance.Scope != "" || i.GeographicRelevance.Country != "" || i.GeographicRelevance.Name != "") {
		return errors.New("unknown geographic relevance must not carry a value")
	}
	if i.GeographicRelevance.Known && i.GeographicRelevance.Scope == "" && i.GeographicRelevance.Country == "" && i.GeographicRelevance.Name == "" {
		return errors.New("known geographic relevance must have a value")
	}
	if i.Provenance.SourceID != i.SourceID || i.Provenance.VerificationStatus == "" {
		return errors.New("provenance must identify the source and verification status")
	}
	if i.Origin != "live" && i.Origin != "fixture" && i.Origin != "manual" {
		return fmt.Errorf("invalid item origin %q", i.Origin)
	}
	return nil
}
func validateItemURL(raw string) error {
	u, e := url.Parse(raw)
	if e != nil {
		return e
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("canonical URL scheme must be HTTP or HTTPS")
	}
	if u.Host == "" || u.User != nil {
		return errors.New("canonical URL must have a host and no credentials")
	}
	return nil
}

type SourceState string

const (
	StateNeverChecked SourceState = "never_checked"
	StateHealthy      SourceState = "healthy"
	StateDegraded     SourceState = "degraded"
	StateFailed       SourceState = "failed"
	StateStale        SourceState = "stale"
	StateDisabled     SourceState = "disabled"
	StateUnknown      SourceState = "unknown"
)

type Source struct {
	ID                 string              `json:"id"`
	PackID             string              `json:"pack_id"`
	PackVersion        string              `json:"pack_version"`
	Publisher          string              `json:"publisher"`
	Type               string              `json:"type"`
	URL                string              `json:"url"`
	Category           string              `json:"category"`
	Language           string              `json:"language,omitempty"`
	Attribution        Attribution         `json:"attribution"`
	License            Licensing           `json:"licensing"`
	VerificationStatus string              `json:"verification_status"`
	Enabled            bool                `json:"enabled"`
	State              SourceState         `json:"state"`
	LastAttempt        Optional[time.Time] `json:"last_attempt"`
	LastSuccess        Optional[time.Time] `json:"last_success"`
	LastError          string              `json:"last_error,omitempty"`
	RefreshMinutes     int                 `json:"refresh_minutes,omitempty"`
	StaleAfterMinutes  int                 `json:"stale_after_minutes,omitempty"`
}
type Freshness string

const (
	FreshnessFresh   Freshness = "fresh"
	FreshnessStale   Freshness = "stale"
	FreshnessUnknown Freshness = "unknown"
	FreshnessFixture Freshness = "fixture"
)

func ItemFreshness(i Item, now time.Time) Freshness {
	if i.Origin == "fixture" {
		return FreshnessFixture
	}
	if i.RetrievedAt.IsZero() {
		return FreshnessUnknown
	}
	if i.ExpiresAt.Known && !now.Before(i.ExpiresAt.Value) {
		return FreshnessStale
	}
	return FreshnessUnknown
}

// ItemFreshnessWithThreshold uses declared source policy without conflating it
// with source availability. A missing policy or retrieval timestamp is unknown.
func ItemFreshnessWithThreshold(i Item, now time.Time, staleAfter time.Duration) Freshness {
	if i.Origin == "fixture" {
		return FreshnessFixture
	}
	if i.RetrievedAt.IsZero() || staleAfter <= 0 {
		return FreshnessUnknown
	}
	if now.Before(i.RetrievedAt) {
		return FreshnessUnknown
	}
	if i.ExpiresAt.Known && !now.Before(i.ExpiresAt.Value) {
		return FreshnessStale
	}
	if now.Sub(i.RetrievedAt) > staleAfter {
		return FreshnessStale
	}
	return FreshnessFresh
}
