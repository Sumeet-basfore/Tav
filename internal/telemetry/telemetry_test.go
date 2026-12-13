package telemetry

import (
	"path/filepath"
	"testing"
)

func TestInsertAndReadBackWithNullUsage(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Reported usage.
	in, out := 42, 7
	if err := db.Insert(Record{
		Capability: "text.summarize", Mode: "explicit", Adapter: "ollama",
		Model: "qwen3.5:2b", Status: "ok", UsageSource: "reported",
		TokensIn: &in, TokensOut: &out, LatencyMS: 123,
	}); err != nil {
		t.Fatal(err)
	}
	// Unavailable usage: explicit source, NULL token columns (A7).
	if err := db.Insert(Record{
		Capability: "text.extract", Mode: "nl", Adapter: "openai",
		Model: "qwen3.5:2b", Status: "ok", UsageSource: "unavailable",
		LatencyMS: 55, Error: "",
	}); err != nil {
		t.Fatal(err)
	}
	// Not-applicable (files.search) and escalation.
	if err := db.Insert(Record{
		Capability: "files.search", Mode: "explicit", Adapter: "none",
		Status: "ok", UsageSource: "not_applicable", LatencyMS: 3,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Insert(Record{
		Capability: "none", Mode: "nl", Adapter: "none",
		Status: "escalated", UsageSource: "not_applicable", LatencyMS: 0,
		Error: "no registered capability matches this task",
	}); err != nil {
		t.Fatal(err)
	}

	recs, err := db.Last(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 4 {
		t.Fatalf("got %d records, want 4", len(recs))
	}
	// Newest first.
	if recs[0].Capability != "none" || recs[0].Status != "escalated" {
		t.Fatalf("unexpected newest record: %+v", recs[0])
	}
	// Reported row keeps its counts.
	var reported *Record
	for i := range recs {
		if recs[i].UsageSource == "reported" {
			reported = &recs[i]
		}
	}
	if reported == nil || reported.TokensIn == nil || *reported.TokensIn != 42 ||
		reported.TokensOut == nil || *reported.TokensOut != 7 {
		t.Fatalf("reported usage lost: %+v", reported)
	}
	// Unavailable row has explicit source and NULL tokens (A7).
	for _, r := range recs {
		if r.UsageSource == "unavailable" && (r.TokensIn != nil || r.TokensOut != nil) {
			t.Fatalf("unavailable usage must have NULL tokens: %+v", r)
		}
	}
}

func TestInsertRejectsIncompleteRecord(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Insert(Record{Status: "ok"}); err == nil {
		t.Fatal("record without capability/usage_source must be rejected")
	}
}

func TestOpenCreatesSchemaIdempotently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	for i := range 2 {
		db, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		db.Close()
	}
}
