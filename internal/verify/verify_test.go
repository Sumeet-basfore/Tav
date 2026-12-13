package verify

import (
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
