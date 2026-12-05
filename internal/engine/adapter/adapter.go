// Package adapter contains the engine adapter contract and a deterministic fixture.
package adapter

import (
	"context"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	"time"
)

type Capabilities struct {
	SourceTypes     []string
	NetworkRequired bool
	MaxItems        int
}
type Source struct {
	ID         string
	Type       string
	URL        string
	RateLimit  time.Duration
	StaleAfter time.Duration
}
type FetchResult struct {
	RetrievedAt time.Time
	Items       []engine.Item
	NotModified bool
	FreshUntil  time.Time
}
type SourceError struct {
	Retryable bool
	Err       error
}

func (e SourceError) Error() string {
	if e.Err == nil {
		return "source error"
	}
	return e.Err.Error()
}
func (e SourceError) Unwrap() error { return e.Err }

type Adapter interface {
	Capabilities() Capabilities
	Fetch(context.Context, Source) (FetchResult, error)
}

// Fixture returns fixed records and never reports them as live publisher data.
type Fixture struct{ Now time.Time }

func (f Fixture) Capabilities() Capabilities {
	return Capabilities{SourceTypes: []string{"fixture"}, NetworkRequired: false, MaxItems: 10}
}
func (f Fixture) Fetch(ctx context.Context, s Source) (FetchResult, error) {
	select {
	case <-ctx.Done():
		return FetchResult{}, ctx.Err()
	default:
	}
	now := f.Now.UTC()
	if now.IsZero() {
		now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	}
	item := engine.Item{SchemaVersion: engine.ItemSchemaVersion, SourceID: s.ID, Publisher: "Fixture publisher", Title: "Deterministic development fixture", Summary: engine.Optional[string]{Known: false}, CanonicalURL: engine.Optional[string]{Known: false}, Category: "fixture", Kind: engine.KindNews, GeographicRelevance: engine.GeoRelevance{Known: false}, Language: engine.Optional[string]{Known: false}, RetrievedAt: now, PublishedAt: engine.Optional[time.Time]{Known: false}, ExpiresAt: engine.Optional[time.Time]{Known: false}, Severity: engine.Optional[string]{Known: false}, Provenance: engine.Provenance{SourceID: s.ID, VerificationStatus: "unverified"}, Origin: "fixture", Identity: "fixture:deterministic", ID: engine.StableItemID(s.ID, "fixture:deterministic")}
	return FetchResult{RetrievedAt: now, Items: []engine.Item{item}, FreshUntil: now.Add(s.StaleAfter)}, nil
}
