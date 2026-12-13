// Package contextopt is Tav's M2 context-optimization pipeline (spec §2–§9):
// deterministic filtering and retrieval first, inference-only compression as
// last resort, fail-closed verification with uncompressed fallback.
package contextopt

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

// Removal records one deterministic edit (audit trail, spec §2).
type Removal struct {
	Rule string `json:"rule"`
	Span string `json:"span"` // description of removed region
}

var (
	blankRun   = regexp.MustCompile(`\n{3,}`)
	multiSpace = regexp.MustCompile(`[ \t]{2,}`)
)

// DropRepeatedLongLines removes repeats of identical long lines (boilerplate),
// keeping the first occurrence. Lines shorter than 40 chars are untouched so
// legitimate short repetitions (headings, list markers) survive.
func DropRepeatedLongLines(text string) (string, []Removal) {
	seen := map[string]int{}
	var out []string
	var removals []Removal
	for _, line := range strings.Split(text, "\n") {
		key := strings.TrimRight(line, " \t")
		if len(key) >= 40 {
			if n := seen[key]; n > 0 {
				removals = append(removals, Removal{
					Rule: "repeated_long_line",
					Span: truncate(key, 60),
				})
				continue
			}
			seen[key] = 1
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n"), removals
}

// DropDuplicateBlocks removes exact duplicate paragraphs (normalized: case,
// whitespace), keeping the first occurrence. Blocks under 100 chars are
// untouched (short repeats are usually meaningful).
func DropDuplicateBlocks(text string) (string, []Removal) {
	blocks := strings.Split(text, "\n\n")
	seen := map[string]bool{}
	var out []string
	var removals []Removal
	for _, b := range blocks {
		norm := strings.ToLower(multiSpace.ReplaceAllString(strings.TrimSpace(b), " "))
		if len(norm) >= 100 && seen[norm] {
			removals = append(removals, Removal{Rule: "duplicate_block",
				Span: truncate(norm, 60)})
			continue
		}
		if len(norm) >= 100 {
			seen[norm] = true
		}
		out = append(out, b)
	}
	return strings.Join(out, "\n\n"), removals
}

// CollapseBlankRuns reduces runs of 3+ blank lines to one.
func CollapseBlankRuns(text string) (string, []Removal) {
	collapsed := blankRun.ReplaceAllString(text, "\n\n")
	if collapsed != text {
		return collapsed, []Removal{{Rule: "blank_run", Span: "collapsed blank lines"}}
	}
	return text, nil
}

// Filter runs the deterministic rule chain in fixed order (reproducible).
func Filter(text string) (string, []Removal) {
	var removals []Removal
	text, r := CollapseBlankRuns(text)
	removals = append(removals, r...)
	text, r = DropDuplicateBlocks(text)
	removals = append(removals, r...)
	text, r = DropRepeatedLongLines(text)
	removals = append(removals, r...)
	return text, removals
}

// FilterHash fingerprints the filter configuration for cache identity (spec §5).
func FilterHash() string {
	h := sha256.Sum256([]byte("m2-filter-v1:blank|dupblock40|repline40"))
	return hex.EncodeToString(h[:8])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
