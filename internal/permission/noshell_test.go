// Package permission's no-shell invariant: production code must never spawn
// external processes (amendment A8: no arbitrary shell execution).
package permission

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// moduleRoot walks up from the test's working directory to the module root.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above test directory")
		}
		dir = parent
	}
}

func TestNoShellExecutionInProductionCode(t *testing.T) {
	root := moduleRoot(t)
	roots := []string{filepath.Join(root, "cmd"), filepath.Join(root, "internal")}
	needle := []string{"exec.Command", "syscall.Exec", "os/exec"}
	hits := []string{}
	for _, root := range roots {
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, n := range needle {
				if strings.Contains(string(raw), n) {
					hits = append(hits, path+" contains "+n)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(hits) > 0 {
		t.Fatalf("shell execution found in production code: %v", hits)
	}
}
