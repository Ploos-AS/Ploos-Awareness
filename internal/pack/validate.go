package pack

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func (p Pack) validate() error {
	if p.Status == "usable" && len(p.Sources) == 0 {
		return errors.New("usable pack must declare at least one source")
	}

	checkName := func(field string, names localized) error {
		if len(names) != len(p.Languages) {
			return fmt.Errorf("%s must contain exactly the declared languages", field)
		}
		for _, language := range p.Languages {
			if _, exists := names[language]; !exists {
				return fmt.Errorf("%s is missing translation %s", field, language)
			}
		}
		return nil
	}

	for _, field := range []struct {
		label string
		value localized
	}{
		{"name", p.Name}, {"description", p.Description},
		{"geographic_scope.name", p.GeographicScope.Name},
	} {
		if field.value != nil {
			if err := checkName(field.label, field.value); err != nil {
				return err
			}
		}
	}
	if err := checkURL("publisher.url", p.Publisher.URL, ""); err != nil {
		return err
	}

	categories := make(map[string]bool)
	for _, category := range p.InformationCategories {
		if err := register(categories, "information category", category.ID); err != nil {
			return err
		}
		if err := checkName("category "+category.ID+" name", category.Name); err != nil {
			return err
		}
	}
	requirements := make(map[string]bool)
	for _, requirement := range p.Configuration {
		if err := register(requirements, "configuration requirement", requirement.ID); err != nil {
			return err
		}
		if err := checkName("configuration "+requirement.ID+" name", requirement.Name); err != nil {
			return err
		}
		if err := checkName("configuration "+requirement.ID+" description", requirement.Description); err != nil {
			return err
		}
	}
	sourceIDs := make(map[string]bool)
	sourceTypes := make(map[string]string)
	for _, source := range p.Sources {
		if err := register(sourceIDs, "source", source.ID); err != nil {
			return err
		}
		sourceTypes[source.ID] = source.Type
		if err := checkName("source "+source.ID+" name", source.Name); err != nil {
			return err
		}
		if !categories[source.Category] {
			return fmt.Errorf("source %s: unknown category %s", source.ID, source.Category)
		}
		for _, id := range source.Configuration {
			if !requirements[id] {
				return fmt.Errorf("source %s: unknown configuration requirement %s", source.ID, id)
			}
		}
		if err := source.validate(p.Languages); err != nil {
			return fmt.Errorf("source %s: %w", source.ID, err)
		}
	}

	sections := make(map[string]bool)
	for _, section := range p.DashboardSections {
		if err := register(sections, "dashboard section", section.ID); err != nil {
			return err
		}
		if err := checkName("dashboard section "+section.ID+" name", section.Name); err != nil {
			return err
		}
		for _, id := range section.Categories {
			if !categories[id] {
				return fmt.Errorf("dashboard section %s: unknown category %s", section.ID, id)
			}
		}
	}

	rules := make(map[string]bool)
	for _, rule := range p.NotificationRules {
		if err := register(rules, "notification rule", rule.ID); err != nil {
			return err
		}
		for _, id := range rule.Sources {
			if !sourceIDs[id] {
				return fmt.Errorf("notification rule %s: unknown source %s", rule.ID, id)
			}
			if sourceTypes[id] == "manual-link" {
				return fmt.Errorf("notification rule %s: manual source %s cannot trigger events", rule.ID, id)
			}
		}
	}

	dependencies := make(map[string]bool)
	for _, dependency := range p.Dependencies {
		if err := register(dependencies, "dependency", dependency.ID); err != nil {
			return err
		}
		if dependency.ID == p.ID {
			return errors.New("pack cannot depend on itself")
		}
	}
	return checkSourceDuplicates([]Pack{p})
}

func register(ids map[string]bool, kind, id string) error {
	if ids[id] {
		return fmt.Errorf("duplicate %s ID %s", kind, id)
	}
	ids[id] = true
	return nil
}

func (s Source) validate(languages []string) error {
	urls := []struct {
		field string
		value string
		kind  string
	}{
		{"url", s.URL, s.Type},
		{"attribution.url", s.Attribution.URL, ""},
		{"license.terms_url", s.License.TermsURL, ""},
		{"verification.evidence_url", s.Verification.EvidenceURL, ""},
	}
	for _, candidate := range urls {
		if err := checkURL(candidate.field, candidate.value, candidate.kind); err != nil {
			return err
		}
	}
	for _, language := range orderedKeys(s.LocalizedURLs) {
		if !slices.Contains(languages, language) {
			return fmt.Errorf("localized_urls uses undeclared language %s", language)
		}
		if err := checkURL("localized_urls."+language, s.LocalizedURLs[language], s.Type); err != nil {
			return err
		}
	}
	if date := s.Verification.ReviewedOn; date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return errors.New("verification.reviewed_on must be a real date")
		}
	}
	if s.RefreshMinutes > s.StaleAfterMinutes {
		return errors.New("stale_after_minutes must be at least refresh_minutes")
	}
	if s.RetentionDays*1440 < s.StaleAfterMinutes {
		return errors.New("retention_days must cover the freshness threshold")
	}
	return nil
}

func orderedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

var publicHost = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
var credentialKeyPunctuation = regexp.MustCompile(`[^a-z0-9]`)
var pathEscape = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

func checkURL(field, raw, kind string) error {
	if raw == "" {
		return nil // The schema requires values for mandatory URLs.
	}
	_, err := normalizedURL(raw, kind)
	if err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	return nil
}

// normalizedURL validates URL syntax and returns a comparison key. It never
// resolves DNS, follows redirects, or inspects a publisher response.
func normalizedURL(raw, kind string) (string, error) {
	if strings.ContainsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\\' }) {
		return "", errors.New("URL contains whitespace, a control character, or a backslash")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.Host == "" || strings.HasSuffix(u.Host, ":") {
		return "", errors.New("expected an absolute HTTP(S) URL")
	}
	if u.User != nil {
		return "", errors.New("embedded URL credentials are forbidden")
	}
	if strings.Contains(raw, "#") {
		return "", errors.New("URL fragments are forbidden")
	}
	if strings.ContainsFunc(u.Path, func(r rune) bool { return unicode.IsControl(r) || r == '\\' }) {
		return "", errors.New("URL path contains a control character or a backslash")
	}

	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	port := u.Port()
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", errors.New("invalid URL port")
		}
		port = strconv.Itoa(number)
	}
	localGenerator := kind == "rss-bridge" && host == "rss-bridge" && (port == "" || port == "80") ||
		kind == "rsshub" && host == "rsshub" && port == "1200"
	if !(u.Scheme == "http" && localGenerator) &&
		!(u.Scheme == "https" && len(host) <= 253 && publicHost.MatchString(host) &&
			!strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local") &&
			!strings.HasSuffix(host, ".internal") && !strings.HasSuffix(host, ".home.arpa")) {
		return "", errors.New("expected a public HTTPS hostname or the matching internal generator URL")
	}

	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", errors.New("invalid URL query")
	}
	for name, values := range query {
		key := credentialKeyPunctuation.ReplaceAllString(strings.ToLower(name), "")
		if slices.Contains([]string{"key", "code", "sig", "ticket", "session", "user", "username", "pass", "pwd", "auth", "authorization", "bearer", "sessionid", "accesskeyid"}, key) ||
			strings.Contains(key, "token") || strings.Contains(key, "secret") || strings.Contains(key, "password") ||
			strings.HasSuffix(key, "key") || strings.Contains(key, "credential") || strings.Contains(key, "signature") ||
			strings.HasPrefix(key, "xamz") || strings.HasPrefix(key, "xgoog") {
			return "", errors.New("credential-like URL query parameters are forbidden")
		}
		for _, value := range values {
			if strings.Contains(value, "://") || strings.HasPrefix(value, "//") ||
				strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) }) {
				return "", errors.New("nested URLs and control characters in query values are forbidden")
			}
		}
	}
	if u.Scheme == "https" && port == "443" || u.Scheme == "http" && port == "80" {
		port = ""
	}
	if port != "" {
		host += ":" + port
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	path = pathEscape.ReplaceAllStringFunc(path, func(escape string) string {
		value, _ := strconv.ParseUint(escape[1:], 16, 8)
		char := byte(value)
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' ||
			strings.ContainsRune("-._~", rune(char)) {
			return string(char)
		}
		return strings.ToUpper(escape)
	})
	key := u.Scheme + "://" + host + path
	if len(query) > 0 {
		key += "?" + query.Encode()
	}
	return key, nil
}

func checkSourceDuplicates(packs []Pack) error {
	owners := make(map[string]string)
	for _, pack := range packs {
		for _, source := range pack.Sources {
			id := pack.ID + "/" + source.ID
			endpoints := []string{source.URL}
			for _, language := range orderedKeys(source.LocalizedURLs) {
				endpoints = append(endpoints, source.LocalizedURLs[language])
			}
			for _, endpoint := range endpoints {
				key, err := normalizedURL(endpoint, source.Type)
				if err != nil {
					return fmt.Errorf("source %s: %w", id, err)
				}
				if other := owners[key]; other != "" && other != id {
					return fmt.Errorf("duplicate source URL in %s and %s", other, id)
				}
				owners[key] = id
			}
		}
	}
	return nil
}

// Compose checks the complete provided set without fetching dependencies.
func Compose(packs []Pack) error {
	byID := make(map[string]Pack, len(packs))
	for _, pack := range packs {
		if _, exists := byID[pack.ID]; exists {
			return fmt.Errorf("duplicate pack ID %s", pack.ID)
		}
		byID[pack.ID] = pack
	}
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	var visit func(string) error
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("dependency cycle involving %s", id)
		}
		if visited[id] {
			return nil
		}
		visiting[id] = true
		for _, dep := range byID[id].Dependencies {
			target, exists := byID[dep.ID]
			if !exists || target.Version != dep.Version {
				return fmt.Errorf("pack %s requires %s version %s in the provided set", id, dep.ID, dep.Version)
			}
			if err := visit(dep.ID); err != nil {
				return err
			}
		}
		visiting[id] = false
		visited[id] = true
		return nil
	}
	for _, id := range orderedKeys(byID) {
		if err := visit(id); err != nil {
			return err
		}
	}
	return checkSourceDuplicates(sortedPacks(packs))
}

// ValidatePublicURL applies the credential-free publisher URL policy.
func ValidatePublicURL(value string) error {
	_, err := normalizedURL(value, "")
	return err
}
