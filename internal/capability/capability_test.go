package capability

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tav/internal/inference"
	"tav/internal/permission"
)

// mockGateway returns a canned response or error (amendment A9: mock-backed
// tests alongside real execution).
type mockGateway struct {
	resp    inference.Response
	err     error
	calls   int
	lastReq inference.Request
}

func (m *mockGateway) Generate(ctx context.Context, req inference.Request) (inference.Response, error) {
	m.calls++
	m.lastReq = req
	if m.err != nil {
		return inference.Response{}, m.err
	}
	return m.resp, nil
}

// V-1: the optional marker never reaches the model as part of a key name.
func TestExtractPromptSeparatesOptionalFields(t *testing.T) {
	reg, _ := testRegistry(t)
	gw := &mockGateway{resp: inference.Response{Text: `{"total":"1","pricing":null}`}}
	h, _ := reg.Get("text.extract")
	if _, err := h(context.Background(), gw, Input{
		Text: "anything", Fields: []string{"total", "pricing?"},
	}); err != nil {
		t.Fatal(err)
	}
	p := gw.lastReq.Prompt
	if !strings.Contains(p, "required keys: total") {
		t.Fatalf("prompt must list required keys, got:\n%s", p)
	}
	if !strings.Contains(p, "Optional keys (use null when unknown): pricing") {
		t.Fatalf("prompt must declare optional keys without '?', got:\n%s", p)
	}
	if strings.Contains(p, "pricing?") {
		t.Fatalf("optional marker leaked into prompt:\n%s", p)
	}
}

func testRegistry(t *testing.T) (*Registry, permission.Workspace) {
	t.Helper()
	ws, err := permission.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewRegistry(ws), ws
}

func TestRegistryNamesAreTheThreeCapabilities(t *testing.T) {
	reg, _ := testRegistry(t)
	want := map[string]bool{"files.search": true, "text.extract": true, "text.summarize": true}
	names := reg.Names()
	if len(names) != 3 {
		t.Fatalf("registered %v, want exactly 3 capabilities", names)
	}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected capability %q", n)
		}
	}
}

func TestSummarizeUsesGateway(t *testing.T) {
	reg, _ := testRegistry(t)
	gw := &mockGateway{resp: inference.Response{
		Text:  "A short summary.",
		Usage: inference.Usage{Reported: true, TokensIn: 20, TokensOut: 8},
	}}
	h, _ := reg.Get("text.summarize")
	res, err := h(context.Background(), gw, Input{Text: "long text"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.UsedGateway || res.Output != "A short summary." || !res.Usage.Reported {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gw.calls != 1 {
		t.Fatalf("gateway calls = %d, want 1", gw.calls)
	}
}

func TestSummarizeRejectsEmptyInput(t *testing.T) {
	reg, _ := testRegistry(t)
	h, _ := reg.Get("text.summarize")
	if _, err := h(context.Background(), &mockGateway{}, Input{Text: "  "}); err == nil {
		t.Fatal("empty input must fail before any gateway call")
	}
}

func TestExtractRequestsJSONWithFields(t *testing.T) {
	reg, _ := testRegistry(t)
	gw := &mockGateway{resp: inference.Response{
		Text:  `{"total":"12.50","vendor":"Northwind"}`,
		Usage: inference.Usage{Reported: false},
	}}
	h, _ := reg.Get("text.extract")
	res, err := h(context.Background(), gw, Input{
		Text: "Invoice total: 12.50 vendor Northwind",
		Fields: []string{"total", "vendor"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.UsedGateway && res.Usage.Reported {
		t.Fatal("mock returned unreported usage; result must reflect that")
	}
	if gw.calls != 1 {
		t.Fatalf("gateway calls = %d, want 1", gw.calls)
	}
}

func TestSearchIsDeterministicAndBounded(t *testing.T) {
	reg, ws := testRegistry(t)
	if err := os.WriteFile(filepath.Join(ws.Root, "a.txt"), []byte("alpha\nbeta\ngamma alpha\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ws.Root, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws.Root, "sub", "b.txt"), []byte("alpha again\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gw := &mockGateway{}
	h, _ := reg.Get("files.search")
	res, err := h(context.Background(), gw, Input{Pattern: "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if res.UsedGateway {
		t.Fatal("files.search must not call the gateway")
	}
	if gw.calls != 0 {
		t.Fatalf("gateway calls = %d, want 0", gw.calls)
	}
	lines := strings.Split(res.Output, "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d matches, want 3:\n%s", len(lines), res.Output)
	}
	if !strings.Contains(res.Output, "a.txt:1:") || !strings.Contains(res.Output, "sub/b.txt:1:") {
		t.Fatalf("missing path:line refs:\n%s", res.Output)
	}
}

func TestSearchRejectsBadPattern(t *testing.T) {
	reg, _ := testRegistry(t)
	h, _ := reg.Get("files.search")
	if _, err := h(context.Background(), &mockGateway{}, Input{Pattern: "([unclosed"}); err == nil {
		t.Fatal("invalid regex must fail")
	}
}

func TestSearchRespectsCancellation(t *testing.T) {
	reg, _ := testRegistry(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h, _ := reg.Get("files.search")
	if _, err := h(ctx, &mockGateway{}, Input{Pattern: "x"}); err == nil {
		t.Fatal("canceled context must abort the search")
	}
}
