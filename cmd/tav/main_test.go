package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// harness runs the CLI against a temp workspace and telemetry db.
type harness struct {
	workspace string
	telemetry string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "notes.txt"), []byte(
		"alpha line\nbeta line\ngamma alpha\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return &harness{
		workspace: ws,
		telemetry: filepath.Join(t.TempDir(), "t.db"),
	}
}

func (h *harness) run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	// Common flags trail the positionals: the two-pass parser accepts
	// `tav <sub> <positional> [flags]`.
	full := append([]string{}, args...)
	if len(full) > 0 {
		full = append(full, "-workspace", h.workspace, "-telemetry", h.telemetry)
	}
	code := run(full, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestUnknownCommandAndMissingArgsExitUsage(t *testing.T) {
	h := newHarness(t)
	if code, _, _ := h.run(t, "frobnicate"); code != exitUsage {
		t.Fatalf("unknown command exit = %d, want %d", code, exitUsage)
	}
	if code, _, _ := h.run(t, "run"); code != exitUsage {
		t.Fatalf("run without args exit = %d, want %d", code, exitUsage)
	}
	if code, _, _ := h.run(t); code != exitUsage {
		t.Fatalf("no args exit = %d, want %d", code, exitUsage)
	}
}

func TestUnknownCapabilityExitsUsage(t *testing.T) {
	h := newHarness(t)
	code, _, stderr := h.run(t, "run", "text.classify", "-input", "x")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr, "text.extract") {
		t.Fatalf("stderr should list registered capabilities: %s", stderr)
	}
}

func TestInvalidConfigExitsUsage(t *testing.T) {
	h := newHarness(t)
	code, _, stderr := h.run(t, "run", "text.summarize", "-adapter", "vllm", "-input", "x")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr, "adapter") {
		t.Fatalf("stderr should name the adapter field: %s", stderr)
	}
}

func TestCapabilitiesListsThree(t *testing.T) {
	h := newHarness(t)
	code, stdout, _ := h.run(t, "capabilities")
	if code != exitOK {
		t.Fatalf("exit = %d", code)
	}
	var resp struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Capabilities) != 3 {
		t.Fatalf("capabilities = %v, want 3", resp.Capabilities)
	}
}

// A9-deterministic: files.search runs end-to-end with no model.
func TestRunFilesSearchEndToEnd(t *testing.T) {
	h := newHarness(t)
	code, stdout, stderr := h.run(t, "run", "files.search",
		"-pattern", "alpha", "-path", ".")
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, stderr)
	}
	var resp output
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Status != "ok" || resp.Usage.Source != "not_applicable" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if !strings.Contains(resp.Output, "notes.txt:1:alpha") {
		t.Fatalf("missing match: %q", resp.Output)
	}
	// Telemetry row recorded with not_applicable usage.
	code, stdout, _ = h.run(t, "telemetry", "-n", "5")
	if code != exitOK {
		t.Fatalf("telemetry exit = %d", code)
	}
	if !strings.Contains(stdout, `"usage_source":"not_applicable"`) {
		t.Fatalf("telemetry missing not_applicable row: %s", stdout)
	}
}

// A4/TAV-10: unsupported natural-language task escalates with exit 3 and is
// recorded; nothing executes.
func TestAskEscalatesUnsupportedTask(t *testing.T) {
	h := newHarness(t)
	code, stdout, _ := h.run(t, "ask", "classify this ticket as billing or login")
	if code != exitEscalated {
		t.Fatalf("exit = %d, want %d", code, exitEscalated)
	}
	var resp output
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Escalated || resp.Status != "escalated" || resp.Reason == "" {
		t.Fatalf("unexpected escalation response: %+v", resp)
	}
	code, stdout, _ = h.run(t, "telemetry", "-n", "5")
	if code != exitOK {
		t.Fatalf("telemetry exit = %d", code)
	}
	if !strings.Contains(stdout, `"status":"escalated"`) {
		t.Fatalf("escalation not recorded: %s", stdout)
	}
}

func TestRunPayloadValidation(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{
		{"run", "text.summarize"}, // missing input
		{"run", "text.extract", "-input", "x"},            // missing fields
		{"run", "files.search"},                           // missing pattern
		{"run", "files.search", "-pattern", "([unclosed"}, // bad regex
	} {
		if code, _, _ := h.run(t, args...); code != exitUsage {
			t.Errorf("%v exit = %d, want %d", args, code, exitUsage)
		}
	}
}

func TestRunMissingInputFileExitsError(t *testing.T) {
	h := newHarness(t)
	code, _, stderr := h.run(t, "run", "text.summarize", "-input-file", "no-such-file.txt")
	if code != exitError {
		t.Fatalf("exit = %d, want %d (stderr: %s)", code, exitError, stderr)
	}
}

func TestRunPathTraversalRejected(t *testing.T) {
	h := newHarness(t)
	// A file reference escaping the workspace fails at read time.
	code, _, _ := h.run(t, "run", "text.summarize", "-input-file", "../../etc/hostname")
	if code == exitOK {
		t.Fatal("traversal input-file must not succeed")
	}
}
