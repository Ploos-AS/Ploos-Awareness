package api

import (
	"context"
	"encoding/json"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine/storage"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadOnlyAPIResponsesFiltersPaginationAndErrors(t *testing.T) {
	db, e := storage.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	src := engine.Source{ID: "p/s", Publisher: "P", PackID: "p", PackVersion: "1.0.0", Type: "fixture", Category: "news", Enabled: true, State: engine.StateUnknown}
	if e = db.PutSources(context.Background(), []engine.Source{src}); e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"a", "b"} {
		i := engine.Item{SchemaVersion: "0.1", Identity: id, ID: engine.StableItemID(src.ID, id), SourceID: src.ID, Publisher: "P", Title: id, Summary: engine.Optional[string]{}, CanonicalURL: engine.Optional[string]{}, Category: "news", Kind: engine.KindNews, GeographicRelevance: engine.GeoRelevance{}, Language: engine.Optional[string]{Known: true, Value: "en"}, RetrievedAt: time.Now().UTC(), PublishedAt: engine.Optional[time.Time]{}, ExpiresAt: engine.Optional[time.Time]{}, Severity: engine.Optional[string]{}, Provenance: engine.Provenance{SourceID: src.ID, VerificationStatus: "unverified"}, Attribution: engine.Attribution{Publisher: "P"}, License: engine.Licensing{Identifier: "unknown"}, Origin: "fixture"}
		if id == "a" {
			i.GeographicRelevance = engine.GeoRelevance{Known: true, Scope: "municipality", Name: "Sirdal"}
			i.Severity = engine.Optional[string]{Known: true, Value: "high"}
		}
		if e = db.WriteItems(context.Background(), []engine.Item{i}); e != nil {
			t.Fatal(e)
		}
	}
	handler := New(db, "site", "Site", "en", "Europe/Oslo", 1, 1024).Handler()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/items?limit=1&language=en", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var payload envelope
	if e = json.Unmarshal(rec.Body.Bytes(), &payload); e != nil {
		t.Fatal(e)
	}
	if len(payload.Data.([]any)) != 1 || payload.Pagination == nil || payload.Pagination.Total != 2 || payload.Pagination.NextOffset == nil {
		t.Fatalf("bad pagination: %+v", payload)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/items", strings.NewReader("{}")))
	if rec.Code != 405 {
		t.Fatalf("write status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/items?limit=500", nil))
	if rec.Code != 400 {
		t.Fatalf("bad limit status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/items/absent", nil))
	if rec.Code != 404 {
		t.Fatalf("missing item status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health: %d %s", rec.Code, rec.Body)
	}
	for _, query := range []string{"source=p%2Fs", "category=news", "language=en", "geographic_relevance=Sirdal", "severity=high"} {
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/items?"+query, nil))
		if rec.Code != 200 {
			t.Fatalf("filter %s returned %d", query, rec.Code)
		}
		var filtered envelope
		if e = json.Unmarshal(rec.Body.Bytes(), &filtered); e != nil {
			t.Fatal(e)
		}
		if filtered.Pagination.Total == 0 {
			t.Fatalf("filter %s did not match", query)
		}
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/sources/p%2Fs", nil))
	if rec.Code != 200 {
		t.Fatalf("qualified source route=%d body=%s", rec.Code, rec.Body)
	}
}
func TestBoundedRequestAndGracefulShutdown(t *testing.T) {
	db, e := storage.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	srv := httptest.NewServer(New(db, "i", "n", "en", "UTC", 10, 1).Handler())
	req, _ := http.NewRequest("GET", srv.URL+"/healthz", strings.NewReader("too long"))
	req.ContentLength = 99
	resp, e := srv.Client().Do(req)
	if e != nil {
		t.Fatal(e)
	}
	if resp.StatusCode != 413 {
		t.Fatalf("request size status=%d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = srv.Config.Shutdown(ctx); e != nil {
		t.Fatal(e)
	}
	srv.Close()
}
