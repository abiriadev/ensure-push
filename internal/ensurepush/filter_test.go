package ensurepush

import (
	"slices"
	"testing"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []Category // categories expected to be present
		wantErr bool
	}{
		{"single", []string{"no-remote"}, []Category{CatNoRemote}, false},
		{"multiple", []string{"no-remote", "dirty"}, []Category{CatNoRemote, CatDirty}, false},
		{"attention expands", []string{"attention"}, attentionMembers, false},
		{"all expands", []string{"all"}, concreteCategories, false},
		{"whitespace trimmed", []string{" dirty "}, []Category{CatDirty}, false},
		{"unknown", []string{"bogus"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, err := ParseFilter(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, c := range tt.want {
				if _, ok := set[c]; !ok {
					t.Errorf("category %q missing from set", c)
				}
			}
		})
	}
}

func TestFilterSetMatches(t *testing.T) {
	set, err := ParseFilter([]string{"no-remote", "unpushed"})
	if err != nil {
		t.Fatal(err)
	}
	if !set.Matches([]Category{CatDirty, CatUnpushed}) {
		t.Error("expected match on unpushed")
	}
	if set.Matches([]Category{CatClean}) {
		t.Error("did not expect match on clean")
	}
}

func TestCategories(t *testing.T) {
	tests := []struct {
		name string
		s    Status
		want []Category
	}{
		{
			name: "no remote",
			s:    Status{Branches: []BranchStatus{{Name: "main"}}},
			want: []Category{CatNoRemote},
		},
		{
			name: "remote but branch untracked",
			s:    Status{Remotes: []string{"origin"}, Branches: []BranchStatus{{Name: "main"}}},
			want: []Category{CatNoUpstream},
		},
		{
			name: "unpushed",
			s:    Status{Remotes: []string{"origin"}, Branches: []BranchStatus{{Name: "main", Upstream: "origin/main", Ahead: 2}}},
			want: []Category{CatUnpushed},
		},
		{
			name: "diverged",
			s:    Status{Remotes: []string{"origin"}, Branches: []BranchStatus{{Name: "main", Upstream: "origin/main", Ahead: 1, Behind: 1}}},
			want: []Category{CatDiverged},
		},
		{
			name: "behind only",
			s:    Status{Remotes: []string{"origin"}, Branches: []BranchStatus{{Name: "main", Upstream: "origin/main", Behind: 3}}},
			want: []Category{CatBehind},
		},
		{
			name: "dirty and unpushed",
			s:    Status{Remotes: []string{"origin"}, Dirty: true, Branches: []BranchStatus{{Name: "main", Upstream: "origin/main", Ahead: 1}}},
			want: []Category{CatUnpushed, CatDirty},
		},
		{
			name: "clean",
			s:    Status{Remotes: []string{"origin"}, Branches: []BranchStatus{{Name: "main", Upstream: "origin/main"}}},
			want: []Category{CatClean},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.s.Categories()
			if !slices.Equal(got, tt.want) {
				t.Errorf("Categories() = %v, want %v", got, tt.want)
			}
		})
	}
}
