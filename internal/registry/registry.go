// Package registry discovers and indexes validated local awareness packs.
package registry

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Ploos-AS/Ploos-Awareness/internal/pack"
)

const Version = "0.1"

// Release describes a manifest and the checksum of the exact bytes validated.
type Release struct {
	pack.Pack
	ManifestPath string `json:"manifest_path"`
	SHA256       string `json:"sha256"`
}

type ref struct {
	id, version string
}

func (key ref) String() string { return key.id + "@" + key.version }

// Registry holds every version and is rebuilt on each load.
type Registry struct {
	releases []Release
	byRef    map[ref]Release
	versions map[string][]string
}

// Load recursively scans directories and validates every manifest and dependency.
func Load(dirs []string) (*Registry, error) {
	registry := &Registry{
		releases: make([]Release, 0),
		byRef:    make(map[ref]Release),
		versions: make(map[string][]string),
	}
	var problems []error
	origins := make(map[ref]string)
	for _, dir := range slices.Sorted(slices.Values(dirs)) {
		err := walkRoot(dir, func(root *os.Root, path string) {
			release, err := readRelease(root, path)
			origin := filepath.Join(dir, filepath.FromSlash(path))
			if err != nil {
				problems = append(problems, fmt.Errorf("%q: %w", origin, err))
				return
			}
			key := ref{release.ID, release.Version}
			if previous, exists := origins[key]; exists {
				problems = append(problems, fmt.Errorf("duplicate release %s in %q and %q", key, previous, origin))
				return
			}
			origins[key] = origin
			registry.byRef[key] = release
			registry.releases = append(registry.releases, release)
		})
		if err != nil {
			problems = append(problems, fmt.Errorf("registry directory %q: %w", dir, err))
		}
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	slices.SortFunc(registry.releases, func(a, b Release) int {
		if a.ID != b.ID {
			return cmp.Compare(a.ID, b.ID)
		}
		return compareVersions(b.Version, a.Version)
	})
	for _, release := range registry.releases {
		registry.versions[release.ID] = append(registry.versions[release.ID], release.Version)
	}
	for _, release := range registry.releases {
		if _, err := registry.resolve(ref{release.ID, release.Version}); err != nil {
			return nil, fmt.Errorf("%s@%s: %w", release.ID, release.Version, err)
		}
	}
	return registry, nil
}

func walkRoot(dir string, onManifest func(*os.Root, string)) error {
	if dir == "" || slices.Contains(strings.Split(filepath.ToSlash(dir), "/"), "..") {
		return errors.New("directory must be nonempty and cannot contain '..' components")
	}
	root, err := openDirectory(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	var problems []error
	err = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, fmt.Errorf("%q: %w", path, err))
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			problems = append(problems, fmt.Errorf("symlink %q is forbidden", path))
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".yaml" || ext == ".yml" {
			onManifest(root, path)
		}
		return nil
	})
	return errors.Join(append(problems, err)...)
}

// Start at the volume root and open each directory relative to its parent.
// Comparing the opened handle with Lstat prevents a symlink swap from
// changing which directory becomes the discovery boundary.
func openDirectory(dir string) (*os.Root, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	volume := filepath.VolumeName(abs)
	root, err := os.OpenRoot(volume + string(os.PathSeparator))
	if err != nil {
		return nil, err
	}
	relative := strings.TrimPrefix(abs, volume)
	for part := range strings.SplitSeq(filepath.ToSlash(relative), "/") {
		if part == "" {
			continue
		}
		next, err := openSubdirectory(root, part)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = next
	}
	return root, nil
}

func openSubdirectory(parent *os.Root, name string) (*os.Root, error) {
	before, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if before.Mode()&fs.ModeSymlink != 0 {
		return nil, errors.New("configured directory cannot use symlinks")
	}
	if !before.IsDir() {
		return nil, errors.New("configured path is not a directory")
	}
	directory, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	after, err := directory.Stat(".")
	if err == nil && os.SameFile(before, after) {
		return directory, nil
	}
	directory.Close()
	if err != nil {
		return nil, err
	}
	return nil, errors.New("configured directory changed while opening")
}

func readRelease(root *os.Root, path string) (Release, error) {
	if !fs.ValidPath(path) || !filepath.IsLocal(filepath.FromSlash(path)) {
		return Release{}, errors.New("unsafe manifest path")
	}
	name := filepath.FromSlash(path)
	before, err := root.Lstat(name)
	if err != nil {
		return Release{}, err
	}
	if !before.Mode().IsRegular() {
		return Release{}, errors.New("manifest must be a regular file")
	}
	file, err := root.Open(name)
	if err != nil {
		return Release{}, err
	}
	defer file.Close()
	after, err := file.Stat()
	if err != nil {
		return Release{}, err
	}
	if !after.Mode().IsRegular() || !os.SameFile(before, after) {
		return Release{}, errors.New("manifest changed while opening")
	}
	hash := sha256.New()
	manifest, err := pack.Read(io.TeeReader(file, hash))
	if err != nil {
		return Release{}, err
	}
	if manifest.Status == "" {
		return Release{}, errors.New("registry requires explicit status 'illustrative' or 'usable'")
	}
	return Release{Pack: manifest, ManifestPath: path, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
}

// compareVersions compares numeric components without constraining their size
// beyond the pack schema. The inputs are canonical three-component versions.
func compareVersions(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i, x := range left {
		y := right[i]
		if len(x) != len(y) {
			return cmp.Compare(len(x), len(y))
		}
		if result := cmp.Compare(x, y); result != 0 {
			return result
		}
	}
	return 0
}

// Versions returns the known versions of a pack, newest first.
func (r *Registry) Versions(id string) ([]string, error) {
	versions := r.versions[id]
	if len(versions) == 0 {
		return nil, fmt.Errorf("unknown pack %q", id)
	}
	return slices.Clone(versions), nil
}

// Inspect selects an exact version or the newest release when version is empty.
func (r *Registry) Inspect(id, version string) (Release, error) {
	if version == "" {
		versions, err := r.Versions(id)
		if err != nil {
			return Release{}, err
		}
		version = versions[0]
	}
	release, exists := r.byRef[ref{id, version}]
	if !exists {
		return Release{}, fmt.Errorf("unknown release %q", (ref{id, version}).String())
	}
	return release, nil
}

// Resolve returns dependencies first, with the requested release last.
func (r *Registry) Resolve(id, version string) ([]Release, error) {
	release, err := r.Inspect(id, version)
	if err != nil {
		return nil, err
	}
	return r.resolve(ref{release.ID, release.Version})
}

// ResolveSelection resolves all exact roots in one dependency graph.
func (r *Registry) ResolveSelection(selection []pack.Dependency) ([]Release, error) {
	roots := make([]ref, 0, len(selection))
	for _, root := range selection {
		key := ref{root.ID, root.Version}
		if _, exists := r.byRef[key]; !exists {
			return nil, fmt.Errorf("unknown release %q", key.String())
		}
		roots = append(roots, key)
	}
	slices.SortFunc(roots, func(a, b ref) int {
		if a.id != b.id {
			return cmp.Compare(a.id, b.id)
		}
		return compareVersions(a.version, b.version)
	})
	return r.resolve(roots...)
}

func (r *Registry) resolve(roots ...ref) ([]Release, error) {
	var ordered []Release
	active := make(map[ref]bool)
	seen := make(map[ref]bool)
	selected := make(map[string]string)
	var visit func(ref) error
	visit = func(key ref) error {
		if active[key] {
			return fmt.Errorf("dependency cycle closes at %s", key)
		}
		if seen[key] {
			return nil
		}
		if previous := selected[key.id]; previous != "" && previous != key.version {
			return fmt.Errorf("conflicting exact versions of %s: %s and %s", key.id, previous, key.version)
		}
		release, exists := r.byRef[key]
		if !exists {
			return fmt.Errorf("missing dependency %s", key)
		}
		active[key] = true
		selected[key.id] = key.version
		deps := slices.Clone(release.Dependencies)
		slices.SortFunc(deps, func(a, b pack.Dependency) int { return cmp.Compare(a.ID, b.ID) })
		for _, dep := range deps {
			if err := visit(ref{dep.ID, dep.Version}); err != nil {
				return fmt.Errorf("%s requires %w", key, err)
			}
		}
		delete(active, key)
		seen[key] = true
		ordered = append(ordered, release)
		return nil
	}
	for _, root := range roots {
		if err := visit(root); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}
