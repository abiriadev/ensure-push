package ensurepush

import (
	"sort"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Inspected state of one repository.
type Status struct {
	Path     string         `json:"path"`
	Remotes  []string       `json:"remotes"`
	Branches []BranchStatus `json:"branches"`
	Dirty    bool           `json:"dirty"`
	Err      error          `json:"-"`
}

// local branch and its position relative to its upstream.
type BranchStatus struct {
	Name     string `json:"name"`
	Upstream string `json:"upstream,omitempty"`
	Ahead    int    `json:"ahead"`
	Behind   int    `json:"behind"`
}

// Control how a repository is inspected.
type InspectOptions struct {
	// Fetch updates remote-tracking refs over the network before computing ahead/behind.
	// When false (default), only local refs are consulted.
	Fetch bool
}

// Inspect opens the repository at path and computes its Status.
// Any error is recorded on Status.Err rather than returned, so a single bad repo never aborts a whole scan.
func Inspect(path string, opts InspectOptions) Status {
	s := Status{Path: path}

	r, err := git.PlainOpen(path)
	if err != nil {
		s.Err = err
		return s
	}

	cfg, err := r.Config()
	if err != nil {
		s.Err = err
		return s
	}

	for name := range cfg.Remotes {
		s.Remotes = append(s.Remotes, name)
	}
	sort.Strings(s.Remotes)

	if opts.Fetch {
		for _, name := range s.Remotes {
			// Best effort: ignore "already up to date" and network errors so a
			// single unreachable remote doesn't fail the whole inspection.
			_ = r.Fetch(&git.FetchOptions{RemoteName: name})
		}
	}

	if branches, err := inspectBranches(r, cfg); err != nil {
		s.Err = err
		return s
	} else {
		s.Branches = branches
	}

	if w, err := r.Worktree(); err == nil {
		if st, err := w.Status(); err == nil {
			s.Dirty = !st.IsClean()
		}
	}

	return s
}

// walks the local branches and computes their tracking state.
func inspectBranches(r *git.Repository, cfg *config.Config) ([]BranchStatus, error) {
	iter, err := r.Branches()
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var branches []BranchStatus
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().Short()
		bs := BranchStatus{Name: name}

		bc := cfg.Branches[name]
		if bc == nil || bc.Remote == "" || bc.Merge == "" {
			// No upstream configured for this branch.
			branches = append(branches, bs)
			return nil
		}

		trackingName := plumbing.NewRemoteReferenceName(bc.Remote, bc.Merge.Short())
		bs.Upstream = trackingName.Short()

		local, err := r.CommitObject(ref.Hash())
		if err != nil {
			// Unborn or unreadable; report as no detail.
			branches = append(branches, bs)
			return nil
		}

		upRef, err := r.Reference(trackingName, true)
		if err != nil {
			// Upstream configured but its remote-tracking ref doesn't exist locally (never fetched/pushed):
			// treat all local commits as unpushed.
			bs.Ahead = commitCount(local, nil)
			branches = append(branches, bs)
			return nil
		}

		up, err := r.CommitObject(upRef.Hash())
		if err != nil {
			branches = append(branches, bs)
			return nil
		}

		bs.Ahead, bs.Behind = aheadBehind(local, up)
		branches = append(branches, bs)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(branches, func(i, j int) bool { return branches[i].Name < branches[j].Name })
	return branches, nil
}

// aheadBehind returns how many commits local is ahead of and behind up, relative to their merge base.
func aheadBehind(local, up *object.Commit) (ahead, behind int) {
	var base *object.Commit
	if bases, err := local.MergeBase(up); err == nil && len(bases) > 0 {
		base = bases[0]
	}
	return commitCount(local, base), commitCount(up, base)
}

// commitCount returns the number of commits reachable from head but not from base (and its ancestors).
// If base is nil, the whole history of head is counted.
func commitCount(head, base *object.Commit) int {
	var ignore []plumbing.Hash
	if base != nil {
		ignore = []plumbing.Hash{base.Hash}
	}
	iter := object.NewCommitPostorderIter(head, ignore)
	defer iter.Close()

	n := 0
	_ = iter.ForEach(func(*object.Commit) error {
		n++
		return nil
	})
	return n
}

// Categories derives the filter categories this repo belongs to.
func (s Status) Categories() []Category {
	var cats []Category
	if len(s.Remotes) == 0 {
		cats = append(cats, CatNoRemote)
	}

	var ahead, behind, noUpstream bool
	for _, b := range s.Branches {
		if len(s.Remotes) > 0 && b.Upstream == "" {
			noUpstream = true
		}
		if b.Ahead > 0 {
			ahead = true
		}
		if b.Behind > 0 {
			behind = true
		}
	}
	if noUpstream {
		cats = append(cats, CatNoUpstream)
	}

	switch {
	case ahead && behind:
		cats = append(cats, CatDiverged)
	case ahead:
		cats = append(cats, CatUnpushed)
	case behind:
		cats = append(cats, CatBehind)
	}

	if s.Dirty {
		cats = append(cats, CatDirty)
	}
	if len(cats) == 0 {
		cats = append(cats, CatClean)
	}
	return cats
}
