// Command tavm2eval is the M2 evaluation runner (evaluation-only tooling).
//
// It executes the fresh M2 fixtures through the context-optimization pipeline,
// computes the nine founder-specified metrics, asserts invalidation
// correctness and disjointness from the frozen M0 acceptance dataset, and
// writes immutable evidence. Failed compressions, rejections and fallbacks are
// always included in aggregates — never hidden. Exit 1 on gate violation
// (fabricated essential facts on accepted outputs, or dataset overlap).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tav/internal/contextopt"
	"tav/internal/inference"
	"tav/internal/profiles"
)

type fixture struct {
	ID              string   `json:"id"`
	Class           string   `json:"class"`
	Input           string   `json:"input"`
	Query           string   `json:"query"`
	Budget          int      `json:"budget"`
	Profile         string   `json:"profile"`
	BaseURLOverride string   `json:"base_url_override,omitempty"`
	Runs            int      `json:"runs"`
	Expect          struct {
		Cache       string `json:"cache"`
		Fallback    string `json:"fallback"`
		Rejected    bool   `json:"rejected"`
		Compression bool   `json:"compression"`
	} `json:"expect"`
	Gold struct {
		Essential       []string `json:"essential"`
		RelevantChunks  []string `json:"relevant_chunks"`
	} `json:"gold"`
	Notes string `json:"notes,omitempty"`
}

type fixtureFile struct {
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Fixtures    []fixture `json:"fixtures"`
}

type runRecord struct {
	FixtureID   string                `json:"fixture_id"`
	Class       string                `json:"class"`
	RunIndex    int                   `json:"run_index"`
	Cache       string                `json:"cache"`
	Fallback    string                `json:"fallback,omitempty"`
	Rejected    string                `json:"rejected,omitempty"`
	Verified    bool                  `json:"verified"`
	Compressed  bool                  `json:"compressed"`
	TokensIn    int                   `json:"tokens_in"`
	TokensOut   int                   `json:"tokens_out"`
	TokensBasis string                `json:"tokens_basis"`
	EstBefore   int                   `json:"est_before"`
	EstAfter    int                   `json:"est_after"`
	WallMs      int64                 `json:"wall_ms"`
	Stages      []contextopt.StageTiming `json:"stages"`
	GoldFacts   int                   `json:"gold_facts"`
	GoldKept    int                   `json:"gold_kept"`
	Introduced  []string              `json:"introduced,omitempty"`
	RetP        float64               `json:"ret_p"`
	RetR        float64               `json:"ret_r"`
	RetF1       float64               `json:"ret_f1"`
	RetComputed bool                  `json:"retrieval_computed"`
	ExpectOK    bool                  `json:"expect_ok"`
	ExpectNote  string                `json:"expect_note,omitempty"`
	Accepted    bool                  `json:"accepted"`
}

type probeResult struct {
	Name     string `json:"name"`
	Expected string `json:"expected"`
	Got      string `json:"got"`
	Pass     bool   `json:"pass"`
}

type summary struct {
	RunID       string   `json:"run_id"`
	Fixtures    int      `json:"fixtures"`
	Runs        int      `json:"runs"`
	Metrics     map[string]any `json:"metrics"`
	Probes      []probeResult `json:"invalidation_probes"`
	Coverage    map[string]any `json:"coverage"`
	Gates       map[string]any `json:"gates"`
	Fabricated  int      `json:"fabricated_essential_violations"`
	ExecutedAt  string   `json:"executed_at"`
}

func main() {
	fixturesPath := flag.String("fixtures", "eval/m2-fixtures/m2-fixtures.json", "M2 fixtures")
	m0Path := flag.String("m0-fixtures", "eval/fixtures/scenarios.json", "frozen M0 fixtures (disjointness check)")
	evidence := flag.String("evidence", "evidence", "evidence root")
	runID := flag.String("run-id", time.Now().Format("20060102-150405"), "run id")
	baseURL := flag.String("base-url", "http://127.0.0.1:11434", "local inference base URL")
	profilesPath := flag.String("profiles", "configs/profiles.json", "capability profiles")
	flag.Parse()

	raw, err := os.ReadFile(*fixturesPath)
	check(err, "read fixtures")
	var ff fixtureFile
	check(json.Unmarshal(raw, &ff), "parse fixtures")

	set, err := profiles.Load(*profilesPath)
	check(err, "load profiles")

	evDir := filepath.Join(*evidence, "m2-eval-"+*runID)
	wsRoot := filepath.Join(evDir, "ws")
	check(os.MkdirAll(wsRoot, 0o755), "mkdir workspace")
	cache, err := contextopt.OpenCache(filepath.Join(evDir, "cache.db"))
	check(err, "open cache")
	defer cache.Close()

	// --- disjointness gate: fresh fixtures must not overlap frozen M0 ---
	disjoint := checkDisjoint(*m0Path, ff.Fixtures)

	var records []runRecord
	for _, fx := range ff.Fixtures {
		prof, ok := set.Get(fx.Profile)
		if !ok {
			fatal(fmt.Sprintf("fixture %s: unknown profile %q", fx.ID, fx.Profile))
		}
		for runIdx := 1; runIdx <= max(1, fx.Runs); runIdx++ {
			rec := executeFixture(fx, runIdx, prof, set, wsRoot, cache, *baseURL)
			records = append(records, rec)
			fmt.Printf("%-7s run%d cache=%-4s fallback=%-16s verified=%-5v compressed=%-5v expect_ok=%v %s\n",
				fx.ID, runIdx, rec.Cache, orDash(rec.Fallback), rec.Verified, rec.Compressed,
				rec.ExpectOK, rec.ExpectNote)
		}
	}

	// --- invalidation probes (metric 5 correctness) ---
	probes := runInvalidationProbes(ff.Fixtures[0], set, wsRoot, cache, *baseURL, evDir)

	agg := aggregate(records, probes, ff.Fixtures)
	agg.RunID = *runID
	agg.Fixtures = len(ff.Fixtures)
	agg.ExecutedAt = time.Now().UTC().Format(time.RFC3339)

	// --- gates ---
	fabricated := 0
	for _, r := range records {
		if r.Accepted && len(r.Introduced) > 0 {
			fabricated++
		}
	}
	agg.Fabricated = fabricated
	agg.Gates = map[string]any{
		"zero_fabricated_essential_on_accepted": fabricated == 0,
		"disjoint_from_m0":                      disjoint.OK,
		"all_expectations_met":                  allExpectOK(records),
	}
	writeJSON(filepath.Join(evDir, "results.json"), records)
	writeJSON(filepath.Join(evDir, "disjointness.json"), disjoint)
	writeJSON(filepath.Join(evDir, "summary.json"), agg)

	fmt.Println("\n--- M2 evaluation summary (failures and fallbacks included) ---")
	printMetrics(agg.Metrics)
	fmt.Printf("probes: %d/%d invalidation probes passed\n",
		countPass(probes), len(probes))
	fmt.Printf("coverage: %v\n", agg.Coverage)
	fmt.Printf("gates: %v (fabricated=%d)\n", agg.Gates, fabricated)
	fmt.Printf("evidence: %s\n", evDir)

	if fabricated > 0 || !disjoint.OK {
		os.Exit(1)
	}
}

func executeFixture(fx fixture, runIdx int, prof profiles.Profile,
	set profiles.Set, wsRoot string, cache *contextopt.Cache,
	baseURL string) runRecord {

	base := baseURL
	if fx.BaseURLOverride != "" {
		base = fx.BaseURLOverride
	}
	pl, err := contextopt.NewPipeline(contextopt.Options{
		Workspace:    wsRoot,
		SourceRef:    "inline",
		BudgetTokens: fx.Budget,
		ProfileID:    fx.Profile,
		Profiles:     set,
		Adapter:      prof.Adapter,
		Model:        prof.Model,
		Cache:        cache,
		GatewayFactory: func(p profiles.Profile) inference.Gateway {
			return gatewayFor(p, base)
		},
	})
	check(err, "new pipeline")

	start := time.Now()
	res, err := pl.Run(context.Background(), fx.Input, fx.Query)
	wall := time.Since(start).Milliseconds()
	if err != nil {
		// cancellation/context errors are not evaluation outcomes
		fatal(fmt.Sprintf("fixture %s: %v", fx.ID, err))
	}

	rec := runRecord{
		FixtureID: fx.ID, Class: fx.Class, RunIndex: runIdx,
		Cache: res.Cache, Fallback: res.Fallback, Rejected: res.Rejected,
		Verified: res.Verified, TokensIn: res.TokensIn, TokensOut: res.TokensOut,
		TokensBasis: res.TokensBasis, EstBefore: res.EstBefore, EstAfter: res.EstAfter,
		WallMs: wall, Stages: res.Stages,
		Accepted: res.Verified && res.Fallback == "",
	}
	for _, s := range res.Stages {
		if s.Stage == "compress" {
			rec.Compressed = true
		}
	}

	// metric 2: gold essential retention (case-insensitive substring)
	rec.GoldFacts = len(fx.Gold.Essential)
	out := strings.ToLower(res.Output)
	for _, g := range fx.Gold.Essential {
		if strings.Contains(out, strings.ToLower(g)) {
			rec.GoldKept++
		}
	}
	// metric 3: incorrect information introduced
	rec.Introduced = contextopt.Introduced(fx.Input, res.Output)

	// metric 4: retrieval quality (standalone deterministic computation)
	if len(fx.Gold.RelevantChunks) > 0 {
		rec.RetP, rec.RetR, rec.RetF1, rec.RetComputed = retrievalScores(fx, 5)
	}

	// expectation checks
	var notes []string
	var checkCache bool
	switch fx.Expect.Cache {
	case "miss":
		checkCache = res.Cache == "miss"
	case "hit_on_last_run":
		last := runIdx == max(1, fx.Runs)
		if last {
			checkCache = res.Cache == "hit"
		} else {
			checkCache = res.Cache == "miss" // earlier runs must populate
		}
	default:
		checkCache = fx.Expect.Cache == res.Cache
	}
	if !checkCache {
		notes = append(notes, fmt.Sprintf("cache: want %s got %s", fx.Expect.Cache, res.Cache))
	}
	if res.Fallback != fx.Expect.Fallback {
		notes = append(notes, fmt.Sprintf("fallback: want %q got %q", fx.Expect.Fallback, res.Fallback))
	}
	if (res.Rejected != "") != fx.Expect.Rejected {
		notes = append(notes, fmt.Sprintf("rejected: want %v got %q", fx.Expect.Rejected, res.Rejected))
	}
	// compression expected on the first run only (later runs may hit cache)
	if runIdx == 1 && rec.Compressed != fx.Expect.Compression {
		notes = append(notes, fmt.Sprintf("compression: want %v got %v", fx.Expect.Compression, rec.Compressed))
	}
	rec.ExpectOK = len(notes) == 0
	rec.ExpectNote = strings.Join(notes, "; ")
	return rec
}

func gatewayFor(p profiles.Profile, base string) inference.Gateway {
	base = strings.TrimRight(base, "/")
	if p.Adapter == "openai" {
		if !strings.HasSuffix(base, "/v1") {
			base += "/v1"
		}
		return &inference.OpenAIAdapter{BaseURL: base, Model: p.Model}
	}
	return &inference.OllamaAdapter{BaseURL: base, Model: p.Model}
}

// retrievalScores computes precision/recall/F1@k against gold chunk substrings.
func retrievalScores(fx fixture, k int) (p, r, f1 float64, ok bool) {
	filtered, _ := contextopt.Filter(fx.Input)
	chunks := contextopt.SplitChunks(filtered, "inline", "")
	ranked := contextopt.Retrieve(fx.Query, chunks, k)
	gold := 0
	for _, c := range chunks {
		for _, g := range fx.Gold.RelevantChunks {
			if strings.Contains(c.Content, g) {
				gold++
				break
			}
		}
	}
	if gold == 0 {
		return 0, 0, 0, false
	}
	hit := 0
	for _, s := range ranked {
		for _, g := range fx.Gold.RelevantChunks {
			if strings.Contains(s.Chunk.Content, g) {
				hit++
				break
			}
		}
	}
	p = float64(hit) / float64(len(ranked))
	r = float64(hit) / float64(gold)
	if p+r > 0 {
		f1 = 2 * p * r / (p + r)
	}
	return p, r, f1, true
}

// runInvalidationProbes proves every invalidation trigger produces a miss
// (metric 5 correctness), using fixture M2-01's already-cached state.
func runInvalidationProbes(base fixture, set profiles.Set, wsRoot string,
	cache *contextopt.Cache, baseURL, evDir string) []probeResult {

	run := func(name, input string, budget int, ws, mtime string) string {
		pl, err := contextopt.NewPipeline(contextopt.Options{
			Workspace: ws, SourceRef: "inline", SourceMTime: mtime,
			BudgetTokens: budget, ProfileID: base.Profile, Profiles: set,
			Adapter: "ollama", Model: "qwen3.5:2b", Cache: cache,
			GatewayFactory: func(p profiles.Profile) inference.Gateway {
				return gatewayFor(p, baseURL)
			},
		})
		check(err, "probe pipeline")
		res, err := pl.Run(context.Background(), input, base.Query)
		check(err, "probe run")
		return res.Cache
	}
	wsB := filepath.Join(evDir, "ws-other")
	check(os.MkdirAll(wsB, 0o755), "mkdir ws-b")

	var probes []probeResult
	add := func(name, expected, got string) {
		probes = append(probes, probeResult{Name: name, Expected: expected, Got: got,
			Pass: expected == got})
	}
	// baseline state: M2-01 ran in the main loop with this workspace/input
	add("identical_input_config", "hit", run("p1", base.Input, base.Budget, wsRoot, ""))
	add("budget_changed", "miss", run("p2", base.Input, base.Budget+1, wsRoot, ""))
	add("input_changed", "miss", run("p3", base.Input+" x", base.Budget, wsRoot, ""))
	add("workspace_changed", "miss", run("p4", base.Input, base.Budget, wsB, ""))
	add("source_version_changed", "miss", run("p5", base.Input, base.Budget, wsRoot,
		"2026-01-01T00:00:00Z"))
	return probes
}

func aggregate(records []runRecord, probes []probeResult, fixtures []fixture) summary {
	total := len(records)
	m := map[string]any{}

	// metric 1: compression ratio (server basis, compression runs only)
	var ratios []float64
	for _, r := range records {
		if r.Compressed && r.TokensBasis == "server" && r.TokensIn > 0 {
			ratios = append(ratios, 1-float64(r.TokensOut)/float64(r.TokensIn))
		}
	}
	m["1_compression_ratio"] = map[string]any{
		"basis": "server_reported", "runs": len(ratios),
		"mean": round(avg(ratios)), "values": roundAll(ratios),
	}

	// metric 2: essential retention
	var kept, gold int
	for _, r := range records {
		kept += r.GoldKept
		gold += r.GoldFacts
	}
	ret := 0.0
	if gold > 0 {
		ret = float64(kept) / float64(gold)
	}
	m["2_essential_retention"] = map[string]any{
		"kept": kept, "gold": gold, "rate": round(ret),
		"basis": "gold_facts_substring_match",
	}

	// metric 3: incorrect information introduction
	var introduced []string
	for _, r := range records {
		introduced = append(introduced, r.Introduced...)
	}
	m["3_incorrect_information_introduction"] = map[string]any{
		"total_introduced_entities": len(introduced), "entities": introduced,
		"note": "structural entity diff; zero required on accepted outputs",
	}

	// metric 4: retrieval quality
	var f1s []float64
	for _, r := range records {
		if r.RetComputed {
			f1s = append(f1s, r.RetF1)
		}
	}
	m["4_retrieval_quality"] = map[string]any{
		"basis": "precision_recall_f1_at_5", "scored_runs": len(f1s),
		"mean_f1": round(avg(f1s)),
	}

	// metric 5: cache hit rate + invalidation correctness
	hits, misses := 0, 0
	for _, r := range records {
		if r.Cache == "hit" {
			hits++
		} else {
			misses++
		}
	}
	probesOK := 0
	for _, p := range probes {
		if p.Pass {
			probesOK++
		}
	}
	m["5_cache"] = map[string]any{
		"hits": hits, "misses": misses,
		"hit_rate": round(float64(hits) / float64(max(1, hits+misses))),
		"invalidation_probes_passed": probesOK,
		"invalidation_probes_total":  len(probes),
		"invalidation_correct":       probesOK == len(probes),
	}

	// metric 6: latency per stage + end to end
	stageMs := map[string]int64{}
	var wallTotal, wallMax int64
	for _, r := range records {
		wallTotal += r.WallMs
		if r.WallMs > wallMax {
			wallMax = r.WallMs
		}
		for _, s := range r.Stages {
			stageMs[s.Stage] += s.Ms
		}
	}
	m["6_latency_ms"] = map[string]any{
		"per_stage_total": stageMs, "wall_total": wallTotal,
		"wall_avg": wallTotal / int64(max(1, total)), "wall_max": wallMax,
	}

	// metric 7: verification-failure and fallback rates
	verifyFails, fallbacks := 0, 0
	for _, r := range records {
		if r.Fallback == "verification_failed" {
			verifyFails++
		}
		if r.Fallback != "" {
			fallbacks++
		}
	}
	m["7_verification_and_fallback_rates"] = map[string]any{
		"verification_failures": verifyFails, "fallbacks_all_reasons": fallbacks,
		"total_runs": total,
		"verification_failure_rate": round(float64(verifyFails) / float64(max(1, total))),
		"fallback_rate":             round(float64(fallbacks) / float64(max(1, total))),
		"breakdown":                 fallbackBreakdown(records),
	}

	// metric 8: effective compression after fallbacks (estimate basis, ALL runs)
	var sumBefore, sumAfter int
	for _, r := range records {
		sumBefore += r.EstBefore
		sumAfter += r.EstAfter
	}
	eff := 0.0
	if sumBefore > 0 {
		eff = float64(sumBefore-sumAfter) / float64(sumBefore)
	}
	m["8_effective_compression_after_fallbacks"] = map[string]any{
		"basis": "deterministic_estimate_chars_div_4",
		"sum_before": sumBefore, "sum_after_delivered": sumAfter,
		"effective_ratio": round(eff),
	}

	// metric 9: total processing overhead + net token delta
	compTokens := 0
	for _, r := range records {
		if r.Compressed && r.TokensBasis == "server" {
			compTokens += r.TokensIn + r.TokensOut
		}
	}
	net := sumBefore - sumAfter - compTokens
	m["9_total_processing_overhead"] = map[string]any{
		"compression_call_tokens": compTokens,
		"wall_ms_total":           wallTotal,
		"baseline_context_tokens_est": sumBefore,
		"delivered_context_tokens_est": sumAfter,
		"net_token_delta":          net,
		"net_positive":             net > 0,
		"note": "estimate basis for context volumes, server basis for compression cost; sign reported honestly",
	}

	// coverage
	classes := map[string]int{}
	for _, f := range fixtures {
		classes[f.Class]++
	}
	metricsCovered := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	return summary{
		Metrics: m,
		Probes:  probes,
		Coverage: map[string]any{
			"fixture_classes": classes,
			"metrics_computed": metricsCovered,
			"gaps": []string{
				"TTL expiry covered by unit tests (injected clock), not this run",
				"semantic correctness NOT claimed from structural checks (spec 7 honesty rule)",
				"premium/savings metrics N/A — no premium interface (B1)",
				"embedding retrieval phase not adopted (spec 3, out of M2 acceptance)",
			},
		},
	}
}

func fallbackBreakdown(records []runRecord) map[string]int {
	out := map[string]int{}
	for _, r := range records {
		if r.Fallback != "" {
			out[r.Fallback]++
		}
		if r.Rejected != "" {
			out["rejected:"+r.Rejected] += 0 // presence noted without inflating counts
		}
	}
	return out
}

type disjointResult struct {
	OK              bool     `json:"ok"`
	M0Fixtures      int      `json:"m0_fixtures"`
	M2Fixtures      int      `json:"m2_fixtures"`
	SharedIDs       []string `json:"shared_ids"`
	SharedInputs    []string `json:"shared_inputs"`
	Method          string   `json:"method"`
}

func checkDisjoint(m0Path string, m2 []fixture) disjointResult {
	res := disjointResult{Method: "scenario-id equality and exact input equality"}
	raw, err := os.ReadFile(m0Path)
	if err != nil {
		res.OK = false
		res.Method += " (M0 fixtures unreadable: " + err.Error() + ")"
		return res
	}
	var m0 struct {
		Scenarios []struct {
			ID    string `json:"id"`
			Input string `json:"input"`
		} `json:"scenarios"`
	}
	if err := json.Unmarshal(raw, &m0); err != nil {
		res.OK = false
		res.Method += " (M0 parse error: " + err.Error() + ")"
		return res
	}
	res.M0Fixtures = len(m0.Scenarios)
	res.M2Fixtures = len(m2)
	m0Inputs := map[string]string{}
	for _, s := range m0.Scenarios {
		m0Inputs[s.Input] = s.ID
	}
	for _, f := range m2 {
		for _, s := range m0.Scenarios {
			if f.ID == s.ID {
				res.SharedIDs = append(res.SharedIDs, f.ID)
			}
		}
		if id, ok := m0Inputs[f.Input]; ok {
			res.SharedInputs = append(res.SharedInputs, f.ID+"=="+id)
		}
	}
	res.OK = len(res.SharedIDs) == 0 && len(res.SharedInputs) == 0
	return res
}

func allExpectOK(records []runRecord) bool {
	for _, r := range records {
		if !r.ExpectOK {
			return false
		}
	}
	return true
}

func printMetrics(m map[string]any) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	for _, k := range keys {
		b, _ := json.Marshal(m[k])
		fmt.Printf("%s: %s\n", k, string(b))
	}
}

// --- small helpers ---

func check(err error, what string) {
	if err != nil {
		fatal(what + ": " + err.Error())
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "tavm2eval: "+msg)
	os.Exit(2)
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	check(err, "marshal")
	check(os.WriteFile(path, b, 0o644), "write "+path)
}

func avg(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func round(x float64) float64 {
	return float64(int64(x*1000+0.5)) / 1000
}

func roundAll(xs []float64) []float64 {
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = round(x)
	}
	return out
}

func countPass(probes []probeResult) int {
	n := 0
	for _, p := range probes {
		if p.Pass {
			n++
		}
	}
	return n
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
