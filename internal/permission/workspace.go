// Package permission enforces read-only workspace execution and filesystem
// boundaries (spec §3.4, amendment A8). No package in this module executes
// external commands; a source-scanning test pins that invariant.
package permission

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// MaxInputBytes bounds any file read into memory.
const MaxInputBytes = 4 << 20 // 4 MiB

// Workspace is a validated absolute root. All file access flows through it.
type Workspace struct {
	Root string // absolute, cleaned, existing directory
}

// New resolves root to an absolute existing directory.
func New(root string) (Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Workspace{}, fmt.Errorf("workspace: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return Workspace{}, fmt.Errorf("workspace: %w", err)
	}
	if !st.IsDir() {
		return Workspace{}, fmt.Errorf("workspace: %s is not a directory", abs)
	}
	return Workspace{Root: filepath.Clean(abs)}, nil
}

// Resolve maps a workspace-relative path to an absolute path and proves the
// result stays inside the root. Absolute inputs and traversal escapes
// ("../", symlinks pointing out are handled at walk time) are rejected.
func (w Workspace) Resolve(rel string) (string, error) {
	if rel == "" {
		return w.Root, nil
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("workspace: path %q must be relative to the workspace root", rel)
	}
	joined := filepath.Join(w.Root, filepath.Clean(rel))
	// Clean already removed ".." segments; verify containment explicitly.
	relOut, err := filepath.Rel(w.Root, joined)
	if err != nil || relOut == ".." || strings.HasPrefix(relOut, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("workspace: path %q escapes the workspace root", rel)
	}
	return joined, nil
}

// Contained reports whether an absolute path lies inside the root.
func (w Workspace) Contained(abs string) bool {
	rel, err := filepath.Rel(w.Root, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ReadFile reads a workspace-relative file read-only, bounded by MaxInputBytes.
// Symlinks are resolved and re-checked against the root so a link inside the
// workspace cannot read files outside it (amendment A8).
func (w Workspace) ReadFile(rel string) (string, error) {
	p, err := w.Resolve(rel)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", fmt.Errorf("workspace: resolve %s: %w", rel, err)
	}
	if !w.Contained(resolved) {
		return "", fmt.Errorf("workspace: %s resolves outside the workspace root", rel)
	}
	f, err := os.OpenFile(resolved, os.O_RDONLY, 0)
	if err != nil {
		return "", fmt.Errorf("workspace: open %s: %w", rel, err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() > MaxInputBytes {
		return "", fmt.Errorf("workspace: %s exceeds %d byte limit", rel, MaxInputBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxInputBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxInputBytes {
		return "", fmt.Errorf("workspace: %s exceeds %d byte limit", rel, MaxInputBytes)
	}
	return string(data), nil
}

// WalkFiles calls fn for every regular, non-symlink file under relDir
// (workspace-relative). Symlinks are skipped so walks can never leave the
// root through a link.
func (w Workspace) WalkFiles(relDir string, fn func(relPath string, d fs.DirEntry) error) error {
	start, err := w.Resolve(relDir)
	if err != nil {
		return err
	}
	return filepath.WalkDir(start, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Unreadable entries are skipped, not fatal.
			if path == start {
				return err
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(w.Root, path)
		if err != nil {
			return nil
		}
		return fn(filepath.ToSlash(rel), d)
	})
}
