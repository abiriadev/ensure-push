package ensurepush

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// mkRepo creates a fake repo (a directory containing a .git entry) at
// root/rel.
func mkRepo(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, rel, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// relRepos converts absolute repo paths to root-relative ones for comparison.
func relRepos(t *testing.T, root string, abs []string) []string {
	t.Helper()
	out := make([]string, len(abs))
	for i, p := range abs {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = rel
	}
	slices.Sort(out)
	return out
}

func TestFindRepos(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, root, "a")
	mkRepo(t, root, "a/inner") // inside a repo: must not be descended into
	mkRepo(t, root, "b/c")     // depth 2
	mkRepo(t, root, ".hidden") // hidden
	mkRepo(t, root, "skip")

	tests := []struct {
		name string
		opts ScanOptions
		want []string
	}{
		{
			name: "default skips hidden, does not descend into repos",
			opts: ScanOptions{Roots: []string{root}, MaxDepth: -1},
			want: []string{"a", "b/c", "skip"},
		},
		{
			name: "include hidden",
			opts: ScanOptions{Roots: []string{root}, MaxDepth: -1, IncludeHidden: true},
			want: []string{".hidden", "a", "b/c", "skip"},
		},
		{
			name: "exclude by glob",
			opts: ScanOptions{Roots: []string{root}, MaxDepth: -1, Exclude: []string{"skip"}},
			want: []string{"a", "b/c"},
		},
		{
			name: "max depth 1",
			opts: ScanOptions{Roots: []string{root}, MaxDepth: 1},
			want: []string{"a", "skip"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FindRepos(tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if rel := relRepos(t, root, got); !slices.Equal(rel, tt.want) {
				t.Errorf("FindRepos() = %v, want %v", rel, tt.want)
			}
		})
	}
}
