package contextopt

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
)

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:16])
}

func jsonUnmarshalSources(raw string, dst *[]Source) error {
	if raw == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), dst)
}

func distinctSources(chunks []Chunk) []Source {
	seen := map[string]bool{}
	var out []Source
	for _, c := range chunks {
		k := c.Ref + "|" + c.Hash
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, c.Source)
	}
	return out
}

// Introduced returns entities (numbers with units, dates, identifiers)
// present in output but absent from input — the structural
// incorrect-information tripwire (metric 3 / spec §9). Comparison normalizes
// thousands separators; it is a structural check, not a semantic proof.
func Introduced(input, output string) []string {
	in := entitySet(input)
	var out []string
	seen := map[string]bool{}
	for _, e := range entities(output) {
		if !in[e] && !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	sort.Strings(out)
	return out
}

// reBareNumber catches fabricated numbers that carry no unit — required for
// incorrect-information detection even though bare numbers alone are not an
// essential category (spec §7 lists values WITH units; fabrication trips on
// any new figure).
var reBareNumber = regexp.MustCompile(`\b\d+(?:[.,]\d+)?\b`)

func entities(s string) []string {
	var out []string
	out = append(out, reNumberUnit.FindAllString(s, -1)...)
	out = append(out, reBareNumber.FindAllString(s, -1)...)
	out = append(out, reDate.FindAllString(s, -1)...)
	out = append(out, reIdent.FindAllString(s, -1)...)
	return out
}

func entitySet(s string) map[string]bool {
	set := map[string]bool{}
	for _, e := range entities(s) {
		set[strings.ReplaceAll(e, ",", "")] = true
	}
	return set
}
