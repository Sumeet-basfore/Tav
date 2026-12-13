// Package router implements deterministic routing V1 (TAV-08, spec §5).
// It is bounded: a natural-language decision may name exactly one registered
// capability or escalate; it contains no numeric or date patterns and no
// deterministic-execution shortcut (R-REG-02, R-REG-04).
package router

import (
	"fmt"
	"regexp"
	"strings"
)

// Decision is the outcome of routing. Capability is non-empty only when
// Escalated is false.
type Decision struct {
	Capability string `json:"capability,omitempty"`
	Escalated  bool   `json:"escalated"`
	Reason     string `json:"reason,omitempty"`
}

// ErrUnknownCapability marks an explicit invocation of an unregistered name.
type ErrUnknownCapability struct {
	Name       string
	Registered []string
}

func (e *ErrUnknownCapability) Error() string {
	return fmt.Sprintf("unknown capability %q (registered: %s)",
		e.Name, strings.Join(e.Registered, ", "))
}

// RouteExplicit resolves an explicit invocation (amendment A4). Unknown names
// are usage errors, not escalations.
func RouteExplicit(name string, registered []string) (Decision, error) {
	for _, r := range registered {
		if r == name {
			return Decision{Capability: name}, nil
		}
	}
	return Decision{}, &ErrUnknownCapability{Name: name, Registered: registered}
}

// Ordered NL rules: first match whose capability is registered wins.
// Order matters: extract before search ("extract the fields" contains "find"-like
// phrasing), summarize before search.
// Prefix matches use \w* instead of a trailing \b: "summariz\b" cannot match
// "summarize" (the boundary falls inside the word).
var nlRules = []struct {
	re   regexp.Regexp
	cap  string
	desc string
}{
	{*regexp.MustCompile(`\b(extract\w*|parse out|pull out)\b`), "text.extract", "extraction verb"},
	{*regexp.MustCompile(`\b(summariz\w*|summaris\w*|condense\w*|shorten|tl[;:]?\s?dr|give (?:me|us) a summary|abstract(?:ion)?)\b`), "text.summarize", "summarization verb"},
	{*regexp.MustCompile(`\b(search\w*|grep\w*|look for|scan|find in)\b`), "files.search", "file search verb"},
}

// unsupportedVerbs identify task elements no registered capability can perform.
// Combined with a task verb they make the task mixed → escalate (R-REG-02).
var unsupportedVerbs = regexp.MustCompile(
	`\b(compute|calculate|convert|delete|remove files?|send|email|deploy|install|execute|compile|translate)\b`)

// taskVerbs is the union of verbs the three capabilities accept.
var taskVerbs = regexp.MustCompile(
	`\b(extract\w*|parse out|pull out|summariz\w*|summaris\w*|condense\w*|shorten|tl[;:]?\s?dr|search\w*|grep\w*|look for|scan|find in)\b`)

// RouteNL maps a natural-language task to exactly one registered capability or
// an escalation (TAV-10: control returns to the caller).
func RouteNL(input string, registered []string) Decision {
	lower := strings.ToLower(input)
	if strings.TrimSpace(lower) == "" {
		return Decision{Escalated: true, Reason: "empty task"}
	}
	// Mixed tasks with unsupported elements are refused outright (R-REG-02):
	// Tav never silently performs part of a task.
	if unsupportedVerbs.MatchString(lower) && taskVerbs.MatchString(lower) {
		return Decision{Escalated: true,
			Reason: "mixed task: contains elements outside the registered capabilities"}
	}
	registeredSet := map[string]bool{}
	for _, r := range registered {
		registeredSet[r] = true
	}
	for _, rule := range nlRules {
		if rule.re.MatchString(lower) && registeredSet[rule.cap] {
			return Decision{Capability: rule.cap}
		}
	}
	return Decision{Escalated: true,
		Reason: "no registered capability matches this task"}
}
