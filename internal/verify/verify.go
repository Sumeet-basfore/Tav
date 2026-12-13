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
		return extract(capability.ParseFields(in.Fields), out)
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

// FieldError distinguishes exactly why an extracted field failed validation
// (V-1): missing key, JSON null, empty string, or wrong type — for required
// versus optional (schema-nullable) fields.
type FieldError struct {
	Field    string
	Reason   string // missing | null | empty | type | not_object
	Optional bool
}

func (e *FieldError) Error() string {
	kind := "required"
	if e.Optional {
		kind = "optional"
	}
	if e.Field == "" {
		return fmt.Sprintf("verify: output is not a JSON object (%s)", e.Reason)
	}
	return fmt.Sprintf("verify: field %q (%s): %s", e.Field, kind, e.Reason)
}

// extract validates output against the field schema. Rules (spec 3.5, V-1):
//   - required field: missing key, JSON null, empty string and composite
//     (object/array) values each fail with a distinct reason;
//   - optional field (name suffixed '?'): absent key and JSON null pass;
//     empty strings and composite values still fail;
//   - scalars (string/number/bool) are the only accepted value shapes;
//   - non-object JSON fails outright.
// An error here can never be recorded as a verified success: the caller maps
// it to status verify_failed.
func extract(specs []capability.FieldSpec, out string) error {
	stripped := stripFences(out)
	var obj map[string]any
	if err := json.Unmarshal([]byte(stripped), &obj); err != nil {
		var probe any
		if json.Unmarshal([]byte(stripped), &probe) == nil {
			return &FieldError{Reason: "not_object"}
		}
		return fmt.Errorf("verify: output is not valid JSON: %w", err)
	}
	for _, spec := range specs {
		v, present := obj[spec.Name]
		if !present {
			if spec.Optional {
				continue // absent optional key is permitted by schema
			}
			return &FieldError{Field: spec.Name, Reason: "missing"}
		}
		if v == nil {
			if spec.Optional {
				continue // nullable optional field is permitted by schema
			}
			return &FieldError{Field: spec.Name, Reason: "null", Optional: spec.Optional}
		}
		switch v.(type) {
		case string:
			if strings.TrimSpace(v.(string)) == "" {
				return &FieldError{Field: spec.Name, Reason: "empty", Optional: spec.Optional}
			}
		case float64, bool:
			// scalar values are valid extracted content
		default:
			return &FieldError{Field: spec.Name, Reason: "type", Optional: spec.Optional}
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
