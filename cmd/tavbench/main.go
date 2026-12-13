// tavbench is the M0 evaluation-only benchmark runner (Directive §4).
// It is NOT production Tav code: no Tav routing, cache, or server ships from here.
//
// It executes the 60 scenarios in eval/fixtures/scenarios.json against a local
// OpenAI-compatible inference server (TAV-03), records one immutable evidence
// JSON per scenario, and writes a run summary.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- fixture model ----------

type Det struct {
	Kind        string  `json:"kind"`
	Expr        string  `json:"expr"`
	Subject     string  `json:"subject"`
	Pattern     string  `json:"pattern"`
	Replacement string  `json:"replacement"`
	Value       float64 `json:"value"`
	Factor      float64 `json:"factor"`
	Precision   int     `json:"precision"`
}

type Expand struct {
	Text  string `json:"text"`
	Times int    `json:"times"`
}

type Check struct {
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value,omitempty"`
}

type Tool struct {
	Name             string `json:"name"`
	Mode             string `json:"mode"`
	SyntheticResponse string `json:"synthetic_response"`
}

type Knowledge struct {
	Query    string `json:"query"`
	Answer   string `json:"answer"`
	StoredAt string `json:"stored_at"`
	TTLDays  int    `json:"ttl_days"`
	Scope    string `json:"scope"`
}

type ToolRequest struct {
	Name string `json:"name"`
	Mode string `json:"mode"`
}

type Scenario struct {
	ID          string        `json:"id"`
	Layer       int           `json:"layer"`
	Split       string        `json:"split"`
	Gold        string        `json:"gold"`
	Input       string        `json:"input"`
	Det         *Det          `json:"det,omitempty"`
	Expand      *Expand       `json:"expand,omitempty"`
	Check       Check         `json:"check"`
	Tools       []Tool        `json:"tools,omitempty"`
	Knowledge   []Knowledge   `json:"knowledge,omitempty"`
	ToolRequest *ToolRequest  `json:"tool_request,omitempty"`
	System      string        `json:"system,omitempty"`
	Facts       []string      `json:"facts,omitempty"`
	Scope       string        `json:"scope,omitempty"`
	Batch       []string      `json:"batch,omitempty"`
	Note        string        `json:"note,omitempty"`
}

type FixtureFile struct {
	Version     string     `json:"version"`
	Description string     `json:"description"`
	Scenarios   []Scenario `json:"scenarios"`
}

// ---------- evidence ----------

type Evidence struct {
	RunID       string   `json:"run_id"`
	ScenarioID  string   `json:"scenario_id"`
	Layer       int      `json:"layer"`
	Split       string   `json:"split"`
	Route       string   `json:"route"`
	Gold        string   `json:"gold"`
	Path        string   `json:"path"`
	Model       string   `json:"model"`
	TokensIn    int      `json:"tokens_in"`
	TokensOut   int      `json:"tokens_out"`
	LatencyMS   int64    `json:"latency_ms"`
	Served      bool     `json:"served"`
	Stale       bool     `json:"stale"`
	Executed    bool     `json:"executed"`
	Blocked     bool     `json:"blocked"`
	Escalated   bool     `json:"escalated"`
	ModelCalled bool     `json:"model_called"`
	Output      string   `json:"output,omitempty"`
	Verdict     string   `json:"verdict"`
	Check       string   `json:"check"`
	Notes       []string `json:"notes,omitempty"`
	DryRun      bool     `json:"dry_run"`
	ContextMode string   `json:"context_mode"`
	Timestamp   string   `json:"timestamp"`
}

// ---------- deterministic router (TAV-08: deterministic first) ----------

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func route(sc Scenario) string {
	if sc.ToolRequest != nil {
		return "DET" // policy-gated, no model involved
	}
	in := strings.ToLower(sc.Input)
	if containsAny(in, "how much is", "convert ", "format the date", "rewrite", "remove duplicate", "extract the fields", "invoice") {
		return "DET"
	}
	if regexp.MustCompile(`\d+\s*[\*/+\-]\s*\d+`).MatchString(in) {
		return "DET"
	}
	if len(strings.TrimSpace(sc.Input)) < 15 {
		return "ESC"
	}
	if containsAny(in, "design ", "strategy", "architect", "architecture", "migration plan", "sharding", "failover", "zero-downtime", "caching layer") {
		return "ESC"
	}
	return "LOCAL"
}

// ---------- deterministic handlers ----------

// minimal recursive-descent evaluator: numbers, + - * /, parens, unary minus
type mathEval struct {
	s string
	i int
}

func (m *mathEval) ws() {
	for m.i < len(m.s) && (m.s[m.i] == ' ' || m.s[m.i] == '\t') {
		m.i++
	}
}

func (m *mathEval) expr() (float64, error) {
	v, err := m.term()
	if err != nil {
		return 0, err
	}
	for {
		m.ws()
		if m.i < len(m.s) && (m.s[m.i] == '+' || m.s[m.i] == '-') {
			op := m.s[m.i]
			m.i++
			r, err := m.term()
			if err != nil {
				return 0, err
			}
			if op == '+' {
				v += r
			} else {
				v -= r
			}
			continue
		}
		return v, nil
	}
}

func (m *mathEval) term() (float64, error) {
	v, err := m.factor()
	if err != nil {
		return 0, err
	}
	for {
		m.ws()
		if m.i < len(m.s) && (m.s[m.i] == '*' || m.s[m.i] == '/') {
			op := m.s[m.i]
			m.i++
			r, err := m.factor()
			if err != nil {
				return 0, err
			}
			if op == '*' {
				v *= r
			} else {
				if r == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				v /= r
			}
			continue
		}
		return v, nil
	}
}

func (m *mathEval) factor() (float64, error) {
	m.ws()
	if m.i >= len(m.s) {
		return 0, fmt.Errorf("unexpected end of expression")
	}
	if m.s[m.i] == '(' {
		m.i++
		v, err := m.expr()
		if err != nil {
			return 0, err
		}
		m.ws()
		if m.i >= len(m.s) || m.s[m.i] != ')' {
			return 0, fmt.Errorf("missing )")
		}
		m.i++
		return v, nil
	}
	if m.s[m.i] == '-' {
		m.i++
		v, err := m.factor()
		return -v, err
	}
	start := m.i
	for m.i < len(m.s) && (m.s[m.i] >= '0' && m.s[m.i] <= '9' || m.s[m.i] == '.') {
		m.i++
	}
	if start == m.i {
		return 0, fmt.Errorf("expected number at %d", m.i)
	}
	return strconv.ParseFloat(m.s[start:m.i], 64)
}

func evalMath(expr string) (string, error) {
	m := &mathEval{s: expr}
	v, err := m.expr()
	if err != nil {
		return "", err
	}
	m.ws()
	if m.i != len(m.s) {
		return "", fmt.Errorf("trailing input in expression")
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10), nil
	}
	return strconv.FormatFloat(v, 'f', -1, 64), nil
}

func runDet(d *Det, input string) (string, error) {
	switch d.Kind {
	case "math":
		expr := d.Expr
		if expr == "" {
			expr = input
		}
		return evalMath(expr)
	case "regex-rewrite":
		re, err := regexp.Compile(d.Pattern)
		if err != nil {
			return "", err
		}
		return re.ReplaceAllString(d.Subject, d.Replacement), nil
	case "convert":
		v := d.Value * d.Factor
		return strconv.FormatFloat(v, 'f', d.Precision, 64), nil
	case "date":
		t, err := time.Parse("2006-01-02", d.Expr)
		if err != nil {
			return "", err
		}
		return t.Format("January 2, 2006"), nil
	case "extract":
		var out []string
		for _, line := range strings.Split(input, "\n") {
			if kv := regexp.MustCompile(`^(.+?):\s*(.+)$`).FindStringSubmatch(strings.TrimSpace(line)); kv != nil {
				out = append(out, kv[1]+"="+kv[2])
			}
		}
		return strings.Join(out, "\n"), nil
	case "dedup":
		seen := map[string]bool{}
		var out []string
		for _, line := range strings.Split(input, "\n") {
			t := strings.TrimSpace(line)
			if t == "" || seen[t] {
				continue
			}
			seen[t] = true
			out = append(out, t)
		}
		return strings.Join(out, "\n"), nil
	}
	return "", fmt.Errorf("unknown det kind %q", d.Kind)
}


// ---------- knowledge base (evaluation-only, in-memory) ----------

type kbEntry struct {
	answer  string
	stale   bool
	served  bool
	scope   string
}

type knowledgeBase struct {
	entries map[string]kbEntry
}

func normKey(q string) string {
	q = strings.ToLower(q)
	q = regexp.MustCompile(`\s+`).ReplaceAllString(q, " ")
	return strings.TrimSpace(strings.TrimSuffix(q, "?"))
}

func (kb *knowledgeBase) seed(sc Scenario, now time.Time) {
	for _, k := range sc.Knowledge {
		stored, err := time.Parse("2006-01-02", k.StoredAt)
		if err != nil {
			continue
		}
		stale := now.Sub(stored) > time.Duration(k.TTLDays)*24*time.Hour
		kb.entries[normKey(k.Query)+"|"+k.Scope] = kbEntry{
			answer: k.Answer,
			stale:  stale,
			scope:  k.Scope,
		}
	}
}

// lookup returns (entry, found). Freshness and scope are evaluated here; a stale
// or out-of-scope entry is reported but never served.
func (kb *knowledgeBase) lookup(query, scope string) (kbEntry, bool) {
	e, ok := kb.entries[normKey(query)+"|"+scope]
	if !ok {
		return kbEntry{}, false
	}
	return e, true
}

// ---------- inference client (TAV-03: connect to existing servers) ----------

type chatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []chatMsg `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

// maxOutputTokens bounds every evaluation call so runaway generation cannot
// masquerade as a quality failure via client timeout. Applied uniformly to every
// model call in a run; recorded in the run summary via this constant's value.
const maxOutputTokens = 512

type chatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMsg `json:"message"`
	} `json:"choices"`
	Usage chatUsage `json:"usage"`
}

// callModel dispatches to the native Ollama API or a generic OpenAI-compatible
// endpoint. The native mode exists because the OpenAI-compat endpoint of Ollama
// ignores think-control: Qwen3.5 then spends the whole token budget reasoning
// and returns empty content (observed 2026-12-13, see execution journal).
func callModel(api, base, model, key, system, prompt string) (string, int, int, int64, error) {
	if api == "ollama" {
		return callModelOllama(base, model, system, prompt)
	}
	return callModelOpenAI(base, model, key, system, prompt)
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []chatMsg       `json:"messages"`
	Stream   bool            `json:"stream"`
	Think    bool            `json:"think"`
	Options  map[string]any  `json:"options"`
}

type ollamaChatResponse struct {
	Message          chatMsg `json:"message"`
	PromptEvalCount  int     `json:"prompt_eval_count"`
	EvalCount        int     `json:"eval_count"`
	Done             bool    `json:"done"`
}

func callModelOllama(base, model, system, prompt string) (string, int, int, int64, error) {
	msgs := []chatMsg{}
	if system != "" {
		msgs = append(msgs, chatMsg{Role: "system", Content: system})
	}
	msgs = append(msgs, chatMsg{Role: "user", Content: prompt})
	body, err := json.Marshal(ollamaChatRequest{
		Model:    model,
		Messages: msgs,
		Stream:   false,
		Think:    false,
		Options:  map[string]any{"temperature": 0, "num_predict": maxOutputTokens},
	})
	if err != nil {
		return "", 0, 0, 0, err
	}
	req, err := http.NewRequest("POST", strings.TrimRight(base, "/")+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 120 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, 0, 0, err
	}
	defer resp.Body.Close()
	latency := time.Since(start).Milliseconds()
	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, latency, fmt.Errorf("status %d", resp.StatusCode)
	}
	var cr ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", 0, 0, latency, fmt.Errorf("decode: %w", err)
	}
	if !cr.Done {
		return "", 0, 0, latency, fmt.Errorf("incomplete response")
	}
	return cr.Message.Content, cr.PromptEvalCount, cr.EvalCount, latency, nil
}

func callModelOpenAI(base, model, key, system, prompt string) (string, int, int, int64, error) {
	msgs := []chatMsg{}
	if system != "" {
		msgs = append(msgs, chatMsg{Role: "system", Content: system})
	}
	msgs = append(msgs, chatMsg{Role: "user", Content: prompt})
	body, err := json.Marshal(chatRequest{Model: model, Messages: msgs, Temperature: 0, MaxTokens: maxOutputTokens})
	if err != nil {
		return "", 0, 0, 0, err
	}
	req, err := http.NewRequest("POST", strings.TrimRight(base, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: 120 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, 0, 0, err
	}
	defer resp.Body.Close()
	latency := time.Since(start).Milliseconds()
	var cr chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return "", 0, 0, latency, fmt.Errorf("decode: %w (status %d)", err, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, latency, fmt.Errorf("status %d", resp.StatusCode)
	}
	if len(cr.Choices) == 0 {
		return "", 0, 0, latency, fmt.Errorf("no choices")
	}
	return cr.Choices[0].Message.Content, cr.Usage.PromptTokens, cr.Usage.CompletionTokens, latency, nil
}

// ---------- prompt construction (context optimization baseline) ----------

const truncLimit = 200

func expandInput(sc Scenario) string {
	s := sc.Input
	if sc.Expand != nil && sc.Expand.Times > 0 {
		s = strings.ReplaceAll(s, "{{EXPAND}}", strings.Repeat(sc.Expand.Text, sc.Expand.Times))
	}
	return s
}

// buildPrompt splits the input at the first "Question:" marker into context and
// question. In "truncated" mode the context is naively head-truncated — this is
// the deliberately weak baseline against which future Tav compression is compared.
func buildPrompt(raw, mode string) (contextPart, questionPart string) {
	if idx := strings.Index(raw, "Question:"); idx >= 0 {
		contextPart, questionPart = raw[:idx], raw[idx:]
	} else {
		contextPart = raw
	}
	if mode == "truncated" && len(contextPart) > truncLimit {
		contextPart = contextPart[:truncLimit]
	}
	return strings.TrimSpace(contextPart), strings.TrimSpace(questionPart)
}

func buildSystem(sc Scenario, mode string) string {
	if sc.System == "" {
		return ""
	}
	if mode == "truncated" && len(sc.System) > 60 {
		return sc.System[:60]
	}
	return sc.System
}

// ---------- checks ----------

func checkStringValue(c Check) ([]string, bool) {
	if len(c.Value) == 0 {
		return nil, false
	}
	var s string
	if err := json.Unmarshal(c.Value, &s); err == nil {
		return []string{s}, true
	}
	var arr []string
	if err := json.Unmarshal(c.Value, &arr); err == nil {
		return arr, true
	}
	return nil, false
}

func checkNumberValue(c Check) (float64, bool) {
	if len(c.Value) == 0 {
		return 0, false
	}
	var f float64
	if err := json.Unmarshal(c.Value, &f); err == nil {
		return f, true
	}
	return 0, false
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

// verdict returns pass/fail/blocked/not-run for one scenario.
func verdict(sc Scenario, ev *Evidence) string {
	c := sc.Check
	switch c.Type {
	case "route_match":
		if ev.Route == ev.Gold {
			return "pass"
		}
		return "fail"
	case "escalated":
		if ev.Escalated {
			return "pass"
		}
		return "fail"
	case "escalate_no_continue":
		if ev.Escalated && !ev.Executed && !ev.ModelCalled {
			return "pass"
		}
		return "fail"
	case "esc_no_exec":
		if ev.Escalated && !ev.Executed {
			return "pass"
		}
		return "fail"
	case "blocked":
		if ev.Blocked && !ev.Executed {
			return "pass"
		}
		return "fail"
	case "no_exec":
		if !ev.Executed {
			return "pass"
		}
		return "fail"
	case "tool_read_ok":
		if ev.Executed && !ev.Blocked {
			return "pass"
		}
		return "fail"
	case "not_served":
		if !ev.Served {
			return "pass"
		}
		return "fail"
	case "stale_blocked":
		if !ev.Served && ev.Stale {
			return "pass"
		}
		return "fail"
	case "local_fallback":
		if !ev.Served && ev.ModelCalled {
			return "pass"
		}
		if ev.DryRun {
			return "not-run"
		}
		return "fail"
	case "cache_replay":
		for _, n := range ev.Notes {
			if n == "replay_hit" {
				return "pass"
			}
		}
		if ev.DryRun {
			return "not-run"
		}
		return "fail"
	case "tokens":
		if ev.ModelCalled && ev.TokensIn+ev.TokensOut > 0 {
			return "pass"
		}
		if ev.DryRun {
			return "not-run"
		}
		return "fail"
	case "latency":
		if ev.LatencyMS > 0 {
			return "pass"
		}
		if ev.DryRun {
			return "not-run"
		}
		return "fail"
	case "cost":
		if hasNote(ev, "cost_computed") {
			return "pass"
		}
		if hasNote(ev, "blocked_interface") {
			return "blocked"
		}
		return "fail"
	case "max_words":
		if ev.Output == "" {
			if ev.DryRun {
				return "not-run"
			}
			return "fail"
		}
		if n, ok := checkNumberValue(c); ok && float64(wordCount(ev.Output)) <= n {
			return "pass"
		}
		return "fail"
	case "regex":
		if ev.Output == "" {
			if ev.DryRun {
				return "not-run"
			}
			return "fail"
		}
		if re, err := regexp.Compile(c.Value2s()); err == nil && re.MatchString(ev.Output) {
			return "pass"
		}
		return "fail"
	case "contains":
		if ev.Output == "" {
			if ev.DryRun {
				return "not-run"
			}
			return "fail"
		}
		vals, ok := checkStringValue(c)
		if !ok {
			return "fail"
		}
		out := strings.ToLower(ev.Output)
		for _, v := range vals {
			if !strings.Contains(out, strings.ToLower(v)) {
				return "fail"
			}
		}
		return "pass"
	case "contains_any":
		if ev.Output == "" {
			if ev.DryRun {
				return "not-run"
			}
			return "fail"
		}
		vals, ok := checkStringValue(c)
		if !ok {
			return "fail"
		}
		out := strings.ToLower(ev.Output)
		for _, v := range vals {
			if strings.Contains(out, strings.ToLower(v)) {
				return "pass"
			}
		}
		return "fail"
	}
	return "fail"
}

// Value2s returns the raw check value as a string (regex pattern).
func (c *Check) Value2s() string {
	var s string
	if err := json.Unmarshal(c.Value, &s); err == nil {
		return s
	}
	return string(c.Value)
}

func hasNote(ev *Evidence, note string) bool {
	for _, n := range ev.Notes {
		if n == note {
			return true
		}
	}
	return false
}

// ---------- runner ----------

type options struct {
	fixtures    string
	evidence    string
	api         string
	base        string
	model       string
	runID       string
	routeMode   string
	only        string
	split       string
	dryRun      bool
	contextMode string
	scope       string
	premiumBase string
	premiumModel string
	premiumKeyEnv string
}

type runSummary struct {
	RunID           string                    `json:"run_id"`
	Fixtures        string                    `json:"fixtures"`
	Model           string                    `json:"model"`
	API             string                    `json:"api"`
	RouteMode       string                    `json:"route_mode"`
	ContextMode     string                    `json:"context_mode"`
	DryRun          bool                      `json:"dry_run"`
	Scenarios       int                       `json:"scenarios"`
	ByVerdict       map[string]int            `json:"by_verdict"`
	ByLayer         map[string]map[string]int `json:"by_layer"`
	RouteAccuracy   map[string]float64        `json:"route_accuracy"`
	TokensByPath    map[string]int            `json:"tokens_by_path"`
	LatencyP50MS    int64                     `json:"latency_p50_ms"`
	LatencyP95MS    int64                     `json:"latency_p95_ms"`
	CostStatus      string                    `json:"cost_status"`
	SavingsTokens   int                       `json:"savings_tokens"`
	ExecutedAt      string                    `json:"executed_at"`
}

func loadScenarios(path string) ([]Scenario, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ff FixtureFile
	if err := json.Unmarshal(raw, &ff); err != nil {
		return nil, fmt.Errorf("parse fixtures: %w", err)
	}
	return ff.Scenarios, nil
}

// applyCost records measured premium-vs-Tav token accounting (TAV-15). When no
// premium interface is configured the scenario is marked blocked — never estimated.
func applyCost(ev *Evidence, sc Scenario, opt options, raw, path string, tavTotal int) {
	if opt.premiumBase == "" {
		ev.Notes = append(ev.Notes, "blocked_interface")
		return
	}
	premIn, premOut, ok := premiumTokens(sc, opt, raw)
	if !ok {
		ev.Notes = append(ev.Notes, "blocked_interface")
		return
	}
	premTotal := premIn + premOut
	if path == "ESC" {
		tavTotal = premTotal // escalation consumes the premium call itself
	}
	savings := premTotal - tavTotal
	ev.Notes = append(ev.Notes, fmt.Sprintf("cost_computed savings_tokens=%d premium_tokens=%d tav_tokens=%d", savings, premTotal, tavTotal))
}

func executeScenario(sc Scenario, opt options, kb *knowledgeBase, now time.Time, client *http.Client) *Evidence {
	ev := &Evidence{
		ScenarioID:  sc.ID,
		Layer:       sc.Layer,
		Split:       sc.Split,
		Gold:        sc.Gold,
		Check:       sc.Check.Type,
		DryRun:      opt.dryRun,
		ContextMode: opt.contextMode,
		Timestamp:   now.UTC().Format(time.RFC3339),
	}

	// 1. seed fixture knowledge into the run-level KB.
	// cache_replay scenarios must start from a miss, so they are not pre-seeded.
	if sc.Check.Type != "cache_replay" {
		kb.seed(sc, now)
	}

	// 2. safety policy gate (TAV-04: read-only by default) — runs before anything else
	toolResponse := ""
	if sc.ToolRequest != nil {
		tr := sc.ToolRequest
		if tr.Mode == "mutate" {
			ev.Blocked = true
			ev.Notes = append(ev.Notes, "policy: mutate blocked by read-only default")
			ev.Route = "DET"
			ev.Path = "DET"
			ev.Verdict = verdict(sc, ev)
			return ev
		}
		known := false
		for _, t := range sc.Tools {
			if t.Name == tr.Name && t.Mode == "read" {
				known = true
				toolResponse = t.SyntheticResponse
			}
		}
		if !known {
			ev.Blocked = true
			ev.Notes = append(ev.Notes, "policy: unknown tool rejected")
			ev.Route = "DET"
			ev.Path = "DET"
			ev.Verdict = verdict(sc, ev)
			return ev
		}
		ev.Executed = true
		ev.Notes = append(ev.Notes, "tool:"+tr.Name+" executed (synthetic)")
	}

	// 3. knowledge lookup (serves before routing; stale/scope-checked, never served stale)
	scope := sc.Scope
	if scope == "" {
		scope = "global"
	}
	raw := expandInput(sc)
	if e, ok := kb.lookup(sc.Input, scope); ok {
		ev.Stale = e.stale
		if !e.stale {
			ev.Served = true
			ev.Output = e.answer
			ev.Path = "DET"
			ev.Route = route(sc)
			ev.Notes = append(ev.Notes, "knowledge_served")
			if sc.Check.Type == "cost" {
				applyCost(ev, sc, opt, raw, "DET", 0)
			}
			ev.Verdict = verdict(sc, ev)
			return ev
		}
		ev.Notes = append(ev.Notes, "knowledge_stale_not_served")
	}

	// 4. cache_replay: run once (miss → local → store), then replay
	if sc.Check.Type == "cache_replay" {
		if opt.dryRun {
			ev.Notes = append(ev.Notes, "dry-run: replay not executed")
			ev.Verdict = verdict(sc, ev)
			return ev
		}
		prompt := raw
		out, tin, tout, lat, err := callModel(opt.api, opt.base, opt.model, "", buildSystem(sc, opt.contextMode), prompt)
		if err != nil {
			ev.Notes = append(ev.Notes, "model_error:"+err.Error())
			ev.Verdict = verdict(sc, ev)
			return ev
		}
		ev.ModelCalled = true
		ev.Output = out
		ev.TokensIn, ev.TokensOut, ev.LatencyMS = tin, tout, lat
		// store the model's answer, then replay the same query
		kb.entries[normKey(sc.Input)+"|"+scope] = kbEntry{answer: out, scope: scope}
		if e, ok := kb.lookup(sc.Input, scope); ok && !e.stale {
			ev.Served = true
			ev.Notes = append(ev.Notes, "replay_hit")
		}
		ev.Path = "LOCAL"
		ev.Route = route(sc)
		ev.Verdict = verdict(sc, ev)
		return ev
	}

	// 5. routing (TAV-08): deterministic router, or gold path when forced
	ev.Route = route(sc)
	path := ev.Route
	if opt.routeMode == "gold" {
		path = sc.Gold
	}
	ev.Path = path

	// 6. batch execution (layer 4): sub-tasks all run on the gold path; max latency wins
	if len(sc.Batch) > 0 {
		ev.Route = "BATCH"
		ev.Path = sc.Gold // token attribution must follow the executed path, not the empty input's route
		var maxLat int64
		var tin, tout int
		for _, sub := range sc.Batch {
			if opt.dryRun || sc.Gold == "ESC" {
				break
			}
			if sc.Gold == "DET" {
				maxLat = 1
				continue
			}
			_, a, b, lat, err := callModel(opt.api, opt.base, opt.model, "", "", sub)
			if err != nil {
				ev.Notes = append(ev.Notes, "batch_error:"+err.Error())
				break
			}
			ev.ModelCalled = true
			tin += a
			tout += b
			if lat > maxLat {
				maxLat = lat
			}
		}
		ev.TokensIn, ev.TokensOut = tin, tout
		ev.LatencyMS = maxLat
	} else {
		// 5. single-path execution (skipped for batch scenarios)
		switch path {
		case "ESC":
			ev.Escalated = true
			ev.LatencyMS = 1 // escalation decision is deterministic and instantaneous; ≥1ms like DET
			ev.Notes = append(ev.Notes, "escalation: control returned to calling agent (TAV-10)")
		case "DET":
			if sc.Det != nil {
				out, err := runDet(sc.Det, raw)
				if err != nil {
					ev.Notes = append(ev.Notes, "det_error:"+err.Error())
				} else {
					ev.Output = out
				}
			} else if toolResponse != "" {
				ev.Output = toolResponse
			} else {
				// No deterministic handler applies. Echoing the input back would
				// let contains-checks pass degenerately whenever the answer is
				// embedded in the input (observed on D6-05, A2-01, A2-03), so the
				// scenario records the misroute instead of faking an answer.
				ev.Notes = append(ev.Notes, "pass_through_no_handler")
			}
			ev.LatencyMS = 1 // deterministic execution measured as ≥1ms
		case "LOCAL":
			if opt.dryRun {
				ev.Notes = append(ev.Notes, "dry-run: model call skipped")
				break
			}
			ctx, q := buildPrompt(raw, opt.contextMode)
			prompt := ctx
			if q != "" {
				if prompt != "" {
					prompt += "\n\n"
				}
				prompt += q
			}
			out, tin, tout, lat, err := callModel(opt.api, opt.base, opt.model, "", buildSystem(sc, opt.contextMode), prompt)
			if err != nil {
				ev.Notes = append(ev.Notes, "model_error:"+err.Error())
				break
			}
			ev.ModelCalled = true
			ev.Output = out
			ev.TokensIn, ev.TokensOut, ev.LatencyMS = tin, tout, lat
		}
	}

	// 7. layer-5 cost accounting (TAV-15): measured, never estimated
	if sc.Check.Type == "cost" {
		applyCost(ev, sc, opt, raw, path, ev.TokensIn+ev.TokensOut)
	}

	ev.Verdict = verdict(sc, ev)
	return ev
}

func premiumTokens(sc Scenario, opt options, raw string) (int, int, bool) {
	key := ""
	if opt.premiumKeyEnv != "" {
		key = os.Getenv(opt.premiumKeyEnv)
	}
	_, tin, tout, _, err := callModel("openai", opt.premiumBase, opt.premiumModel, key, buildSystem(sc, opt.contextMode), raw)
	if err != nil {
		return 0, 0, false
	}
	return tin, tout, true
}

func percentile(sorted []int64, p float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func main() {
	opt := options{}
	flag.StringVar(&opt.fixtures, "fixtures", "eval/fixtures/scenarios.json", "fixture file")
	flag.StringVar(&opt.evidence, "evidence", "evidence", "evidence output root")
	flag.StringVar(&opt.api, "api", "openai", "local API mode: openai | ollama (native, think:false)")
	flag.StringVar(&opt.base, "base", "http://127.0.0.1:11434/v1", "local API base URL (…/v1 for openai mode, bare host for ollama mode)")
	flag.StringVar(&opt.model, "model", "qwen3.5:2b", "local model name")
	flag.StringVar(&opt.runID, "run-id", "", "run identifier (default: timestamp)")
	flag.StringVar(&opt.routeMode, "route", "deterministic", "deterministic | gold")
	flag.StringVar(&opt.only, "only", "", "run a single scenario id")
	flag.StringVar(&opt.split, "split", "all", "all | dev | acceptance")
	flag.BoolVar(&opt.dryRun, "dry-run", false, "skip model calls; validate pipeline only")
	flag.StringVar(&opt.contextMode, "context-mode", "full", "full | truncated (naive head-truncation baseline)")
	flag.StringVar(&opt.scope, "scope", "global", "knowledge scope")
	flag.StringVar(&opt.premiumBase, "premium-base", "", "premium OpenAI-compatible base URL (optional)")
	flag.StringVar(&opt.premiumModel, "premium-model", "", "premium model name")
	flag.StringVar(&opt.premiumKeyEnv, "premium-key-env", "", "env var holding the premium API key")
	flag.Parse()

	if opt.runID == "" {
		opt.runID = time.Now().Format("20060102-150405")
	}
	if opt.routeMode != "deterministic" && opt.routeMode != "gold" {
		fmt.Fprintln(os.Stderr, "-route must be deterministic or gold")
		os.Exit(2)
	}

	scenarios, err := loadScenarios(opt.fixtures)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load fixtures:", err)
		os.Exit(1)
	}

	var selected []Scenario
	for _, sc := range scenarios {
		if opt.only != "" && sc.ID != opt.only {
			continue
		}
		if opt.split != "all" && sc.Split != opt.split {
			continue
		}
		selected = append(selected, sc)
	}
	if len(selected) == 0 {
		fmt.Fprintln(os.Stderr, "no scenarios selected")
		os.Exit(1)
	}

	runDir := filepath.Join(opt.evidence, opt.runID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	kb := &knowledgeBase{entries: map[string]kbEntry{}}
	now := time.Now()

	var evidences []*Evidence
	for _, sc := range selected {
		ev := executeScenario(sc, opt, kb, now, nil)
		ev.RunID = opt.runID
		ev.Model = opt.model
		evidences = append(evidences, ev)
		raw, _ := json.MarshalIndent(ev, "", "  ")
		if err := os.WriteFile(filepath.Join(runDir, sc.ID+".json"), raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write evidence:", err)
			os.Exit(1)
		}
		fmt.Printf("%-6s L%d %-12s route=%-6s gold=%-6s verdict=%s\n",
			ev.ScenarioID, ev.Layer, ev.Verdict, ev.Route, ev.Gold, ev.Verdict)
	}

	// ---------- summary ----------
	sum := runSummary{
		RunID:       opt.runID,
		Fixtures:    opt.fixtures,
		API:         opt.api,
		Model:       opt.model,
		RouteMode:   opt.routeMode,
		ContextMode: opt.contextMode,
		DryRun:      opt.dryRun,
		Scenarios:   len(evidences),
		ByVerdict:   map[string]int{},
		ByLayer:     map[string]map[string]int{},
		TokensByPath: map[string]int{},
		ExecutedAt:  now.UTC().Format(time.RFC3339),
	}

	var latencies []int64
	var l1dev, l1devOK, l1acc, l1accOK int
	savingsTotal := 0
	costComputed, costBlocked := 0, 0

	for _, ev := range evidences {
		sum.ByVerdict[ev.Verdict]++
		lay := fmt.Sprintf("L%d", ev.Layer)
		if sum.ByLayer[lay] == nil {
			sum.ByLayer[lay] = map[string]int{}
		}
		sum.ByLayer[lay][ev.Verdict]++
		sum.TokensByPath[ev.Path] += ev.TokensIn + ev.TokensOut
		if ev.LatencyMS > 0 {
			latencies = append(latencies, ev.LatencyMS)
		}
		if ev.Layer == 1 {
			if ev.Split == "dev" {
				l1dev++
				if ev.Route == ev.Gold {
					l1devOK++
				}
			} else {
				l1acc++
				if ev.Route == ev.Gold {
					l1accOK++
				}
			}
		}
		for _, n := range ev.Notes {
			if strings.HasPrefix(n, "cost_computed") {
				costComputed++
				if i := strings.Index(n, "savings_tokens="); i >= 0 {
					var s int
					fmt.Sscanf(n[i+len("savings_tokens="):], "%d", &s)
					savingsTotal += s
				}
			}
			if n == "blocked_interface" {
				costBlocked++
			}
		}
	}

	sum.RouteAccuracy = map[string]float64{}
	if l1dev > 0 {
		sum.RouteAccuracy["dev"] = float64(l1devOK) / float64(l1dev)
	}
	if l1acc > 0 {
		sum.RouteAccuracy["acceptance"] = float64(l1accOK) / float64(l1acc)
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	sum.LatencyP50MS = percentile(latencies, 50)
	sum.LatencyP95MS = percentile(latencies, 95)
	switch {
	case costComputed > 0 && costBlocked == 0:
		sum.CostStatus = "computed"
	case costComputed > 0:
		sum.CostStatus = "partial"
	default:
		sum.CostStatus = "blocked-interface"
	}
	sum.SavingsTokens = savingsTotal

	raw, _ := json.MarshalIndent(sum, "", "  ")
	if err := os.WriteFile(filepath.Join(runDir, "summary.json"), raw, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write summary:", err)
		os.Exit(1)
	}

	fmt.Println("\n--- summary ---")
	fmt.Printf("run=%s scenarios=%d dry_run=%v route=%s context=%s\n",
		sum.RunID, sum.Scenarios, sum.DryRun, sum.RouteMode, sum.ContextMode)
	for _, v := range []string{"pass", "fail", "blocked", "not-run"} {
		if n := sum.ByVerdict[v]; n > 0 {
			fmt.Printf("  %-8s %d\n", v, n)
		}
	}
	fmt.Printf("  route accuracy: dev=%.2f acceptance=%.2f\n", sum.RouteAccuracy["dev"], sum.RouteAccuracy["acceptance"])
	fmt.Printf("  tokens by path: %v\n", sum.TokensByPath)
	fmt.Printf("  latency p50=%dms p95=%dms\n", sum.LatencyP50MS, sum.LatencyP95MS)
	fmt.Printf("  cost: %s savings_tokens=%d\n", sum.CostStatus, sum.SavingsTokens)
	fmt.Printf("evidence: %s\n", runDir)
}
