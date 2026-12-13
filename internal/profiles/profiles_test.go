package profiles

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeSet(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "profiles.json")
	if err := writeFile(p, body); err != nil {
		t.Fatal(err)
	}
	return p
}

const goodProfile = `[
 {"id":"ok","adapter":"ollama","model":"m","think_control":"native",
  "usage_reporting":"full","max_context_tokens":4096,"structured_output":true,
  "compression_allowed":true,"n1_status":"none","verified":true}
]`

func TestLoadAcceptsValidSet(t *testing.T) {
	s, err := Load(writeSet(t, goodProfile))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForCompression("ok"); err != nil {
		t.Fatalf("valid profile rejected: %v", err)
	}
}

// N1 policy: a mitigated profile must never be compression-allowed —
// mitigation is exclusion, not a verified resolution.
func TestLoadRejectsMitigatedCompressionAllowed(t *testing.T) {
	body := `[{"id":"bad","adapter":"openai","model":"qwen3.5:2b",
	 "think_control":"none","usage_reporting":"full","max_context_tokens":4096,
	 "compression_allowed":true,"n1_status":"mitigated","verified":false}]`
	if _, err := Load(writeSet(t, body)); err == nil {
		t.Fatal("mitigated+allowed profile must be rejected at load time")
	}
}

func TestLoadRejectsOpenAINativeThinkClaim(t *testing.T) {
	body := `[{"id":"bad","adapter":"openai","model":"m",
	 "think_control":"native","usage_reporting":"full","max_context_tokens":4096,
	 "compression_allowed":false,"n1_status":"none","verified":false}]`
	if _, err := Load(writeSet(t, body)); err == nil {
		t.Fatal("openai profile claiming native think control must be rejected")
	}
}

func TestLoadRejectsDuplicatesAndEmpty(t *testing.T) {
	dup := `[{"id":"a","adapter":"ollama","model":"m","think_control":"native",
	 "usage_reporting":"full","compression_allowed":true,"n1_status":"none","verified":true},
	 {"id":"a","adapter":"ollama","model":"m","think_control":"native",
	 "usage_reporting":"full","compression_allowed":true,"n1_status":"none","verified":true}]`
	if _, err := Load(writeSet(t, dup)); err == nil {
		t.Fatal("duplicate ids must be rejected")
	}
	if _, err := Load(writeSet(t, `[]`)); err == nil {
		t.Fatal("empty profile set must be rejected")
	}
}

// ForCompression must refuse — never reroute — disallowed or unverified
// profiles, and must name the caller's selection in the error (N1 policy).
func TestForCompressionRefusesWithoutReroute(t *testing.T) {
	body := `[
	 {"id":"allowed","adapter":"ollama","model":"m","think_control":"native",
	  "usage_reporting":"full","compression_allowed":true,"n1_status":"none","verified":true},
	 {"id":"n1","adapter":"openai","model":"qwen3.5:2b","think_control":"none",
	  "usage_reporting":"full","compression_allowed":false,"n1_status":"mitigated","verified":false},
	 {"id":"unverified","adapter":"ollama","model":"m2","think_control":"native",
	  "usage_reporting":"full","compression_allowed":true,"n1_status":"none","verified":false}
	]`
	s, err := Load(writeSet(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForCompression("allowed"); err != nil {
		t.Fatalf("allowed profile refused: %v", err)
	}
	for _, id := range []string{"n1", "unverified", "does-not-exist"} {
		_, err := s.ForCompression(id)
		var rej *ErrRejected
		if !errors.As(err, &rej) {
			t.Fatalf("%s: want ErrRejected, got %v", id, err)
		}
		if rej.ProfileID != id {
			t.Fatalf("error must name the caller's selection, got %+v", rej)
		}
	}
}

// The shipped profile file must satisfy the N1 policy end to end.
func TestShippedProfilesEnforceN1(t *testing.T) {
	s, err := Load(filepath.Join("..", "..", "configs", "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.IDs()) != 3 {
		t.Fatalf("shipped profiles = %v, want 3", s.IDs())
	}
	if _, err := s.ForCompression("qwen3.5-native"); err != nil {
		t.Fatalf("native profile must be usable: %v", err)
	}
	_, err = s.ForCompression("qwen3.5-openai")
	var rej *ErrRejected
	if !errors.As(err, &rej) {
		t.Fatalf("qwen3.5-openai must be rejected under N1, got %v", err)
	}
	if _, err := s.ForCompression("llama3.2-openai"); err != nil {
		t.Fatalf("non-reasoning openai profile must be usable: %v", err)
	}
}

func writeFile(path, body string) error {
	return osWriteFile(path, []byte(body), 0o600)
}

func osWriteFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}
