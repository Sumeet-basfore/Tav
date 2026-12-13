package contextopt

import (
	"regexp"
	"strings"
)

// EssentialKind labels which of the founder-specified essential categories
// (spec §7) a span belongs to.
type EssentialKind string

const (
	EssNumberUnit   EssentialKind = "number_unit"
	EssDate         EssentialKind = "date_time"
	EssIdentifier   EssentialKind = "identifier"
	EssError        EssentialKind = "error_string"
	EssConstraint   EssentialKind = "requirement_constraint"
	EssDecision     EssentialKind = "decision_qualification"
)

// Essential is one must-preserve span.
type Essential struct {
	Kind EssentialKind `json:"kind"`
	Text string         `json:"text"`
}

var (
	reNumberUnit = regexp.MustCompile(`(?i)\b\d+(?:[.,]\d+)?\s?(?:%|ms|s|sec|kg|g|km|m|cm|gb|mb|kb|b|hz|v|a|w|rpm|px|pt|deg|°c|°f|bytes?|tokens?|bits?|req/s|mbps)\b|\$\s?\d+(?:[.,]\d+)?(?:[kmb])?\b`)
	reDate       = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2})?)?\b|\b\d{2}:\d{2}(?::\d{2})?\b|\b\d{1,2}/\d{1,2}/\d{2,4}\b`)
	reIdent      = regexp.MustCompile(`\b(?:[0-9a-f]{8,}\b|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b|v?\d+\.\d+(?:\.\d+)*\b|[\w./-]*[\w./-]+\.(?:go|json|md|txt|py|log|db|yaml|yml|toml|sh)\b|(?:[A-Z]{2,}-\d+)\b|https?://\S+|/\w[\w./-]*)`)
	reError      = regexp.MustCompile(`(?i)\b(?:error|failed|failure|exception|panic|denied|refused|timeout|timed out|unavailable|corrupt)\b[^\n]*`)
	reConstraint = regexp.MustCompile(`(?i)\b(?:must not|must|shall not|shall|required to|required|never|always|unless|except|only if|forbidden|do not)\b[^.?\n]*[.?!]?`)
	reDecision   = regexp.MustCompile(`(?i)\b(?:approved|decided|rejected|deferred|blocked|accepted|signed off|agreed)\b[^.?\n]*[.?!]?`)
)

// ExtractEssential returns de-duplicated essential spans using structural
// proxies for the five categories. Honesty rule (spec §7): these are
// structural checks; they do not by themselves establish semantic
// correctness — semantic claims come only from gold-fact evaluation.
func ExtractEssential(text string) []Essential {
	seen := map[string]bool{}
	var out []Essential
	add := func(kind EssentialKind, spans []string) {
		for _, s := range spans {
			s = strings.TrimSpace(s)
			if s == "" || seen[string(kind)+"|"+s] {
				continue
			}
			seen[string(kind)+"|"+s] = true
			out = append(out, Essential{Kind: kind, Text: s})
		}
	}
	add(EssNumberUnit, reNumberUnit.FindAllString(text, -1))
	add(EssDate, reDate.FindAllString(text, -1))
	add(EssIdentifier, reIdent.FindAllString(text, -1))
	add(EssError, reError.FindAllString(text, -1))
	add(EssConstraint, reConstraint.FindAllString(text, -1))
	add(EssDecision, reDecision.FindAllString(text, -1))
	return out
}

// Retained reports how many essential spans appear verbatim in output
// (exact-match rule; used by verification and by evaluation metric 2).
func Retained(essential []Essential, output string) (kept int, missing []Essential) {
	lower := strings.ToLower(output)
	for _, e := range essential {
		if strings.Contains(lower, strings.ToLower(e.Text)) {
			kept++
		} else {
			missing = append(missing, e)
		}
	}
	return kept, missing
}
