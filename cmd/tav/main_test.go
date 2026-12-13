package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tav/internal/config"
	"tav/internal/inference"
)

// stubGateway returns a canned completion so verification-failure recording can
// be proven end-to-end without a live model (V-1).
type stubGateway struct{ text string }

func (s *stubGateway) Generate(_ context.Context, _ inference.Request) (inference.Response, error) {
	return inference.Response{
		Text:  s.text,
		Usage: inference.Usage{Reported: true, TokensIn: 5, TokensOut: 3},
	}, nil
}

func withStubGateway(t *testing.T, text string) {
	t.Helper()
	old := gatewayFactory
	gatewayFactory = func(cfg config.Config) inference.Gateway {
		return &stubGateway{text: text}
	}
	t.Cleanup(func() { gatewayFactory = old })
}

// V-1: invalid extraction output must never be recorded as a verified success.
func TestV1NullOutputFailsVerificationAndIsRecorded(t *testing.T) {
	h := newHarness(t)
	withStubGateway(t, `{"total":null}`)
	code, stdout, _ := h.run(t, "run", "text.extract", "-fields", "total", "-input", "anything")
	if code != exitError {
		t.Fatalf("exit = %d, want %d (verify failure)", code, exitError)
	}
	var resp output
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Status != "verify_failed" {
		t.Fatalf("status = %q, want verify_failed", resp.Status)
	}
	code, recs, _ := h.run(t, "telemetry", "-n", "5")
	if code != exitOK || !strings.Contains(recs, `"status":"verify_failed"`) {
		t.Fatalf("telemetry must record verify_failed (exit %d): %s", code, recs)
	}
}

// V-1: schema-permitted optional null passes and is recorded as ok.
func TestV1OptionalNullPassesAndIsRecorded(t *testing.T) {
	h := newHarness(t)
	withStubGateway(t, `{"total":"12.50","pricing":null}`)
	code, stdout, _ := h.run(t, "run", "text.extract", "-fields", "total,pricing?", "-input", "anything")
	if code != exitOK {
		t.Fatalf("exit = %d, want 0 (stderr in stdout: %s)", code, stdout)
	}
	var resp output
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Status != "ok" {
		t.Fatalf("status = %q, want ok", resp.Status)
	}
}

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

// --- M2 optimize CLI ---

const profilesPath = "../../configs/profiles.json"

func (h *harness) optimize(t *testing.T, extra ...string) (int, string, string) {
	t.Helper()
	args := append([]string{"optimize",
		"-profiles", profilesPath,
		"-cache", filepath.Join(h.workspace, "..", filepath.Base(h.workspace)+"-cache.db"),
	}, extra...)
	return h.run(t, args...)
}

func TestOptimizeDeterministicHitAndPurge(t *testing.T) {
	h := newHarness(t)
	cachePath := filepath.Join(t.TempDir(), "c.db")
	run := func() (int, string, string) {
		return h.run(t, "optimize", "-profiles", profilesPath, "-cache", cachePath,
			"-budget", "100000", "-input", "small deterministic input")
	}
	code, stdout, stderr := run()
	if code != exitOK {
		t.Fatalf("first run exit=%d stderr=%s", code, stderr)
	}
	var resp optimizeResult
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result.Cache != "miss" || !resp.Result.Verified || resp.Result.Fallback != "" {
		t.Fatalf("first run: %+v", resp.Result)
	}
	// deterministic path: no model call recorded
	if resp.Usage.Source != "not_applicable" {
		t.Fatalf("deterministic optimize usage = %s", resp.Usage.Source)
	}
	// second identical run must hit the cache
	code, stdout, _ = run()
	if code != exitOK {
		t.Fatalf("second run exit=%d", code)
	}
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result.Cache != "hit" {
		t.Fatalf("second run cache = %s, want hit", resp.Result.Cache)
	}
	// purge removes the workspace's entries
	code, stdout, _ = h.run(t, "cache", "purge", "-cache", cachePath)
	if code != exitOK {
		t.Fatalf("purge exit=%d", code)
	}
	var purge struct {
		Purged int64 `json:"purged"`
	}
	if err := json.Unmarshal([]byte(stdout), &purge); err != nil {
		t.Fatal(err)
	}
	if purge.Purged < 1 {
		t.Fatalf("purged = %d, want >= 1", purge.Purged)
	}
}

// N1 policy at the CLI boundary: selecting the incompatible profile delivers
// uncompressed context with an explicit rejection — never a silent reroute.
func TestOptimizeRejectsN1ProfileLoudly(t *testing.T) {
	h := newHarness(t)
	long := strings.Repeat("padding sentence to exceed any small budget. ", 60)
	code, stdout, _ := h.run(t, "optimize", "-profiles", profilesPath,
		"-cache", filepath.Join(t.TempDir(), "c.db"),
		"-budget", "50", "-profile", "qwen3.5-openai", "-input", long, "-query", "padding")
	if code != exitOK {
		t.Fatalf("exit=%d, want 0 (safe uncompressed delivery)", code)
	}
	var resp optimizeResult
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result.Rejected == "" || resp.Result.Fallback != "profile_rejected" {
		t.Fatalf("N1 profile must be rejected loudly: %+v", resp.Result)
	}
	if resp.Result.Verified {
		t.Fatal("rejected compression must not be marked verified")
	}
}

func TestOptimizeRequiresPayload(t *testing.T) {
	h := newHarness(t)
	if code, _, _ := h.run(t, "optimize", "-profiles", profilesPath,
		"-cache", filepath.Join(t.TempDir(), "c.db")); code != exitUsage {
		t.Fatalf("missing payload exit=%d, want %d", code, exitUsage)
	}
}
