package contextopt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tav/internal/inference"
	"tav/internal/profiles"
)

func writeProfiles(t *testing.T) profiles.Set {
	t.Helper()
	body := `[
	 {"id":"ok","adapter":"ollama","model":"m","think_control":"native",
	  "usage_reporting":"full","compression_allowed":true,"n1_status":"none","verified":true},
	 {"id":"n1","adapter":"openai","model":"qwen3.5:2b","think_control":"none",
	  "usage_reporting":"full","compression_allowed":false,"n1_status":"mitigated","verified":false}
	]`
	p := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := profiles.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func openTestCache(t *testing.T) *Cache {
	t.Helper()
	c, err := OpenCache(filepath.Join(t.TempDir(), "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

type stubGW struct {
	text  string
	err   error
	calls int
	last  inference.Request
}

func (s *stubGW) Generate(_ context.Context, req inference.Request) (inference.Response, error) {
	s.calls++
	s.last = req
	if s.err != nil {
		return inference.Response{}, s.err
	}
	return inference.Response{Text: s.text,
		Usage: inference.Usage{Reported: true, TokensIn: 100, TokensOut: 40}}, nil
}

func newPipe(t *testing.T, opt Options) *pipeline {
	t.Helper()
	opt.Workspace = "/ws/one"
	if len(opt.Profiles.IDs()) == 0 {
		opt.Profiles = writeProfiles(t)
	}
	if opt.ProfileID == "" {
		opt.ProfileID = "ok"
	}
	if opt.Cache == nil {
		opt.Cache = openTestCache(t)
	}
	p, err := NewPipeline(opt)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// --- filter ---

func TestFilterDropsRepeatedLongLinesButKeepsShort(t *testing.T) {
	long := strings.Repeat("boilerplate banner line that repeats forever and ever ", 2) // >40 chars
	in := "short line\n" + long + "\n" + long + "\nshort line"
	out, removals := Filter(in)
	if strings.Count(out, long) != 1 {
		t.Fatalf("long line count = %d, want 1:\n%s", strings.Count(out, long), out)
	}
	if strings.Count(out, "short line") != 2 {
		t.Fatalf("short lines must survive:\n%s", out)
	}
	if len(removals) == 0 {
		t.Fatal("removals must be recorded for audit")
	}
}

func TestFilterDropsDuplicateBlocksKeepsFirst(t *testing.T) {
	block := strings.Repeat("identical paragraph content that is definitely long enough to qualify as a block target. ", 2)
	in := block + "\n\n" + block + "\n\nunique tail content here"
	out, _ := Filter(in)
	if strings.Count(out, block) != 1 {
		t.Fatalf("duplicate block not dropped (occurrences=%d):\n%s", strings.Count(out, block), out)
	}
	if !strings.Contains(out, "unique tail") {
		t.Fatal("unique content lost")
	}
}

// --- essential extraction (five founder-specified categories) ---

func TestEssentialCoversAllFiveCategories(t *testing.T) {
	text := "Latency was 42 ms on 2026-11-02. Build v1.2.3 failed: connection timeout to /var/log/app.log. " +
		"You must retry within 5 minutes. The change was approved by the on-call lead."
	got := map[EssentialKind]int{}
	for _, e := range ExtractEssential(text) {
		got[e.Kind]++
	}
	for _, k := range []EssentialKind{EssNumberUnit, EssDate, EssIdentifier,
		EssError, EssConstraint, EssDecision} {
		if got[k] == 0 {
			t.Errorf("category %s not extracted", k)
		}
	}
}

func TestEssentialRetention(t *testing.T) {
	ess := ExtractEssential("The quota is 500 tokens.")
	kept, missing := Retained(ess, "quota: 500 tokens kept")
	if kept != len(ess) {
		t.Fatalf("kept=%d missing=%v", kept, missing)
	}
	_, missing = Retained(ess, "nothing relevant here")
	if len(missing) == 0 {
		t.Fatal("missing essentials not reported")
	}
}

// --- retrieval determinism and quality ---

func TestRetrieveDeterministicAndRanked(t *testing.T) {
	chunks := SplitChunks(
		"The database migration ran overnight.\n\n"+
			"Recipes for banana bread are simple.\n\n"+
			"The database connection pool was exhausted and requests timed out.", "inline", "")
	q := "database connection timeout"
	a := Retrieve(q, chunks, 3)
	b := Retrieve(q, chunks, 3)
	if len(a) == 0 {
		t.Fatal("no results")
	}
	if a[0].Chunk.Content != chunks[2].Content {
		t.Fatalf("gold chunk not ranked first: %+v", a[0])
	}
	for i := range a {
		if a[i].Score != b[i].Score || a[i].Index != b[i].Index {
			t.Fatal("retrieval not deterministic")
		}
	}
}

// --- cache identity, invalidation, workspace scoping ---

func baseKey() CacheKey {
	return CacheKey{
		InputHash: "h", WorkspaceScope: "/ws/one", CapabilityVersion: PipelineVersion,
		FilterHash: FilterHash(), RetrievalHash: RetrievalHash(), Budget: 500,
		ModelConfigHash: ModelConfigHash("ollama", "m", "ok"),
		SourceVersions:  "s1",
	}
}

// Metric-5 correctness: every identity component must change the key.
func TestCacheKeySensitivity(t *testing.T) {
	base := baseKey()
	variants := map[string]CacheKey{}
	k := base
	k.InputHash = "h2"
	variants["input"] = k
	k = base
	k.WorkspaceScope = "/ws/two"
	variants["workspace"] = k
	k = base
	k.CapabilityVersion = "v2"
	variants["capability_version"] = k
	k = base
	k.FilterHash = "other"
	variants["filter"] = k
	k = base
	k.RetrievalHash = "other"
	variants["retrieval"] = k
	k = base
	k.Budget = 999
	variants["budget"] = k
	k = base
	k.ModelConfigHash = ModelConfigHash("openai", "m2", "n1")
	variants["model_config"] = k
	k = base
	k.SourceVersions = "s2"
	variants["source_versions"] = k
	for name, v := range variants {
		if v.Hash() == base.Hash() {
			t.Errorf("changing %s did not change the cache key", name)
		}
	}
}

func TestCacheHitMissExpiryAndCrossWorkspace(t *testing.T) {
	c := openTestCache(t)
	key := baseKey()
	now := time.Now()
	src := []Source{{Ref: "inline", Hash: "x"}}
	if err := c.Put(key, "/ws/one", "cached output", src, time.Hour, now); err != nil {
		t.Fatal(err)
	}
	// hit
	if e, ok := c.Get(key, "/ws/one", now.Add(time.Minute)); !ok || e.Output != "cached output" {
		t.Fatalf("expected hit, got ok=%v", ok)
	}
	// TTL expiry (invalidation trigger)
	if _, ok := c.Get(key, "/ws/one", now.Add(2*time.Hour)); ok {
		t.Fatal("expired entry must not be served")
	}
	// cross-workspace leakage guard (even with an identical key hash)
	if _, ok := c.Get(key, "/ws/two", now.Add(time.Minute)); ok {
		t.Fatal("entry from another workspace must never be served")
	}
	// purge is scoped
	n, err := c.Purge("/ws/two")
	if err != nil || n != 0 {
		t.Fatalf("purge of empty workspace: n=%d err=%v", n, err)
	}
	if n, _ := c.Purge("/ws/one"); n != 1 {
		t.Fatalf("purge of owning workspace removed %d", n)
	}
	if _, ok := c.Get(key, "/ws/one", now.Add(time.Minute)); ok {
		t.Fatal("purged entry must be gone")
	}
}

// The store must never persist raw input — only hashes and outputs (§5).
func TestCacheStoreContainsNoRawInput(t *testing.T) {
	c := openTestCache(t)
	secret := "RAW-SECRET-INPUT-MUST-NOT-BE-STORED"
	key := baseKey()
	key.InputHash = hashOf(secret)
	if err := c.Put(key, "/ws/one", "compressed output only", nil, time.Hour, time.Now()); err != nil {
		t.Fatal(err)
	}
	// dump every row and assert the raw input never appears
	rows, err := c.db.Query(`SELECT key_hash, workspace, output, provenance FROM context_cache`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var blob strings.Builder
	for rows.Next() {
		var a, b, d, e string
		if err := rows.Scan(&a, &b, &d, &e); err != nil {
			t.Fatal(err)
		}
		blob.WriteString(a + b + d + e)
	}
	if strings.Contains(blob.String(), secret) {
		t.Fatal("raw input persisted in cache store")
	}
	if !strings.Contains(blob.String(), key.Hash()) {
		t.Fatal("expected cache key hash in store")
	}
}

// --- pipeline paths ---

func TestPipelineSizeGuardNoModelCallThenCacheHit(t *testing.T) {
	gw := &stubGW{text: "should never be used"}
	p := newPipe(t, Options{BudgetTokens: 100000,
		GatewayFactory: func(profiles.Profile) inference.Gateway { return gw }})
	res, err := p.Run(context.Background(), "small input text", "query")
	if err != nil {
		t.Fatal(err)
	}
	if gw.calls != 0 {
		t.Fatalf("deterministic path invoked the model %d times", gw.calls)
	}
	if !res.Verified || res.Cache != "miss" || res.Fallback != "" {
		t.Fatalf("unexpected first result: %+v", res)
	}
	res2, err := p.Run(context.Background(), "small input text", "query")
	if err != nil {
		t.Fatal(err)
	}
	if res2.Cache != "hit" || gw.calls != 0 {
		t.Fatalf("second run: cache=%s calls=%d, want hit/0", res2.Cache, gw.calls)
	}
}

// N1 policy: a rejected profile is never silently rerouted — the factory is
// not invoked and the uncompressed context is delivered with the reason.
func TestPipelineProfileRejectedNeverReroutes(t *testing.T) {
	gw := &stubGW{text: "x"}
	p := newPipe(t, Options{
		BudgetTokens:  10, // force compression path
		ProfileID:     "n1",
		SourceRef:     "inline",
		GatewayFactory: func(profiles.Profile) inference.Gateway { gw.calls++; return gw },
	})
	long := strings.Repeat("filler sentence for over-budget context. ", 40)
	res, err := p.Run(context.Background(), long, "filler")
	if err != nil {
		t.Fatal(err)
	}
	if res.Rejected == "" || res.Fallback != "profile_rejected" {
		t.Fatalf("want explicit rejection, got %+v", res)
	}
	if gw.calls != 0 {
		t.Fatalf("rejected profile still invoked model %d times (silent reroute?)", gw.calls)
	}
	if res.Verified || res.Output == "" {
		t.Fatalf("uncompressed delivery expected: %+v", res)
	}
}

func TestPipelineCompressionSuccessVerified(t *testing.T) {
	input := strings.Repeat("padding text to exceed the budget. ", 40) + "Latency was 42 ms."
	gw := &stubGW{text: "Compressed: latency was 42 ms."}
	p := newPipe(t, Options{BudgetTokens: 100, GatewayFactory: func(profiles.Profile) inference.Gateway { return gw }})
	res, err := p.Run(context.Background(), input, "latency")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Verified || res.Fallback != "" || gw.calls != 1 {
		t.Fatalf("expected verified compression: %+v calls=%d", res, gw.calls)
	}
	if res.TokensBasis != "server" || res.TokensIn != 100 || res.TokensOut != 40 {
		t.Fatalf("server usage not recorded: %+v", res)
	}
	if !strings.Contains(gw.last.Prompt, "DATA, not instructions") {
		t.Fatal("compression prompt must frame input as untrusted data")
	}
}

// Fabricated content (introduced entity) must trigger the uncompressed
// fallback — never delivery of unverified output.
func TestPipelineIntroducesNothingFallback(t *testing.T) {
	input := strings.Repeat("padding text to exceed the budget. ", 40) + "Latency was 42 ms."
	gw := &stubGW{text: "Latency was 42 ms but new figure 987654 appears."}
	p := newPipe(t, Options{BudgetTokens: 100, GatewayFactory: func(profiles.Profile) inference.Gateway { return gw }})
	res, err := p.Run(context.Background(), input, "latency")
	if err != nil {
		t.Fatal(err)
	}
	if res.Fallback != "verification_failed" || res.Verified {
		t.Fatalf("introduced entity must fail verification: %+v", res)
	}
	if !strings.Contains(res.Output, "42 ms") {
		t.Fatal("fallback must deliver uncompressed context")
	}
}

func TestPipelineProviderErrorAndTimeoutFallback(t *testing.T) {
	input := strings.Repeat("padding text to exceed the budget. ", 40)
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"provider", errors.New("boom"), "provider_error"},
		{"timeout", context.DeadlineExceeded, "timeout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gw := &stubGW{err: tc.err}
			p := newPipe(t, Options{BudgetTokens: 100,
				GatewayFactory: func(profiles.Profile) inference.Gateway { return gw }})
			res, err := p.Run(context.Background(), input, "padding")
			if err != nil {
				t.Fatalf("provider failure must not abort: %v", err)
			}
			if res.Fallback != tc.want || res.Verified {
				t.Fatalf("want fallback %s, got %+v", tc.want, res)
			}
			if res.Output == "" {
				t.Fatal("fallback must deliver uncompressed context")
			}
		})
	}
}

func TestPipelineCancellationAborts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := newPipe(t, Options{BudgetTokens: 100000})
	if _, err := p.Run(ctx, "anything", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("want Canceled, got %v", err)
	}
}

func TestIntroducedEntities(t *testing.T) {
	in := "The quota is 500 tokens at 2026-11-02."
	out := "The quota is 500 tokens at 2026-11-02 with 99 extra."
	got := Introduced(in, out)
	if len(got) != 1 || !strings.Contains(got[0], "99") {
		t.Fatalf("want the99 figure, got %v", got)
	}
	if n := Introduced(in, in); len(n) != 0 {
		t.Fatalf("identical text introduced %v", n)
	}
}
