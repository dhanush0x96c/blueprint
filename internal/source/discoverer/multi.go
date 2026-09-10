package discoverer

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/source"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// ResultGroup represents discovered template results grouped by source type.
type ResultGroup struct {
	Source  source.Type
	Count   int
	Results []Result
}

// Options contains options for template discovery and filtering.
type Options struct {
	Type         template.Type
	Source       source.Type
	Tags         []string
	IgnoreErrors bool
}

// MultiSourceDiscoverer discovers templates across multiple sources with filtering and sorting.
type MultiSourceDiscoverer struct {
	sources []source.Source
}

// NewMultiSourceDiscoverer creates a new MultiSourceDiscoverer backed by the provided sources.
func NewMultiSourceDiscoverer(sources ...source.Source) *MultiSourceDiscoverer {
	return &MultiSourceDiscoverer{sources: sources}
}

// Discover finds templates across all sources, applies filtering and sorting, and groups results by source type.
func (m *MultiSourceDiscoverer) Discover(opts Options) ([]ResultGroup, error) {
	var (
		groups   []ResultGroup
		groupMap = make(map[source.Type]int)
		allErrs  []error
	)

	for _, src := range m.sources {
		if opts.Source != "" && !strings.EqualFold(string(src.Type), string(opts.Source)) {
			continue
		}

		single := NewDiscoverer(src)
		discovered, err := single.Discover()
		if err != nil {
			if !opts.IgnoreErrors {
				allErrs = append(allErrs, fmt.Errorf("source %s: %w", string(src.Type), err))
			}
		}

		var matched []Result
		for _, res := range discovered {
			if res.Metadata == nil {
				continue
			}

			if opts.Type != "" && res.Metadata.Type != opts.Type {
				continue
			}

			if len(opts.Tags) > 0 && !matchesAnyTag(res.Metadata, opts.Tags) {
				continue
			}

			matched = append(matched, res)
		}

		if len(matched) == 0 {
			continue
		}

		if idx, exists := groupMap[src.Type]; exists {
			groups[idx].Results = append(groups[idx].Results, matched...)
		} else {
			groupMap[src.Type] = len(groups)
			groups = append(groups, ResultGroup{
				Source:  src.Type,
				Results: matched,
			})
		}
	}

	if !opts.IgnoreErrors && len(allErrs) > 0 {
		return nil, errors.Join(allErrs...)
	}

	for i := range groups {
		sortResults(groups[i].Results)
		groups[i].Count = len(groups[i].Results)
	}

	return groups, nil
}

// sortResults sorts template results by type priority (project -> feature -> component) and then alphabetically by name.
func sortResults(results []Result) {
	typePriority := func(t template.Type) int {
		switch t {
		case template.TypeProject:
			return 0
		case template.TypeFeature:
			return 1
		case template.TypeComponent:
			return 2
		default:
			return 3
		}
	}

	sort.Slice(results, func(i, j int) bool {
		pi := typePriority(results[i].Metadata.Type)
		pj := typePriority(results[j].Metadata.Type)
		if pi != pj {
			return pi < pj
		}
		return results[i].Metadata.Name < results[j].Metadata.Name
	})
}

// matchesAnyTag returns true if the template contains at least one of the filter tags (case-insensitive).
func matchesAnyTag(meta *template.Metadata, filterTags []string) bool {
	if meta == nil || len(meta.Tags) == 0 {
		return false
	}

	tagSet := make(map[string]struct{}, len(meta.Tags))
	for _, t := range meta.Tags {
		tagSet[strings.ToLower(t)] = struct{}{}
	}

	for _, ft := range filterTags {
		if _, ok := tagSet[strings.ToLower(ft)]; ok {
			return true
		}
	}

	return false
}
