package engine

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Ploos-AS/Ploos-Awareness/internal/manifest"
	"github.com/Ploos-AS/Ploos-Awareness/internal/profile"
	"github.com/Ploos-AS/Ploos-Awareness/internal/registry"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

//go:embed config.schema.json
var configSchemaJSON []byte

var compileConfigSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	return manifest.Compile("urn:ploos:awareness-engine-config:v0.1", configSchemaJSON)
})

type Config struct {
	SchemaVersion string `json:"schema_version"`
	Instance      struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"instance"`
	Profile struct {
		File      string   `json:"file"`
		Lockfile  string   `json:"lockfile"`
		PackRoots []string `json:"pack_roots"`
	} `json:"profile"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
	Storage  struct {
		Path             string `json:"path"`
		RetentionDays    int    `json:"retention_days"`
		SourceHealthDays int    `json:"source_health_days"`
	} `json:"storage"`
	HTTP struct {
		Listen                   string `json:"listen"`
		ReadHeaderTimeoutSeconds int    `json:"read_header_timeout_seconds"`
		IdleTimeoutSeconds       int    `json:"idle_timeout_seconds"`
		MaxRequestBytes          int64  `json:"max_request_bytes"`
		MaxPageSize              int    `json:"max_page_size"`
	} `json:"http"`
	Sources struct {
		Enabled []string `json:"enabled"`
	} `json:"sources"`
	Network struct {
		Mode         string   `json:"mode"`
		AllowedHosts []string `json:"allowed_hosts"`
	} `json:"network_access"`
}
type RuntimeConfig struct {
	Config   Config
	Resolved profile.Resolved
	Sources  []Source
	Registry SourceRegistry
}

var instanceIDRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}$`)
var hostnameRE = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9.-]*[a-zA-Z0-9])?$`)

func ReadConfig(r io.Reader, base string) (RuntimeConfig, error) {
	var rc RuntimeConfig
	schema, err := compileConfigSchema()
	if err != nil {
		return rc, fmt.Errorf("compile engine configuration schema: %w", err)
	}
	if err := manifest.Decode(r, schema, &rc.Config); err != nil {
		return rc, fmt.Errorf("decode engine config: %w", err)
	}
	c := rc.Config
	if c.SchemaVersion != "0.1" {
		return rc, fmt.Errorf("schema_version must be 0.1")
	}
	if !instanceIDRE.MatchString(c.Instance.ID) || strings.TrimSpace(c.Instance.Name) == "" {
		return rc, fmt.Errorf("instance id and name are required")
	}
	if c.Language != "en" && c.Language != "nb" && c.Language != "nn" {
		return rc, fmt.Errorf("language must be en, nb, or nn")
	}
	if _, err := time.LoadLocation(c.Timezone); err != nil {
		return rc, fmt.Errorf("invalid timezone: %w", err)
	}
	if c.Profile.File == "" || c.Profile.Lockfile == "" || len(c.Profile.PackRoots) == 0 {
		return rc, fmt.Errorf("profile file, lockfile and pack roots are required")
	}
	if c.Storage.Path == "" || !filepath.IsAbs(c.Storage.Path) || filepath.Clean(c.Storage.Path) != c.Storage.Path {
		return rc, fmt.Errorf("storage.path must be an absolute clean path")
	}
	if c.Storage.RetentionDays < 1 || c.Storage.RetentionDays > 3650 || c.Storage.SourceHealthDays < 1 || c.Storage.SourceHealthDays > 3650 {
		return rc, fmt.Errorf("retention settings must be from 1 to 3650 days")
	}
	if c.HTTP.Listen == "" || c.HTTP.ReadHeaderTimeoutSeconds < 1 || c.HTTP.IdleTimeoutSeconds < 1 || c.HTTP.MaxRequestBytes < 1 || c.HTTP.MaxPageSize < 1 || c.HTTP.MaxPageSize > 200 {
		return rc, fmt.Errorf("invalid HTTP listener limits")
	}
	if host, port, err := net.SplitHostPort(c.HTTP.Listen); err != nil || (host == "" && port == "") {
		return rc, fmt.Errorf("http.listen must be host:port")
	} else if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return rc, fmt.Errorf("http.listen port must be from 1 to 65535")
	}
	if c.Network.Mode != "disabled" && c.Network.Mode != "restricted" {
		return rc, fmt.Errorf("network_access.mode must be disabled or restricted")
	}
	if c.Network.Mode == "disabled" && len(c.Network.AllowedHosts) > 0 {
		return rc, fmt.Errorf("allowed_hosts requires restricted network mode")
	}
	if c.Network.Mode == "restricted" && len(c.Network.AllowedHosts) == 0 {
		return rc, fmt.Errorf("restricted network mode requires an explicit host allowlist")
	}
	for _, host := range c.Network.AllowedHosts {
		if strings.TrimSpace(host) != host || host == "" || strings.ContainsAny(host, "/:@?#") || net.ParseIP(host) != nil || !hostnameRE.MatchString(host) || strings.Contains(host, "..") {
			return rc, fmt.Errorf("invalid network allowlist hostname %q", host)
		}
	}
	profilePath, err := safeConfigPath(base, c.Profile.File)
	if err != nil {
		return rc, err
	}
	pfile, err := os.Open(profilePath)
	if err != nil {
		return rc, err
	}
	p, err := profile.Read(pfile)
	closeErr := pfile.Close()
	if err != nil {
		return rc, fmt.Errorf("read profile: %w", err)
	}
	if closeErr != nil {
		return rc, closeErr
	}
	if p.Status != "deployable" {
		return rc, fmt.Errorf("profile %s is not deployable", p.ID)
	}
	roots := make([]string, 0, len(c.Profile.PackRoots))
	for _, root := range c.Profile.PackRoots {
		path, e := safeConfigPath(base, root)
		if e != nil {
			return rc, e
		}
		roots = append(roots, path)
	}
	idx, err := registry.Load(roots)
	if err != nil {
		return rc, fmt.Errorf("load pack registry: %w", err)
	}
	resolved, err := profile.Compose(p, idx)
	if err != nil {
		return rc, err
	}
	lockPath, err := safeConfigPath(base, c.Profile.Lockfile)
	if err != nil {
		return rc, err
	}
	lock, err := os.Open(lockPath)
	if err != nil {
		return rc, err
	}
	err = resolved.ValidateLock(lock)
	_ = lock.Close()
	if err != nil {
		return rc, fmt.Errorf("validate profile lockfile: %w", err)
	}
	enable := map[string]bool{}
	for _, id := range c.Sources.Enabled {
		if enable[id] {
			return rc, fmt.Errorf("duplicate enabled source %q", id)
		}
		enable[id] = true
	}
	known := map[string]bool{}
	for _, s := range resolved.Sources {
		known[s.Ref] = true
	}
	for id := range enable {
		if !known[id] {
			return rc, fmt.Errorf("enabled source %q is absent from profile", id)
		}
	}
	for _, s := range resolved.Sources {
		ps := s.Declared
		source := Source{ID: s.Ref, PackID: s.Pack.ID, PackVersion: s.Pack.Version, Publisher: ps.Attribution.Publisher, Type: ps.Type, URL: s.EffectiveURL, Category: s.Declared.Category, Language: ps.Language, Attribution: Attribution{Publisher: ps.Attribution.Publisher, URL: ps.Attribution.URL}, License: Licensing{Identifier: ps.License.Identifier, TermsURL: ps.License.TermsURL, Notes: ps.License.Notes}, VerificationStatus: ps.Verification.Status, Enabled: enable[s.Ref], State: StateUnknown, RefreshMinutes: s.RefreshMinutes, StaleAfterMinutes: ps.StaleAfterMinutes}
		if !source.Enabled {
			source.State = StateDisabled
		}
		rc.Sources = append(rc.Sources, source)
	}
	registry, err := NewSourceRegistry(rc.Sources)
	if err != nil {
		return rc, err
	}
	rc.Sources = registry.All()
	rc.Registry = registry
	rc.Resolved = resolved
	return rc, nil
}
func safeConfigPath(base, rel string) (string, error) {
	if filepath.IsAbs(rel) || rel == "" || filepath.Clean(rel) != rel || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe config path %q", rel)
	}
	root, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(root, rel)
	resolved, err := filepath.EvalSymlinks(joined)
	if err != nil {
		return "", err
	}
	r, err := filepath.Rel(root, resolved)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("config path escapes base directory")
	}
	return resolved, nil
}
func ValidateConfig(data []byte, base string) error {
	_, err := ReadConfig(bytes.NewReader(data), base)
	return err
}
