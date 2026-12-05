package storage

import (
	"context"
	"database/sql"
	"errors"
	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func item(source, id string, at time.Time) engine.Item {
	return engine.Item{SchemaVersion: engine.ItemSchemaVersion, ID: engine.StableItemID(source, id), Identity: id, SourceID: source, Publisher: "Publisher", Title: id, Summary: engine.Optional[string]{}, CanonicalURL: engine.Optional[string]{}, Category: "news", Kind: engine.KindNews, GeographicRelevance: engine.GeoRelevance{}, Language: engine.Optional[string]{}, RetrievedAt: at, PublishedAt: engine.Optional[time.Time]{}, ExpiresAt: engine.Optional[time.Time]{}, Severity: engine.Optional[string]{}, Provenance: engine.Provenance{SourceID: source, VerificationStatus: "unverified"}, Attribution: engine.Attribution{Publisher: "Publisher"}, License: engine.Licensing{Identifier: "unknown"}, Origin: "fixture"}
}
func TestMigrationPersistenceDedupeAndHealth(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	src := engine.Source{ID: "p/s", PackID: "p", PackVersion: "1.0.0", Publisher: "P", Type: "fixture", Category: "news", Enabled: true, State: engine.StateUnknown}
	if err = s.PutSources(context.Background(), []engine.Source{src}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	i := item(src.ID, "a", now)
	if err = s.WriteItems(context.Background(), []engine.Item{i, i}); err != nil {
		t.Fatal(err)
	}
	_, count, err := s.Items(context.Background(), Filter{Limit: 10})
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err = s.RecordHealth(context.Background(), src.ID, engine.StateHealthy, &now, &now, ""); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	found, err := s.Item(context.Background(), i.ID)
	if err != nil || found.Title != i.Title {
		t.Fatalf("reopen item=%+v err=%v", found, err)
	}
	sources, err := s.Sources(context.Background())
	if err != nil || sources[0].State != engine.StateHealthy {
		t.Fatalf("health=%+v err=%v", sources, err)
	}
	if err = s.PutSources(context.Background(), []engine.Source{src}); err != nil {
		t.Fatal(err)
	}
	sources, err = s.Sources(context.Background())
	if err != nil || sources[0].State != engine.StateHealthy {
		t.Fatalf("health lost on source refresh: %+v err=%v", sources, err)
	}
	purgedHealth, err := s.PurgeHealth(context.Background(), 1, time.Now().AddDate(0, 0, 3))
	if err != nil || purgedHealth != 1 {
		t.Fatalf("health retention purged=%d err=%v", purgedHealth, err)
	}
	var version int
	if err = s.DB().QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != SchemaVersion {
		t.Fatalf("version=%d err=%v", version, err)
	}
}
func TestConcurrentReadsAndWrites(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	src := engine.Source{ID: "p/s", Publisher: "P", State: engine.StateUnknown}
	if err = s.PutSources(context.Background(), []engine.Source{src}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 10)
	now := time.Now().UTC()
	for n := 0; n < 5; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				i := item(src.ID, string(rune('a'+n))+string(rune('a'+j)), now)
				if e := s.WriteItems(context.Background(), []engine.Item{i}); e != nil {
					errCh <- e
					return
				}
				if _, _, e := s.Items(context.Background(), Filter{Limit: 5}); e != nil {
					errCh <- e
					return
				}
			}
		}(n)
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		t.Error(e)
	}
}
func TestPurgeAndMissingItem(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	src := engine.Source{ID: "p/s", Publisher: "P"}
	if err = s.PutSources(context.Background(), []engine.Source{src}); err != nil {
		t.Fatal(err)
	}
	i := item(src.ID, "old", time.Now().AddDate(0, 0, -10))
	if err = s.WriteItems(context.Background(), []engine.Item{i}); err != nil {
		t.Fatal(err)
	}
	n, err := s.Purge(context.Background(), 2, time.Now())
	if err != nil || n != 1 {
		t.Fatalf("purged=%d err=%v", n, err)
	}
	_, err = s.Item(context.Background(), i.ID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing item err=%v", err)
	}
}

func TestRejectsNewerSchemaAndUnsafeDatabasePaths(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future.sqlite")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("database file permissions=%v err=%v", info.Mode().Perm(), err)
	}
	if _, err = store.DB().Exec("PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(path); err == nil {
		t.Fatal("opened database from newer schema")
	}
	if _, err = Open(filepath.Join(t.TempDir(), "bad?mode=memory")); err == nil {
		t.Fatal("accepted SQLite URI options in path")
	}
}
