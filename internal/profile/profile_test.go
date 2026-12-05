package profile

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Ploos-AS/Ploos-Awareness/internal/registry"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func parse(t *testing.T, source string) Profile {
	t.Helper()
	p, err := Read(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func samplePack(t *testing.T) string {
	t.Helper()
	return strings.Replace(readFile(t, "../pack/testdata/valid.yaml"), "id: sample-pack\n", "status: usable\nid: sample-pack\n", 1)
}

func catalog(t *testing.T, dirs ...string) *registry.Registry {
	t.Helper()
	index, err := registry.Load(dirs)
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func save(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func replace(t *testing.T, input, old, new string) string {
	t.Helper()
	result := strings.Replace(input, old, new, 1)
	if result == input {
		t.Fatal("fixture replacement did not apply")
	}
	return result
}

func TestRejectInvalidProfiles(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	for _, tc := range []struct{ name, old, new, want string }{
		{"version", "version: 1.0.0", "version: invalid", "schema violation"},
		{"pack-version", "version: 1.2.3", "version: latest", "schema violation"},
		{"schema-version", "\"0.1\"", "\"0.2\"", "schema violation"},
		{"unknown-key", "preferred_language: nb", "preferred_language: nb\ncommand: run", "schema violation"},
		{"bad-status", "status: deployable", "status: usable", "schema violation"},
		{"duplicate-key", "preferred_language: nb", "preferred_language: nb\npreferred_language: en", "duplicate mapping key"},
		{"duplicate-pack", "  - {id: sample-pack, version: 1.2.3}", "  - {id: sample-pack, version: 1.2.3}\n  - {id: sample-pack, version: 2.0.0}", "multiple selections"},
		{"bad-timezone", "Europe/Oslo", "Europe/Not-A-Zone", "unknown IANA timezone"},
		{"timezone-path", "Europe/Oslo", "/etc/localtime", "schema violation"},
		{"untranslated-locale", "preferred_language: nb", "preferred_language: fr", "needs a profile translation"},
		{"unsafe-refresh", "demo-feed: 15", "demo-feed: 4", "schema violation"},
		{"credentials", "demo-feed: 15", "demo-feed: {url: 'https://user:pass@publisher.example/'}", "schema violation"},
		{"verification-override", "demo-feed: high", "demo-feed: {verification: verified}", "schema violation"},
		{"license-override", "max_days: 1", "max_days: 1, license: MIT", "schema violation"},
		{"duplicate-category", "[sample-pack/status]", "[sample-pack/status, sample-pack/status]", "schema violation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Read(strings.NewReader(replace(t, body, tc.old, tc.new)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestCompositionAndReports(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	rawPack := samplePack(t)
	root := t.TempDir()
	save(t, root, "sample.yaml", rawPack)
	index := catalog(t, root)
	p := parse(t, body)
	resolved, err := Compose(p, index)
	if err != nil {
		t.Fatal(err)
	}
	source := resolved.Sources[0]
	release, err := index.Inspect("sample-pack", "")
	if err != nil || !reflect.DeepEqual(source.Declared, release.Sources[0]) {
		t.Fatalf("declared metadata changed: %+v, %v", source.Declared, err)
	}
	if source.Ref != "sample-pack/demo-feed" || source.EffectiveURL != "https://publisher.example/nb/atom" ||
		source.Priority != "high" || source.RefreshMinutes != 15 || source.RetentionDays != 1 ||
		source.Declared.RefreshMinutes != 5 || source.Declared.RetentionDays != 2 {
		t.Fatalf("wrong effective or declared values: %+v", source)
	}
	if len(resolved.NotificationRules) != 1 || !slices.Equal(resolved.NotificationRules[0].Sources, []string{source.Ref}) {
		t.Fatalf("notification rules: %+v", resolved.NotificationRules)
	}
	if len(resolved.DashboardSections) != 1 || resolved.DashboardSections[0].Ref != "sample-pack/detail" {
		t.Fatalf("dashboard sections: %+v", resolved.DashboardSections)
	}
	origin := resolved.Provenance().Sources[0]
	if origin.Verification != source.Declared.Verification || origin.Attribution != source.Declared.Attribution ||
		origin.Pack.Version != "1.2.3" || origin.Pack.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(rawPack))) ||
		!slices.Equal(origin.PackLanguages, []string{"en", "nb"}) {
		t.Fatalf("lost provenance: %+v", origin)
	}
	if l := resolved.Licensing(); l.Sources[0].License != source.Declared.License || l.Packs[0].License != "MIT" {
		t.Fatalf("lost license: %+v", l)
	}

	// Every export is byte-identical when the same manifests are read again.
	repeated, err := Compose(parse(t, body), catalog(t, root))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]any{{resolved, repeated}, {resolved.Lock(), repeated.Lock()},
		{resolved.Inventory(), repeated.Inventory()}, {resolved.Provenance(), repeated.Provenance()},
		{resolved.Licensing(), repeated.Licensing()}} {
		a, b := encode(t, pair[0]), encode(t, pair[1])
		if !json.Valid(a) || !bytes.Equal(a, b) {
			t.Fatalf("nonreproducible %T export", pair[0])
		}
	}
	var opml, again bytes.Buffer
	if err := resolved.WriteOPML(&opml); err != nil {
		t.Fatal(err)
	}
	if err := repeated.WriteOPML(&again); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opml.Bytes(), again.Bytes()) || !strings.Contains(opml.String(), "/nb/atom") ||
		strings.Contains(opml.String(), "/notice") {
		t.Fatalf("unexpected OPML: %s", opml.String())
	}

	lock := encode(t, resolved.Lock())
	if err := resolved.ValidateLock(bytes.NewReader(lock)); err != nil {
		t.Fatal(err)
	}
	if err := resolved.ValidateLock(bytes.NewReader(append(slices.Clone(lock), ' '))); err == nil {
		t.Fatal("accepted noncanonical lockfile")
	}
	save(t, root, "sample.yaml", rawPack+"# Local change to manifest bytes\n")
	drifted, err := Compose(p, catalog(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if err := drifted.ValidateLock(bytes.NewReader(lock)); err == nil {
		t.Fatal("accepted stale manifest checksum")
	}
	modified, err := Compose(parse(t, body+"# Local profile change\n"), index)
	if err != nil {
		t.Fatal(err)
	}
	if err := modified.ValidateLock(bytes.NewReader(lock)); err == nil {
		t.Fatal("accepted stale profile checksum")
	}
}

func encode(t *testing.T, value any) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := WriteJSON(&out, value); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestUnsafeAndIncompatibleSelections(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	root := t.TempDir()
	save(t, root, "sample.yaml", samplePack(t))
	index := catalog(t, root)
	for _, tc := range []struct{ name, old, new, want string }{
		{"unknown-release", "version: 1.2.3", "version: 1.2.4", "unknown release"},
		{"unknown-category", "enabled_categories: [sample-pack/status]", "enabled_categories: [sample-pack/unknown]", "unknown enabled category"},
		{"unknown-disabled-source", "preferred_language: nb", "preferred_language: nb\ndisabled_sources: [sample-pack/unknown]", "unknown disabled source"},
		{"override-disabled-source", "preferred_language: nb", "preferred_language: nb\ndisabled_sources: [sample-pack/demo-feed]", "inactive source"},
		{"override-unknown-source", "demo-feed: high", "unknown: high", "unknown override source"},
		{"faster-than-publisher", "demo-feed: 15", "demo-feed: 4", "schema violation"},
		{"beyond-freshness", "demo-feed: 15", "demo-feed: 61", "freshness thresholds"},
		{"unknown-section", "sample-pack/detail]", "sample-pack/missing]", "unknown or inactive dashboard section"},
		{"other-country", "country: \"NO\"", "country: \"SE\"", "conflicts with the profile's country"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Read(strings.NewReader(replace(t, body, tc.old, tc.new)))
			if err == nil {
				_, err = Compose(p, index)
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
	// Extend the source interval while keeping the manifest itself valid.
	save(t, root, "sample.yaml", replace(t, samplePack(t), "refresh_minutes: 5", "refresh_minutes: 30"))
	if _, err := Compose(parse(t, body), catalog(t, root)); err == nil || !strings.Contains(err.Error(), "declared refresh") {
		t.Fatalf("expected semantic rejection of faster polling, got %v", err)
	}
	save(t, root, "sample.yaml", replace(t, samplePack(t), "stale_after_minutes: 60", "stale_after_minutes: 2000"))
	if _, err := Compose(parse(t, body), catalog(t, root)); err == nil || !strings.Contains(err.Error(), "retention cap") {
		t.Fatalf("expected semantic rejection of premature expiry, got %v", err)
	}
}

func TestUnverifiedAndIllustrativeRemainRestricted(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	rawPack := replace(t, samplePack(t), "status: verified", "status: unverified")
	root := t.TempDir()
	save(t, root, "sample.yaml", rawPack)
	resolved, err := Compose(parse(t, body), catalog(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Sources[0].Declared.Verification.Status != "unverified" || len(resolved.NotificationRules) != 0 {
		t.Fatal("unverified source was promoted")
	}
	var out bytes.Buffer
	if err := resolved.WriteOPML(&out); err != nil || strings.Contains(out.String(), "/nb/atom") {
		t.Fatalf("unverified source emitted as a subscription: %s, %v", out.String(), err)
	}

	save(t, root, "sample.yaml", replace(t, rawPack, "status: usable", "status: illustrative"))
	index := catalog(t, root)
	if _, err := Compose(parse(t, body), index); err == nil || !strings.Contains(err.Error(), "illustrative pack") {
		t.Fatalf("deployable profile accepted illustrative pack: %v", err)
	}
	preview, err := Compose(parse(t, replace(t, body, "status: deployable", "status: illustrative")), index)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Inventory().ProfileStatus != "illustrative" || preview.Lock().ProfileStatus != "illustrative" {
		t.Fatal("illustrative status missing from exports")
	}
	out.Reset()
	if err := preview.WriteOPML(&out); err == nil || out.Len() != 0 {
		t.Fatal("illustrative profile exported OPML")
	}
}

func TestDependencyClosureAndConflict(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	body = replace(t, body, "  - {id: sample-pack, version: 1.2.3}", "  - {id: sample-pack, version: 1.2.3}\n  - {id: second, version: 1.2.3}")
	root := t.TempDir()
	original := samplePack(t)
	leaf := strings.ReplaceAll(replace(t, original, "id: sample-pack", "id: leaf"), "https://publisher.example/", "https://leaf.example/")
	second := strings.ReplaceAll(replace(t, original, "id: sample-pack", "id: second"), "https://publisher.example/", "https://second.example/")
	withDependency := func(manifest, version string) string {
		return replace(t, manifest, "dependencies: []", "dependencies: [{id: leaf, version: "+version+"}]")
	}
	save(t, root, "sample.yaml", withDependency(original, "1.2.3"))
	save(t, root, "second.yaml", withDependency(second, "1.2.3"))
	save(t, root, "leaf.yaml", leaf)
	save(t, root, "leaf-new.yaml", replace(t, leaf, "version: 1.2.3", "version: 2.0.0"))

	p := parse(t, body)
	index := catalog(t, root)
	composed, err := Compose(p, index)
	if err != nil || len(composed.Packs) != 3 {
		t.Fatalf("did not resolve shared dependency: %+v, %v", composed.Packs, err)
	}
	if got := composed.Lock().Packs[0]; got.ID != "leaf" || got.Version != "1.2.3" {
		t.Fatalf("lock did not pin transitive dependency: %+v", got)
	}
	slices.Reverse(p.Packs)
	reversed, err := Compose(p, index)
	if err != nil || !bytes.Equal(encode(t, composed), encode(t, reversed)) {
		t.Fatalf("root selection order affected resolution: %v", err)
	}
	save(t, root, "second.yaml", withDependency(second, "2.0.0"))
	if _, err := Compose(p, catalog(t, root)); err == nil || !strings.Contains(err.Error(), "conflicting exact versions") {
		t.Fatalf("did not reject conflicting dependency versions: %v", err)
	}
	save(t, root, "second.yaml", withDependency(second, "3.0.0"))
	if _, err := registry.Load([]string{root}); err == nil || !strings.Contains(err.Error(), "missing dependency") {
		t.Fatalf("did not reject an unresolved dependency: %v", err)
	}
	save(t, root, "second.yaml", withDependency(second, "1.2.3"))
	save(t, root, "leaf.yaml", replace(t, leaf, "dependencies: []", "dependencies: [{id: second, version: 1.2.3}]"))
	if _, err := registry.Load([]string{root}); err == nil || !strings.Contains(err.Error(), "dependency cycle") {
		t.Fatalf("did not reject a dependency cycle: %v", err)
	}
}

func TestRejectCrossPackDuplicateSources(t *testing.T) {
	body := readFile(t, "testdata/local.yaml")
	body = replace(t, body, "  - {id: sample-pack, version: 1.2.3}", "  - {id: sample-pack, version: 1.2.3}\n  - {id: second, version: 1.2.3}")
	// Exclude all second-pack categories and explicitly disable its duplicate.
	body = replace(t, body, "enabled_categories: [sample-pack/status]", "enabled_categories: [sample-pack/status]\ndisabled_sources: [second/demo-feed]")
	root := t.TempDir()
	original := samplePack(t)
	duplicate := replace(t, original, "id: sample-pack", "id: second")
	save(t, root, "sample.yaml", original)
	for name, second := range map[string]string{
		"same metadata":        duplicate,
		"conflicting metadata": replace(t, duplicate, "identifier: CC-BY-4.0", "identifier: All-Rights-Reserved"),
		"normalized endpoint":  replace(t, duplicate, "https://publisher.example/atom", "https://PUBLISHER.example:443/%61tom"),
	} {
		t.Run(name, func(t *testing.T) {
			save(t, root, "second.yaml", second)
			_, err := Compose(parse(t, body), catalog(t, root))
			if err == nil || !strings.Contains(err.Error(), "duplicate source URL") {
				t.Fatalf("duplicate source hidden by filtering: %v", err)
			}
		})
	}
}

func TestReferenceProfilePrecedenceAndRetention(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	index := catalog(t, root)
	p := parse(t, readFile(t, "../../profiles/starter/small-business.yaml"))
	if r, err := Compose(p, index); err != nil || len(r.DashboardSections) < 4 ||
		r.DashboardSections[0].Ref != "business/business-administration" ||
		r.DashboardSections[1].Ref != "business/business-news" || r.DashboardSections[2].Ref != "business/tax-accounting" {
		t.Fatalf("section ordering: %+v, %v", r.DashboardSections, err)
	}
	p.DashboardSectionOrder = nil
	p.DisabledSources = []string{"business/ssb-labour-and-wages"}
	p.PriorityOverrides = nil
	p.RefreshOverrides = nil
	p.Retention.MaxDays = 365
	enabled := []string{"business/training", "it/cybersecurity"}
	p.EnabledCategories = &enabled
	r, err := Compose(p, index)
	if err != nil || len(r.Sources) != 1 || r.Sources[0].Ref != "it/ncsc-public-updates" ||
		r.Sources[0].RetentionDays != 30 || r.Sources[0].Declared.License.Identifier != "OGL-UK-3.0" {
		t.Fatalf("unexpected filtering or retention: %+v, %v", r.Sources, err)
	}
}

func TestBusinessReferenceCompositionAndDeterministicExports(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	index := catalog(t, root)
	for _, id := range []string{"small-business", "sirdal-small-business", "business-it-professional"} {
		t.Run(id, func(t *testing.T) {
			p := parse(t, readFile(t, "../../profiles/starter/"+id+".yaml"))
			first, err := Compose(p, index)
			if err != nil {
				t.Fatal(err)
			}
			second, err := Compose(p, index)
			if err != nil {
				t.Fatal(err)
			}
			var release, feedCount, bookmarkCount int
			for _, pack := range first.Lock().Packs {
				if pack.ID == "business" && pack.Version == "0.1.1" && len(pack.SHA256) == 64 {
					release++
				}
			}
			businessURLs := map[string]bool{}
			for _, source := range first.Sources {
				if source.Pack.ID != "business" {
					continue
				}
				if source.Declared.Verification.Status != "verified" || source.Declared.Attribution.Publisher == "" ||
					source.Declared.Verification.EvidenceURL == "" || source.Declared.License.Identifier == "" {
					t.Fatalf("business source provenance or licensing was lost: %+v", source)
				}
				if businessURLs[source.Declared.URL] {
					t.Fatalf("duplicate Business source URL %s", source.Declared.URL)
				}
				businessURLs[source.Declared.URL] = true
				if source.Declared.Type == "rss" || source.Declared.Type == "atom" {
					feedCount++
				} else if source.Declared.Type == "manual-link" {
					bookmarkCount++
					if source.Declared.RefreshMinutes != 0 || source.Declared.StaleAfterMinutes != 0 {
						t.Fatalf("bookmark has polling freshness: %+v", source)
					}
				}
			}
			wantFeeds, wantBookmarks := 4, 14
			if id == "sirdal-small-business" {
				wantFeeds, wantBookmarks = 3, 11
			}
			if id == "business-it-professional" {
				wantFeeds, wantBookmarks = 4, 10
			}
			if release != 1 || feedCount != wantFeeds || bookmarkCount != wantBookmarks {
				t.Fatalf("release/source counts: release=%d feeds=%d bookmarks=%d", release, feedCount, bookmarkCount)
			}
			var opml1, opml2 bytes.Buffer
			if err := first.WriteOPML(&opml1); err != nil {
				t.Fatal(err)
			}
			if err := second.WriteOPML(&opml2); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(opml1.Bytes(), opml2.Bytes()) {
				t.Fatal("Business OPML was not deterministic")
			}
			for name, value := range map[string]any{"inventory": first.Inventory(), "provenance": first.Provenance(), "licensing": first.Licensing(), "lock": first.Lock()} {
				var one, two bytes.Buffer
				if err := WriteJSON(&one, value); err != nil {
					t.Fatal(err)
				}
				if err := WriteJSON(&two, value); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(one.Bytes(), two.Bytes()) {
					t.Fatalf("%s export was not deterministic", name)
				}
			}
			if err := first.ValidateLock(bytes.NewReader(encode(t, first.Lock()))); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSirdalReferenceComposition(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	index := catalog(t, root)
	for _, tc := range []struct {
		group, id, locale, status string
	}{
		{"starter", "sirdal-local", "nn", "deployable"},
		{"starter", "sirdal-small-business", "nb", "deployable"},
		{"starter", "sirdal-it-professional", "en", "deployable"},
		{"starter", "sirdal-church", "nn", "deployable"},
		{"examples", "sirdal-tourism", "nn", "illustrative"},
		{"examples", "sirdal-nonprofit", "nn", "illustrative"},
		{"examples", "sirdal-preparedness", "nn", "illustrative"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := parse(t, readFile(t, "../../profiles/"+tc.group+"/"+tc.id+".yaml"))
			r, err := Compose(p, index)
			if err != nil {
				t.Fatal(err)
			}
			if r.Profile.PreferredLanguage != tc.locale || r.Profile.Status != tc.status ||
				r.Profile.GeographicScope.Name["nn"] != "Sirdal kommune" || len(r.Profile.Name) != 3 {
				t.Fatalf("profile localization or status: %+v", r.Profile)
			}
			lock := r.Lock()
			var found bool
			for _, release := range lock.Packs {
				if release.ID == "sirdal" && release.Version == "0.1.1" && len(release.SHA256) == 64 {
					found = true
				}
			}
			if !found || r.Provenance().ProfileStatus != tc.status {
				t.Fatal("missing Sirdal release checksum or profile status")
			}
			var bookmarks, feeds int
			for _, entry := range r.Provenance().Sources {
				if entry.Pack.ID == "sirdal" {
					bookmarks++
					if entry.Type != "manual-link" || entry.Verification.Status != "verified" ||
						entry.Verification.EvidenceURL == "" || entry.Language == "" ||
						entry.PackScope.Kind != "municipality" || entry.Attribution.Publisher == "" {
						t.Fatalf("lost Sirdal provenance: %+v", entry)
					}
				} else if entry.Type == "rss" || entry.Type == "atom" {
					feeds++
				}
			}
			if bookmarks == 0 {
				t.Fatal("expected at least one Sirdal bookmark")
			}
			var out bytes.Buffer
			err = r.WriteOPML(&out)
			if tc.status == "illustrative" {
				if err == nil || out.Len() != 0 {
					t.Fatal("illustrative profile exported subscriptions")
				}
			} else if err != nil || feeds == 0 || strings.Count(out.String(), `type="rss"`) != feeds {
				t.Fatalf("OPML should include only inherited feeds: %v, %s", err, out.String())
			}
			if err := r.ValidateLock(bytes.NewReader(encode(t, lock))); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChurchReferenceCompositionAndDeterministicExports(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	index := catalog(t, root)
	for _, id := range []string{"church-norway", "sirdal-church"} {
		t.Run(id, func(t *testing.T) {
			p := parse(t, readFile(t, "../../profiles/starter/"+id+".yaml"))
			first, err := Compose(p, index)
			if err != nil {
				t.Fatal(err)
			}
			second, err := Compose(p, index)
			if err != nil {
				t.Fatal(err)
			}
			var churchSources int
			for _, source := range first.Sources {
				if source.Pack.ID != "church" {
					continue
				}
				churchSources++
				if source.Declared.Type != "manual-link" || source.Declared.Verification.Status != "verified" ||
					source.Declared.Attribution.Publisher == "" || source.Declared.License.Identifier != "Link-only · rights not granted" ||
					source.RefreshMinutes != 0 || source.RetentionDays != 0 {
					t.Fatalf("Church source metadata was not retained as a non-polled bookmark: %+v", source)
				}
			}
			if churchSources != 16 {
				t.Fatalf("got %d Church sources, want 16", churchSources)
			}
			for _, pack := range first.Packs {
				if pack.ID == "preparedness" {
					t.Fatal("Church profiles must not imply the optional Preparedness pack")
				}
			}
			var opml1, opml2 bytes.Buffer
			if err := first.WriteOPML(&opml1); err != nil {
				t.Fatal(err)
			}
			if err := second.WriteOPML(&opml2); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(opml1.Bytes(), opml2.Bytes()) {
				t.Fatal("OPML export was not deterministic")
			}
			for name, value := range map[string]any{
				"inventory": first.Inventory(), "provenance": first.Provenance(),
				"licensing": first.Licensing(), "lock": first.Lock(),
			} {
				var one, two bytes.Buffer
				if err := WriteJSON(&one, value); err != nil {
					t.Fatal(err)
				}
				var other any
				switch name {
				case "inventory":
					other = second.Inventory()
				case "provenance":
					other = second.Provenance()
				case "licensing":
					other = second.Licensing()
				case "lock":
					other = second.Lock()
				}
				if err := WriteJSON(&two, other); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(one.Bytes(), two.Bytes()) {
					t.Fatalf("%s export was not deterministic", name)
				}
			}
		})
	}
}
