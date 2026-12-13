package permission

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newWS(t *testing.T) Workspace {
	t.Helper()
	ws, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func TestResolveRejectsTraversalAndAbsolute(t *testing.T) {
	ws := newWS(t)
	for _, bad := range []string{
		"../etc/passwd",
		"../../etc/passwd",
		"foo/../../etc/passwd",
		"/etc/passwd",
	} {
		if p, err := ws.Resolve(bad); err == nil {
			t.Errorf("Resolve(%q) = %q, want error", bad, p)
		}
	}
}

func TestResolveAcceptsNestedRelative(t *testing.T) {
	ws := newWS(t)
	p, err := ws.Resolve("a/b.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p, ws.Root) {
		t.Fatalf("resolved %q outside root %q", p, ws.Root)
	}
}

func TestReadFileRejectsSymlinkEscape(t *testing.T) {
	ws := newWS(t)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(ws.Root, "link.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.ReadFile("link.txt"); err == nil {
		t.Fatal("symlink pointing outside the workspace must be refused")
	}
}

func TestReadFileRejectsSymlinkedDirEscape(t *testing.T) {
	ws := newWS(t)
	outsideDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outsideDir, "x.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(ws.Root, "dirlink")); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.ReadFile("dirlink/x.txt"); err == nil {
		t.Fatal("path through a symlinked directory must be refused")
	}
}

func TestReadFileIsBounded(t *testing.T) {
	ws := newWS(t)
	big := strings.Repeat("a", MaxInputBytes+1)
	if err := os.WriteFile(filepath.Join(ws.Root, "big.txt"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.ReadFile("big.txt"); err == nil {
		t.Fatal("oversized file must be refused")
	}
}

func TestWalkSkipsSymlinksAndGit(t *testing.T) {
	ws := newWS(t)
	if err := os.WriteFile(filepath.Join(ws.Root, "real.txt"), []byte("real"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "out.txt")
	if err := os.WriteFile(outside, []byte("out"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(ws.Root, "slink.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ws.Root, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws.Root, ".git", "cfg"), []byte("git"), 0o600); err != nil {
		t.Fatal(err)
	}
	var seen []string
	if err := ws.WalkFiles(".", func(rel string, d fs.DirEntry) error {
		seen = append(seen, rel)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"real.txt": true}
	if len(seen) != 1 || !want[seen[0]] {
		t.Fatalf("walk saw %v, want only [real.txt] (symlinks and .git skipped)", seen)
	}
}
