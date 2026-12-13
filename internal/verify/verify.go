// Package verify implements output verification (spec §3.5, amendment A3).
// A failed check is never reported as ok.
package verify

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"tav/internal/capability"
)

const maxSummaryBytes = 16 << 10 // 16 KiB

// Check validates a capability result against its contract.
func Check(name string, in capability.Input, out string) error {
	switch name {
	case "text.summarize":
		return summarize(out)
	case "text.extract":
		return extract(in.Fields, out)
	case "files.search":
		return search(out)
	default:
		return fmt.Errorf("verify: unknown capability %q", name)
	}
}

func summarize(out string) error {
	if strings.TrimSpace(out) == "" {
		return fmt.Errorf("verify: empty summary")
	}
	if !utf8.ValidString(out) {
		return fmt.Errorf("verify: summary is not valid UTF-8")
	}
	if len(out) > maxSummaryBytes {
		return fmt.Errorf("verify: summary exceeds %d bytes", maxSummaryBytes)
	}
	return nil
}

func extract(fields []string, out string) error {
	obj := map[string]any{}
	if err := json.Unmarshal([]byte(stripFences(out)), &obj); err != nil {
		return fmt.Errorf("verify: output is not a JSON object: %w", err)
	}
	for _, f := range fields {
		v, ok := obj[f]
		if !ok {
			return fmt.Errorf("verify: missing field %q", f)
		}
		if strings.TrimSpace(fmt.Sprint(v)) == "" {
			return fmt.Errorf("verify: field %q is empty", f)
		}
	}
	return nil
}

func search(out string) error {
	if strings.TrimSpace(out) == "" {
		return nil // zero matches is a valid, verified result
	}
	lines := strings.Split(out, "\n")
	if len(lines) > capability.MaxSearchMatches {
		return fmt.Errorf("verify: more than %d matches", capability.MaxSearchMatches)
	}
	for _, line := range lines {
		path, _, _ := strings.Cut(line, ":")
		if path == "" {
			return fmt.Errorf("verify: malformed match line")
		}
		if filepath.IsAbs(path) || strings.Contains(path, "..") {
			return fmt.Errorf("verify: path %q outside workspace bounds", path)
		}
	}
	return nil
}

// stripFences removes a surrounding ```json ... ``` (or ``` ... ```) wrapper
// that models sometimes add around structured output.
func stripFences(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") {
		return t
	}
	t = strings.TrimPrefix(t, "```")
	if i := strings.IndexByte(t, '\n'); i >= 0 {
		// drop the language tag line (e.g. "json")
		t = t[i+1:]
	}
	if i := strings.LastIndex(t, "```"); i >= 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}
