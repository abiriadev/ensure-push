package ensurepush

import (
	"fmt"
	"strings"
)

// A derived classification of a repository's state.
// A single repo may belong to several categories at once.
type Category string

const (
	CatNoRemote   Category = "no-remote"   // no remotes configured
	CatNoUpstream Category = "no-upstream" // has a remote, but a branch tracks nothing
	CatUnpushed   Category = "unpushed"    // a branch is ahead of its upstream
	CatBehind     Category = "behind"      // a branch is behind its upstream
	CatDiverged   Category = "diverged"    // a branch is both ahead and behind
	CatDirty      Category = "dirty"       // uncommitted changes / untracked files
	CatClean      Category = "clean"       // has remote, all pushed, working tree clean

	// CatAttention is the default selector: the union of the categories that
	// represent work that still needs an action from the user.
	CatAttention Category = "attention"
	// CatAll selects every repository regardless of state.
	CatAll Category = "all"
)

// the concrete categories that "attention" expands to.
var attentionMembers = []Category{
	CatNoRemote, CatNoUpstream, CatUnpushed, CatDiverged, CatDirty,
}

// the categories a repo can actually be tagged with
// (i.e. excluding the "attention"/"all" meta-selectors).
var concreteCategories = []Category{
	CatNoRemote, CatNoUpstream, CatUnpushed, CatBehind, CatDiverged, CatDirty, CatClean,
}

// converts the user-supplied --filter values into a FilterSet.
// Accepts the meta-selectors "attention" and "all", which expand to members.
func ParseFilter(values []string) (FilterSet, error) {
	set := FilterSet{}
	for _, raw := range values {
		c := Category(strings.TrimSpace(raw))
		switch c {
		case CatAll:
			for _, m := range concreteCategories {
				set[m] = struct{}{}
			}
		case CatAttention:
			for _, m := range attentionMembers {
				set[m] = struct{}{}
			}
		case CatNoRemote, CatNoUpstream, CatUnpushed, CatBehind, CatDiverged, CatDirty, CatClean:
			set[c] = struct{}{}
		default:
			return nil, fmt.Errorf("unknown filter category %q", raw)
		}
	}
	return set, nil
}

// A collection of selected categories.
type FilterSet map[Category]struct{}

// reports whether any of the repo's categories is selected.
func (s FilterSet) Matches(repoCats []Category) bool {
	for _, c := range repoCats {
		if _, ok := s[c]; ok {
			return true
		}
	}
	return false
}
