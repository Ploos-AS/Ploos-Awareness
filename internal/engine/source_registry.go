package engine

import (
	"fmt"
	"slices"
)

// SourceRegistry is the resolved, immutable-by-convention source catalog for one profile.
type SourceRegistry struct {
	ordered []Source
	byID    map[string]Source
}

func NewSourceRegistry(sources []Source) (SourceRegistry, error) {
	r := SourceRegistry{ordered: append([]Source(nil), sources...), byID: make(map[string]Source, len(sources))}
	for _, source := range sources {
		if source.ID == "" {
			return SourceRegistry{}, fmt.Errorf("source ID is required")
		}
		if _, ok := r.byID[source.ID]; ok {
			return SourceRegistry{}, fmt.Errorf("duplicate source ID %q", source.ID)
		}
		if source.State == StateDisabled && source.Enabled || source.State != StateDisabled && !source.Enabled {
			return SourceRegistry{}, fmt.Errorf("source %q has inconsistent enablement and health state", source.ID)
		}
		r.byID[source.ID] = source
	}
	slices.SortFunc(r.ordered, func(a, b Source) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return r, nil
}
func (r SourceRegistry) All() []Source                { return append([]Source(nil), r.ordered...) }
func (r SourceRegistry) Get(id string) (Source, bool) { source, ok := r.byID[id]; return source, ok }
