package registry

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func manifest(t *testing.T, id, version string, deps ...ref) string {
	t.Helper()
	data := fixture(t, "testdata/skeleton.yaml")
	data = strings.Replace(data, "id: sample\n", "id: "+id+"\n", 1)
	data = strings.Replace(data, "version: 1.0.0\n", "version: "+version+"\n", 1)
	if len(deps) > 0 {
		dependencies := "dependencies:\n"
		for _, dep := range deps {
			dependencies += fmt.Sprintf("  - {id: %s, version: %s}\n", dep.id, dep.version)
		}
		data = strings.Replace(data, "dependencies: []\n", dependencies, 1)
	}
	return data
}

func write(t *testing.T, dir, name, data string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, dirs ...string) *Registry {
	t.Helper()
	catalog, err := Load(dirs)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func assertFailure(t *testing.T, want string, dirs ...string) {
	t.Helper()
	r, err := Load(dirs)
	if r != nil || err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected failure containing %q, got %v", want, err)
	}
}

func TestManifestDiscoveryAndVersions(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	large := "100000000000000000000.1.0"
	data := manifest(t, "alpha", "1.10.0")
	write(t, first, "nested/second.YML", data)
	write(t, first, "old.yaml", manifest(t, "alpha", "1.9.12"))
	write(t, first, "ignore.txt", "not a manifest")
	write(t, second, "new.yaml", manifest(t, "alpha", large))
	write(t, second, "other.yaml", fixture(t, "testdata/unverified.yaml"))

	r := load(t, first, second)
	versions, err := r.Versions("alpha")
	if err != nil || !reflect.DeepEqual(versions, []string{large, "1.10.0", "1.9.12"}) {
		t.Fatalf("versions %v, error %v", versions, err)
	}
	latest, err := r.Inspect("alpha", "")
	if err != nil || latest.Version != large {
		t.Fatalf("latest release %q, error %v", latest.Version, err)
	}
	exact, err := r.Inspect("alpha", "1.10.0")
	if err != nil || exact.ManifestPath != "nested/second.YML" || exact.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(data))) {
		t.Fatalf("unexpected exact release: %+v, error %v", exact, err)
	}
	if _, err := r.Inspect("alpha", "1.0.0"); err == nil {
		t.Fatal("unknown version accepted")
	}
	if _, err := r.Versions("missing"); err == nil {
		t.Fatal("unknown pack accepted")
	}
	if _, err := r.Resolve("../outside", ""); err == nil {
		t.Fatal("unknown pack path accepted")
	}
	a, _ := json.Marshal(r.Catalog())
	b, _ := json.Marshal(load(t, second, first).Catalog())
	if string(a) != string(b) {
		t.Fatal("export depends on root order")
	}
	stats := r.Statistics()
	if stats.PackCount != 2 || stats.VersionCount != 4 || stats.SourceCount != 1 ||
		stats.UnverifiedSources != 1 || stats.VerifiedSources != 0 || len(stats.GeographicCoverage) != 2 ||
		!reflect.DeepEqual(stats.Languages, []string{"en", "nb"}) ||
		!reflect.DeepEqual(stats.Categories, []string{"custom", "geographic"}) {
		t.Fatalf("unexpected statistics: %+v", stats)
	}
}

func TestRegistryValidation(t *testing.T) {
	dir := t.TempDir()
	data := manifest(t, "sample", "1.0.0")
	write(t, dir, "a.yaml", strings.Replace(data, "status: illustrative\n", "", 1))
	write(t, dir, "b.yaml", strings.Replace(data, "status: illustrative", "status: usable", 1))
	write(t, dir, "c.yaml", data+"command: forbidden\n")
	_, err := Load([]string{dir})
	for _, want := range []string{"a.yaml", "explicit status", "b.yaml", "at least one source", "c.yaml", "schema violation"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %q in error: %v", want, err)
		}
	}
	other := t.TempDir()
	write(t, other, "manifest.yaml", data)
	write(t, other, "copies/duplicate.yml", data)
	assertFailure(t, "duplicate release sample@1.0.0", other)
}

func TestPathSafety(t *testing.T) {
	root, external := t.TempDir(), t.TempDir()
	write(t, external, "outside.yaml", manifest(t, "external", "1.0.0"))
	write(t, root, "inside.yaml", manifest(t, "sample", "1.0.0"))
	assertFailure(t, "cannot contain '..'", root+string(os.PathSeparator)+"..")
	assertFailure(t, "nonempty", "")
	assertFailure(t, "not a directory", filepath.Join(root, "inside.yaml"))
	assertFailure(t, "no such file", filepath.Join(root, "missing"))

	for name, target := range map[string]string{
		"escape.yaml":   filepath.Join(external, "outside.yaml"),
		"subtree":       external,
		"internal.yaml": "inside.yaml",
	} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		assertFailure(t, "symlink", root)
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(root, "root-alias")
	if err := os.Symlink(external, alias); err != nil {
		t.Fatal(err)
	}
	assertFailure(t, "cannot use symlinks", alias)
	scope, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer scope.Close()
	if _, err := readRelease(scope, "../external.yaml"); err == nil {
		t.Fatal("escaping relative path accepted")
	}
	if _, err := readRelease(scope, filepath.Join(external, "outside.yaml")); err == nil {
		t.Fatal("absolute manifest path accepted")
	}
}

func TestResolve(t *testing.T) {
	root := t.TempDir()
	leaf := ref{"leaf", "1.2.0"}
	alpha := ref{"alpha", "1.0.0"}
	beta := ref{"beta", "2.0.0"}
	write(t, root, "leaf-old.yaml", manifest(t, leaf.id, leaf.version))
	write(t, root, "leaf-new.yaml", manifest(t, leaf.id, "2.0.0"))
	write(t, root, "alpha.yaml", manifest(t, alpha.id, alpha.version, leaf))
	write(t, root, "beta.yaml", manifest(t, beta.id, beta.version, leaf))
	write(t, root, "top.yaml", manifest(t, "top", "1.0.0", beta, alpha))
	result, err := load(t, root).Resolve("top", "")
	if err != nil {
		t.Fatal(err)
	}
	var actual []ref
	for _, release := range result {
		actual = append(actual, ref{release.ID, release.Version})
	}
	want := []ref{leaf, alpha, beta, {"top", "1.0.0"}}
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("resolved %v, want %v", actual, want)
	}

	// A broken older release is still a registry error.
	write(t, root, "top-old.yml", manifest(t, "top", "0.9.0", ref{"leaf", "0.9.0"}))
	assertFailure(t, "missing dependency leaf@0.9.0", root)
	if err := os.Remove(filepath.Join(root, "top-old.yml")); err != nil {
		t.Fatal(err)
	}
	write(t, root, "beta.yaml", manifest(t, beta.id, beta.version, ref{"leaf", "2.0.0"}))
	assertFailure(t, "conflicting exact versions of leaf", root)
	write(t, root, "beta.yaml", manifest(t, beta.id, beta.version, ref{"top", "1.0.0"}))
	assertFailure(t, "dependency cycle", root)
}

func TestReferenceCatalog(t *testing.T) {
	// Use an absolute operator-selected root without traversal components.
	dir, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	r := load(t, dir)
	stats := r.Statistics()
	if stats.PackCount != 10 || stats.VersionCount != 14 || stats.SourceCount != 64 || stats.VerifiedSources != 64 ||
		stats.UnverifiedSources != 0 || len(stats.GeographicCoverage) != 4 {
		t.Fatalf("unexpected built-in catalogue statistics: %+v", stats)
	}
	for _, filter := range []struct {
		filter Filter
		want   []string
	}{
		{Filter{Status: "usable", Verification: "verified"}, []string{"business", "business", "church", "it", "norway", "norway", "sirdal"}},
		{Filter{Category: "geographic", Language: "nb", Country: "no"}, []string{"norway", "norway", "sirdal", "sirdal"}},
		{Filter{Scope: "municipality", ScopeName: "SIRDAL KOMMUNE", Status: "illustrative"}, []string{"sirdal"}},
		{Filter{Text: "NÆRINGSLIV", Language: "en", Status: "usable"}, []string{"business", "business"}},
		{Filter{Text: "farming"}, []string{"agriculture"}},
		{Filter{Text: "grant opportunities"}, []string{"nonprofit"}},
		{Filter{Verification: "unverified"}, []string{}},
		{Filter{Text: "4228", Language: "nn", Status: "usable"}, []string{"sirdal"}},
		{Filter{Verification: "none"}, []string{"agriculture", "church", "construction", "nonprofit", "preparedness", "sirdal", "tourism"}},
	} {
		found := make([]string, 0)
		for _, release := range r.Search(filter.filter) {
			found = append(found, release.ID)
		}
		if !reflect.DeepEqual(found, filter.want) {
			t.Errorf("filter %+v = %v, want %v", filter.filter, found, filter.want)
		}
	}
	root := t.TempDir()
	write(t, root, "unverified.yaml", fixture(t, "testdata/unverified.yaml"))
	if got := load(t, root).Search(Filter{Verification: "unverified"}); len(got) != 1 {
		t.Fatalf("expected unverified match, got %v", got)
	}
}
