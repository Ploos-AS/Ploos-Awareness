package pack

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"io"
	"slices"
)

func sortedPacks(packs []Pack) []Pack {
	sorted := slices.Clone(packs)
	slices.SortFunc(sorted, func(a, b Pack) int { return cmp.Compare(a.ID, b.ID) })
	return sorted
}

func sortedSources(sources []Source) []Source {
	sorted := slices.Clone(sources)
	slices.SortFunc(sorted, func(a, b Source) int { return cmp.Compare(a.ID, b.ID) })
	return sorted
}

type inventoryEntry struct {
	PackID        string    `json:"pack_id"`
	PackVersion   string    `json:"pack_version"`
	PackPublisher publisher `json:"pack_publisher"`
	Source        Source    `json:"source"`
}

// WriteInventory writes one record per source from a validated composition.
func WriteInventory(w io.Writer, packs []Pack) error {
	entries := make([]inventoryEntry, 0)
	for _, pack := range sortedPacks(packs) {
		for _, source := range sortedSources(pack.Sources) {
			entries = append(entries, inventoryEntry{pack.ID, pack.Version, pack.Publisher, source})
		}
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(struct {
		SchemaVersion string           `json:"schema_version"`
		Sources       []inventoryEntry `json:"sources"`
	}{SchemaVersion, entries})
}

type opmlDocument struct {
	XMLName xml.Name  `xml:"opml"`
	Version string    `xml:"version,attr"`
	Title   string    `xml:"head>title"`
	Groups  []outline `xml:"body>outline"`
}

type outline struct {
	Text    string    `xml:"text,attr"`
	Type    string    `xml:"type,attr,omitempty"`
	XMLURL  string    `xml:"xmlUrl,attr,omitempty"`
	HTMLURL string    `xml:"htmlUrl,attr,omitempty"`
	Items   []outline `xml:"outline,omitempty"`
}

func label(values localized, locale string) string {
	if text := values[locale]; text != "" {
		return text
	}
	if text := values["en"]; text != "" {
		return text
	}
	return values[orderedKeys(values)[0]]
}

// WriteOPML exports verified direct RSS and Atom sources from a validated set.
// Both formats use the OPML subscription type "rss".
func WriteOPML(w io.Writer, packs []Pack, locale string) error {
	doc := opmlDocument{Version: "2.0", Title: "Ploos Awareness subscriptions"}
	for _, pack := range sortedPacks(packs) {
		group := outline{Text: label(pack.Name, locale)}
		for _, source := range sortedSources(pack.Sources) {
			if source.Verification.Status != "verified" || len(source.Configuration) > 0 ||
				(source.Type != "rss" && source.Type != "atom") {
				continue
			}
			endpoint := source.URL
			if localized := source.LocalizedURLs[locale]; localized != "" {
				endpoint = localized
			}
			group.Items = append(group.Items, outline{
				Text: label(source.Name, locale), Type: "rss",
				XMLURL: endpoint, HTMLURL: source.Attribution.URL,
			})
		}
		if len(group.Items) > 0 {
			doc.Groups = append(doc.Groups, group)
		}
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}
