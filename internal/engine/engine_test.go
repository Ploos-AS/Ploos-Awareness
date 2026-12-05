package engine

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigResolvesDeployableProfileAndRejectsIllustrative(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	data, err := os.ReadFile(filepath.Join(root, "config/engine.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	rc, err := ReadConfig(bytes.NewReader(data), root)
	if err != nil {
		t.Fatal(err)
	}
	if rc.Resolved.Profile.Status != "deployable" {
		t.Fatal("profile status lost")
	}
	bad := bytes.Replace(data, []byte("profiles/starter/norway.yaml"), []byte("profiles/examples/sirdal-tourism.yaml"), 1)
	bad = bytes.Replace(bad, []byte("profiles/exports/norway/composition.lock.json"), []byte("profiles/exports/sirdal-tourism/composition.lock.json"), 1)
	if _, err := ReadConfig(bytes.NewReader(bad), root); err == nil {
		t.Fatal("expected illustrative profile rejection")
	}
}
func TestConfigRejectsNetworkDefaultAndUnsafePaths(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	data, _ := os.ReadFile(filepath.Join(root, "config/engine.yaml"))
	for _, replacement := range [][]byte{[]byte("mode: restricted\n  allowed_hosts: []"), []byte("path: /tmp/../secret.db")} {
		bad := bytes.Replace(data, []byte("mode: disabled\n  allowed_hosts: []"), replacement, 1)
		if bytes.Equal(bad, data) {
			bad = bytes.Replace(data, []byte("/var/lib/awareness/engine.db"), replacement, 1)
		}
		if _, err := ReadConfig(bytes.NewReader(bad), root); err == nil {
			t.Fatalf("accepted invalid config %s", replacement)
		}
	}
	if _, err := safeConfigPath(root, "../../etc/passwd"); err == nil {
		t.Fatal("accepted path escape")
	}
	outside := t.TempDir()
	link := filepath.Join(root, "engine-test-link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(link) })
	if _, err := safeConfigPath(root, "engine-test-link/file"); err == nil {
		t.Fatal("accepted symlink escape")
	}
}
func TestItemValidationStableIDAndUnknowns(t *testing.T) {
	unknown, err := json.Marshal(Optional[time.Time]{})
	if err != nil || string(unknown) != `{"known":false}` {
		t.Fatalf("unknown value JSON=%s err=%v", unknown, err)
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	i := Item{SchemaVersion: ItemSchemaVersion, Identity: "x", SourceID: "pack/a", Publisher: "P", Title: "T", Summary: Optional[string]{}, CanonicalURL: Optional[string]{}, Category: "news", Kind: KindNews, GeographicRelevance: GeoRelevance{}, Language: Optional[string]{}, RetrievedAt: now, PublishedAt: Optional[time.Time]{}, ExpiresAt: Optional[time.Time]{}, Severity: Optional[string]{}, Provenance: Provenance{SourceID: "pack/a", VerificationStatus: "unverified"}, Attribution: Attribution{Publisher: "P"}, License: Licensing{Identifier: "unknown"}, Origin: "manual"}
	i.ID = StableItemID(i.SourceID, i.Identity)
	if err := i.Validate(); err != nil {
		t.Fatal(err)
	}
	i.ID = "arbitrary"
	if err := i.Validate(); err == nil {
		t.Fatal("accepted unstable id")
	}
	i.ID = StableItemID(i.SourceID, i.Identity)
	i.PublishedAt = Optional[time.Time]{Known: false, Value: now}
	if err := i.Validate(); err == nil {
		t.Fatal("unknown timestamp had a value")
	}
	i.PublishedAt = Optional[time.Time]{}
	i.CanonicalURL = Optional[string]{Known: true, Value: "file:///etc/passwd"}
	i.ID = StableItemID(i.SourceID, i.CanonicalURL.Value)
	if err := i.Validate(); err == nil {
		t.Fatal("accepted unsafe canonical URL scheme")
	}
	i.CanonicalURL = Optional[string]{Known: true, Value: "https://user:password@example.org/item"}
	i.ID = StableItemID(i.SourceID, i.CanonicalURL.Value)
	if err := i.Validate(); err == nil {
		t.Fatal("accepted embedded canonical URL credentials")
	}
}
func TestFreshnessIsSeparateAndFixturesNeverFresh(t *testing.T) {
	now := time.Now().UTC()
	i := Item{Origin: "fixture", RetrievedAt: now}
	if got := ItemFreshness(i, now); got != FreshnessFixture {
		t.Fatalf("fixture freshness=%s", got)
	}
	i.Origin = "live"
	i.ExpiresAt = Optional[time.Time]{Known: true, Value: now.Add(-time.Minute)}
	if got := ItemFreshness(i, now); got != FreshnessStale {
		t.Fatalf("expired freshness=%s", got)
	}
}
func TestHealthStates(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	now := time.Now()
	cases := []struct {
		name    string
		enabled bool
		attempt time.Time
		success *time.Time
		ok      bool
		want    SourceState
	}{{"disabled", false, time.Time{}, nil, false, StateDisabled}, {"never", true, time.Time{}, nil, false, StateNeverChecked}, {"healthy", true, now, nil, true, StateHealthy}, {"failed", true, now, nil, false, StateFailed}, {"degraded", true, now, &now, false, StateDegraded}, {"stale", true, now, &old, false, StateStale}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HealthAfterCheck(c.enabled, c.attempt, c.success, c.ok, time.Minute, now); got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestSourceRegistryIsStableAndRejectsDuplicates(t *testing.T) {
	sources := []Source{{ID: "z/source", Enabled: true, State: StateUnknown}, {ID: "a/source", Enabled: false, State: StateDisabled}}
	registry, err := NewSourceRegistry(sources)
	if err != nil {
		t.Fatal(err)
	}
	all := registry.All()
	if all[0].ID != "a/source" {
		t.Fatalf("order=%v", all)
	}
	if _, ok := registry.Get("z/source"); !ok {
		t.Fatal("source lookup failed")
	}
	if _, err := NewSourceRegistry([]Source{sources[0], sources[0]}); err == nil {
		t.Fatal("duplicate source accepted")
	}
}
