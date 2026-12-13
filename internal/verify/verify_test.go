package verify

import (
	"errors"
	"strings"
	"testing"

	"tav/internal/capability"
)

func TestSummarizeVerification(t *testing.T) {
	if err := Check("text.summarize", capability.Input{}, "A plausible summary."); err != nil {
		t.Fatalf("valid summary rejected: %v", err)
	}
	if err := Check("text.summarize", capability.Input{}, "   \n "); err == nil {
		t.Fatal("empty summary must fail")
	}
	if err := Check("text.summarize", capability.Input{}, strings.Repeat("x", maxSummaryBytes+1)); err == nil {
		t.Fatal("oversized summary must fail")
	}
	if err := Check("text.summarize", capability.Input{}, "bad \x00 utf8 \xff"); err == nil {
		// \xff alone is invalid UTF-8
		t.Fatal("invalid UTF-8 must fail")
	}
}

func TestExtractVerification(t *testing.T) {
	fields := []string{"total", "vendor"}
	ok := `{"total":"12.50","vendor":"Northwind"}`
	if err := Check("text.extract", capability.Input{Fields: fields}, ok); err != nil {
		t.Fatalf("valid JSON rejected: %v", err)
	}
	fenced := "```json\n" + ok + "\n```"
	if err := Check("text.extract", capability.Input{Fields: fields}, fenced); err != nil {
		t.Fatalf("fenced JSON rejected: %v", err)
	}
	if err := Check("text.extract", capability.Input{Fields: fields}, `{"total":"12.50"}`); err == nil {
		t.Fatal("missing field must fail")
	}
	if err := Check("text.extract", capability.Input{Fields: fields}, `{"total":"","vendor":"x"}`); err == nil {
		t.Fatal("empty field must fail")
	}
	if err := Check("text.extract", capability.Input{Fields: fields}, "not json at all"); err == nil {
		t.Fatal("non-JSON output must fail")
	}
}

func TestSearchVerification(t *testing.T) {
	if err := Check("files.search", capability.Input{}, ""); err != nil {
		t.Fatalf("zero matches must verify: %v", err)
	}
	if err := Check("files.search", capability.Input{}, "a.txt:1:hello"); err != nil {
		t.Fatalf("valid match rejected: %v", err)
	}
	if err := Check("files.search", capability.Input{}, "/etc/passwd:1:x"); err == nil {
		t.Fatal("absolute path must fail")
	}
	if err := Check("files.search", capability.Input{}, "../escape.txt:1:x"); err == nil {
		t.Fatal("traversal path must fail")
	}
}

// --- V-1 corrective patch: field taxonomy (missing/null/empty/type × required/optional) ---

func fieldErr(t *testing.T, err error) *FieldError {
	t.Helper()
	if err == nil {
		t.Fatal("expected verification error, got nil")
	}
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("expected *FieldError, got %T: %v", err, err)
	}
	return fe
}

func TestV1RequiredNullFails(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"total"}}, `{"total":null}`))
	if fe.Reason != "null" || fe.Optional {
		t.Fatalf("want required/null, got %+v", fe)
	}
}

func TestV1RequiredMissingFails(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"total"}}, `{"other":"x"}`))
	if fe.Reason != "missing" {
		t.Fatalf("want missing, got %+v", fe)
	}
}

func TestV1RequiredEmptyStringFails(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"total"}}, `{"total":"   "}`))
	if fe.Reason != "empty" {
		t.Fatalf("want empty, got %+v", fe)
	}
}

func TestV1RequiredCompositeTypeFails(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"total"}}, `{"total":{"a":1}}`))
	if fe.Reason != "type" {
		t.Fatalf("want type, got %+v", fe)
	}
	fe = fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"items"}}, `{"items":[1,2]}`))
	if fe.Reason != "type" {
		t.Fatalf("want type for array, got %+v", fe)
	}
}

func TestV1NonObjectJSONFails(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"total"}}, `["not","an","object"]`))
	if fe.Reason != "not_object" {
		t.Fatalf("want not_object, got %+v", fe)
	}
}

func TestV1OptionalNullAndAbsentPass(t *testing.T) {
	// nullable optional field: null is permitted by schema
	if err := Check("text.extract",
		capability.Input{Fields: []string{"total", "pricing?"}},
		`{"total":"12.50","pricing":null}`); err != nil {
		t.Fatalf("optional null must pass: %v", err)
	}
	// absent optional key is permitted by schema
	if err := Check("text.extract",
		capability.Input{Fields: []string{"total", "pricing?"}},
		`{"total":"12.50"}`); err != nil {
		t.Fatalf("absent optional key must pass: %v", err)
	}
}

func TestV1OptionalEmptyAndCompositeStillFail(t *testing.T) {
	fe := fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"pricing?"}}, `{"pricing":""}`))
	if fe.Reason != "empty" || !fe.Optional {
		t.Fatalf("want optional/empty, got %+v", fe)
	}
	fe = fieldErr(t, Check("text.extract",
		capability.Input{Fields: []string{"pricing?"}}, `{"pricing":{"tier":"x"}}`))
	if fe.Reason != "type" || !fe.Optional {
		t.Fatalf("want optional/type, got %+v", fe)
	}
}

func TestV1ScalarShapesPass(t *testing.T) {
	if err := Check("text.extract", capability.Input{Fields: []string{"count"}}, `{"count":42}`); err != nil {
		t.Fatalf("number scalar must pass: %v", err)
	}
	if err := Check("text.extract", capability.Input{Fields: []string{"active"}}, `{"active":false}`); err != nil {
		t.Fatalf("bool scalar must pass: %v", err)
	}
	if err := Check("text.extract", capability.Input{Fields: []string{"name"}}, `{"name":"Northwind"}`); err != nil {
		t.Fatalf("string scalar must pass: %v", err)
	}
}

func TestV1FencedOptionalStillParsed(t *testing.T) {
	out := "```json\n{\"total\":\"9.99\",\"pricing\":null}\n```"
	if err := Check("text.extract",
		capability.Input{Fields: []string{"total", "pricing?"}}, out); err != nil {
		t.Fatalf("fenced optional-null must pass: %v", err)
	}
}

func TestStripFences(t *testing.T) {
	cases := map[string]string{
		"```json\n{\"a\":1}\n```": `{"a":1}`,
		"```\n{\"a\":1}\n```":     `{"a":1}`,
		"{\"a\":1}":               `{"a":1}`,
	}
	for in, want := range cases {
		if got := stripFences(in); got != want {
			t.Errorf("stripFences(%q) = %q, want %q", in, got, want)
		}
	}
}
