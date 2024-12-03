package ensurepush

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

var testSig = &object.Signature{Name: "t", Email: "t@example.com", When: time.Unix(0, 0)}

// commitFile writes content to f.txt and commits it, returning the commit hash.
func commitFile(t *testing.T, r *git.Repository, dir, content string) plumbing.Hash {
	t.Helper()
	w, err := r.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add("f.txt"); err != nil {
		t.Fatal(err)
	}
	h, err := w.Commit(content, &git.CommitOptions{Author: testSig})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestInspectNoRemoteAndDirty(t *testing.T) {
	dir := t.TempDir()
	r, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	commitFile(t, r, dir, "v1")

	// Clean working tree, no remote.
	s := Inspect(dir, InspectOptions{})
	if s.Err != nil {
		t.Fatalf("Inspect error: %v", s.Err)
	}
	if got := s.Categories(); !slices.Equal(got, []Category{CatNoRemote}) {
		t.Errorf("clean no-remote repo: Categories() = %v, want [no-remote]", got)
	}

	// Introduce an uncommitted change.
	if err := os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s = Inspect(dir, InspectOptions{})
	if got := s.Categories(); !slices.Equal(got, []Category{CatNoRemote, CatDirty}) {
		t.Errorf("dirty no-remote repo: Categories() = %v, want [no-remote dirty]", got)
	}
}

func TestAheadBehind(t *testing.T) {
	dir := t.TempDir()
	r, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	h1 := commitFile(t, r, dir, "1")
	commitFile(t, r, dir, "2")
	h3 := commitFile(t, r, dir, "3")

	c1, err := r.CommitObject(h1)
	if err != nil {
		t.Fatal(err)
	}
	c3, err := r.CommitObject(h3)
	if err != nil {
		t.Fatal(err)
	}

	if ahead, behind := aheadBehind(c3, c1); ahead != 2 || behind != 0 {
		t.Errorf("aheadBehind(c3,c1) = (%d,%d), want (2,0)", ahead, behind)
	}
	if ahead, behind := aheadBehind(c1, c3); ahead != 0 || behind != 2 {
		t.Errorf("aheadBehind(c1,c3) = (%d,%d), want (0,2)", ahead, behind)
	}
	if ahead, behind := aheadBehind(c3, c3); ahead != 0 || behind != 0 {
		t.Errorf("aheadBehind(c3,c3) = (%d,%d), want (0,0)", ahead, behind)
	}
}
