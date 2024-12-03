package ensurepush

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// ScanOptions control repository discovery and inspection.
type ScanOptions struct {
	Roots         []string
	MaxDepth      int      // -1 = unlimited
	Jobs          int      // worker count; <=0 means runtime.NumCPU()
	Exclude       []string // glob patterns of paths to skip
	IncludeHidden bool     // descend into hidden directories
	Fetch         bool     // passed through to Inspect
}

// walks the roots and returns the absolute paths of every git repository found, without descending into a repo's working tree.
// The result is sorted and de-duplicated.
func FindRepos(opts ScanOptions) ([]string, error) {
	seen := map[string]bool{}
	var repos []string

	for _, root := range opts.Roots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}

		walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				// skip unreadable entries
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				return nil
			}

			isRoot := path == absRoot
			base := d.Name()

			if !isRoot && !opts.IncludeHidden && strings.HasPrefix(base, ".") {
				return filepath.SkipDir
			}
			for _, pat := range opts.Exclude {
				if matchGlob(pat, base) || matchGlob(pat, path) {
					return filepath.SkipDir
				}
			}

			if isGitRepo(path) {
				if !seen[path] {
					seen[path] = true
					repos = append(repos, path)
				}
				return filepath.SkipDir // never descend into a repository
			}

			if opts.MaxDepth >= 0 && depthFrom(absRoot, path) >= opts.MaxDepth {
				return filepath.SkipDir
			}
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}

	sort.Strings(repos)
	return repos, nil
}

// The main scanner.
// discovers repositories under opts.Roots and inspects each one, fanning the work across opts.Jobs workers.
// results are returned sorted by path.
func Scan(opts ScanOptions) ([]Status, error) {
	repos, err := FindRepos(opts)
	if err != nil {
		return nil, err
	}
	if len(repos) == 0 {
		return nil, nil
	}

	jobs := opts.Jobs
	if jobs <= 0 {
		jobs = runtime.NumCPU()
	}
	if jobs > len(repos) {
		jobs = len(repos)
	}

	results := make([]Status, len(repos))
	inspectOpts := InspectOptions{Fetch: opts.Fetch}

	indices := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				results[i] = Inspect(repos[i], inspectOpts)
			}
		}()
	}
	for i := range repos {
		indices <- i
	}
	close(indices)
	wg.Wait()

	return results, nil
}

// reports whether path is the root of a git repository
// it contains either a ".git" directory or file (worktree/submodule).
func isGitRepo(path string) bool {
	_, err := os.Lstat(filepath.Join(path, ".git"))
	return err == nil
}

// root : 0
func depthFrom(root, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return 0
	}
	return strings.Count(rel, string(filepath.Separator)) + 1
}

func matchGlob(pattern, s string) bool {
	ok, err := filepath.Match(pattern, s)
	return err == nil && ok
}
