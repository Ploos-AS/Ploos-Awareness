package pack

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Ploos-AS/Ploos-Awareness/internal/manifest"
)

func fixture(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("testdata/valid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func loadPack(t *testing.T, manifest string) Pack {
	t.Helper()
	p, err := Read(strings.NewReader(manifest))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRead(t *testing.T) {
	data := fixture(t)
	good := loadPack(t, data)
	if good.ID != "sample-pack" || len(good.Sources) != 2 {
		t.Fatalf("unexpected manifest: %v", good.ID)
	}
	for _, kind := range []string{"rss", "json-api", "xml-api", "website-monitoring", "rss-bridge", "rsshub"} {
		t.Run(kind, func(t *testing.T) {
			loadPack(t, strings.Replace(data, "type: atom", "type: "+kind, 1))
		})
	}
	tests := []struct{ name, old, replacement, want string }{
		{"unknown-field", "type: atom", "type: atom\n    command: run", "schema violation"},
		{"schema-version", "\"0.1\"", "\"0.2\"", "/schema_version"},
		{"invalid-version", "version: 1.2.3", "version: \"1.2\"", "/version"},
		{"duplicate-key", "type: atom", "type: atom\n    type: rss", "duplicate mapping key"},
		{"invalid-nested-key", "type: atom", "type: atom\n    12: value", "mapping keys"},
		{"missing-verification-evidence", "      evidence_url: https://publisher.example/docs\n", "", "schema violation"},
		{"impossible-verification-date", "2026-01-01", "2026-02-30", "real date"},
		{"unquoted-date", "\"2026-01-01\"", "2026-01-01", "use mappings"},
		{"fast-refresh", "refresh_minutes: 5", "refresh_minutes: 4", "/refresh_minutes"},
		{"string-refresh", "refresh_minutes: 5", "refresh_minutes: \"5\"", "/refresh_minutes"},
		{"missing-refresh", "    refresh_minutes: 5\n", "", "schema violation"},
		{"premature-stale", "refresh_minutes: 5", "refresh_minutes: 61", "at least"},
		{"expires-before-stale", "stale_after_minutes: 60", "stale_after_minutes: 2881", "cover the freshness"},
		{"manual-polling", "type: manual-link", "type: manual-link\n    refresh_minutes: 5", "schema violation"},
		{"bad-category", "category: status", "category: missing", "unknown category"},
		{"unknown-config", "type: atom", "type: atom\n    configuration: [missing]", "unknown configuration"},
		{"unknown-section-ref", "categories: [status]", "categories: [missing]", "unknown category"},
		{"unknown-rule-ref", "sources: [demo-feed]", "sources: [missing]", "unknown source"},
		{"manual-rule-ref", "sources: [demo-feed]", "sources: [demo-link]", "cannot trigger events"},
		{"missing-translation", "{en: Sample pack, nb: Eksempelpakke}", "{en: Sample pack}", "declared languages"},
		{"bad-locale-variant", "localized_urls: {nb:", "localized_urls: {fr:", "undeclared language"},
		{"duplicate-source-id", "id: demo-link", "id: demo-feed", "duplicate source ID"},
		{"duplicate-variant", "https://publisher.example/notice", "https://PUBLISHER.example:443/nb/atom", "duplicate source URL"},
		{"url-userinfo", "https://publisher.example/atom", "https://user:abc@publisher.example/atom", "embedded URL credentials"},
		{"url-key", "https://publisher.example/atom", "https://publisher.example/atom?%61pi_key=abc", "credential-like"},
		{"url-scheme", "https://publisher.example/atom", "javascript:alert(1)", "absolute HTTP"},
		{"yaml-anchor", "type: atom", "type: &feed-type atom", "YAML anchor"},
		{"yaml-tag", "type: atom", "type: !!str atom", "explicit tag"},
		{"yaml-merge", "type: atom", "type: atom\n    <<: {priority: high}", "mapping keys"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := strings.Replace(data, tt.old, tt.replacement, 1)
			if manifest == data {
				t.Fatal("fixture replacement did not apply")
			}
			_, err := Read(strings.NewReader(manifest))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}

	for _, data := range []string{"", data + "\n---\nextra: document\n", strings.Repeat("x", manifest.MaxBytes+1)} {
		if _, err := Read(strings.NewReader(data)); err == nil {
			t.Fatal("accepted empty, multiple, or oversized document")
		}
	}
	unsafe, err := os.ReadFile("testdata/unsafe-url.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(bytes.NewReader(unsafe)); err == nil || !strings.Contains(err.Error(), "publisher.url") {
		t.Fatalf("unsafe fixture: %v", err)
	}
}

func TestURLs(t *testing.T) {
	for _, tc := range []struct{ raw, kind, want string }{
		{"https://PUBLISHER.example:0443/%61?b=2&a=1", "rss", "https://publisher.example/a?a=1&b=2"},
		{"https://publisher.example", "rss", "https://publisher.example/"},
		{"https://publisher.example/a%2fb", "rss", "https://publisher.example/a%2Fb"},
		{"http://rsshub:1200/github/issue", "rsshub", "http://rsshub:1200/github/issue"},
		{"http://rss-bridge:80/?format=Atom&action=display", "rss-bridge", "http://rss-bridge/?action=display&format=Atom"},
		{"http://rsshub:1200/github", "rss", ""},
		{"http://publisher.example/file", "rss", ""},
		{"https://127.0.0.1/file", "rss", ""},
		{"https://internal.local/file", "rss", ""},
		{"https://publisher.example:65536/a", "rss", ""},
		{"https://publisher.example/a#fragment", "rss", ""},
		{"https://publisher.example/a?code=0000", "rss", ""},
		{"https://publisher.example/a?next=https%3A%2F%2Fother.example", "rss", ""},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := normalizedURL(tc.raw, tc.kind)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestCompose(t *testing.T) {
	p := loadPack(t, fixture(t))
	other := Pack{ID: "dependency", Version: "2.0.0"}
	p.Dependencies = []Dependency{{other.ID, other.Version}}
	if err := Compose([]Pack{p, other}); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		set  []Pack
		want string
	}{
		{"missing", []Pack{p}, "requires dependency"},
		{"wrong-version", []Pack{p, {ID: other.ID, Version: "1.0.0"}}, "requires dependency"},
		{"duplicate-pack", []Pack{p, p}, "duplicate pack ID"},
		{"cycle", []Pack{p, {ID: other.ID, Version: other.Version, Dependencies: []Dependency{{p.ID, p.Version}}}}, "dependency cycle"},
		{"duplicate-url", []Pack{p, {ID: other.ID, Version: other.Version, Sources: p.Sources}}, "duplicate source URL"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := Compose(tt.set); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}
}

func TestExports(t *testing.T) {
	p := loadPack(t, fixture(t))
	another := p
	another.ID = "other"
	another.Sources = nil
	var opml, altLocale, first, second bytes.Buffer
	if err := WriteOPML(&opml, []Pack{p, another}, "en"); err != nil {
		t.Fatal(err)
	}
	if err := WriteOPML(&altLocale, []Pack{another, p}, "nb"); err != nil {
		t.Fatal(err)
	}
	var doc opmlDocument
	if err := xml.Unmarshal(opml.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Groups) != 1 || len(doc.Groups[0].Items) != 1 {
		t.Fatalf("OPML must export only the verified direct feed: %s", opml.String())
	}
	item := doc.Groups[0].Items[0]
	if item.Type != "rss" || item.Text != "Release notes & changes" || item.XMLURL != "https://publisher.example/atom" {
		t.Fatalf("invalid OPML item: %+v", item)
	}
	if !strings.Contains(altLocale.String(), "https://publisher.example/nb/atom") {
		t.Fatal("localized URL missing")
	}
	if err := WriteInventory(&first, []Pack{p, another}); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(p.Sources)
	if err := WriteInventory(&second, []Pack{another, p}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) || !json.Valid(first.Bytes()) ||
		!strings.Contains(first.String(), "\"status\": \"unverified\"") ||
		!strings.Contains(first.String(), "\"evidence_url\"") {
		t.Fatalf("unexpected inventory: %s", first.String())
	}
}
