// Command tav is Tav's CLI-only production binary (spec §3.1, amendment A1).
//
// Exit codes: 0 ok · 2 config/usage error · 3 escalated (control returned to
// the caller, TAV-10) · 4 execution/verification error.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"tav/internal/capability"
	"tav/internal/config"
	"tav/internal/contextopt"
	"tav/internal/inference"
	"tav/internal/permission"
	"tav/internal/profiles"
	"tav/internal/router"
	"tav/internal/telemetry"
	"tav/internal/verify"
)

const (
	exitOK        = 0
	exitUsage     = 2
	exitEscalated = 3
	exitError     = 4
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// common holds the shared CLI flags and their config-override semantics.
type common struct {
	fs         *flag.FlagSet
	configPath string
	adapter    string
	baseURL    string
	model      string
	workspace  string
	telemetry  string
	cache      string
	timeout    int
}

func newCommon(name string, stderr io.Writer) *common {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	c := &common{fs: fs}
	fs.StringVar(&c.configPath, "config", "", "JSON config file (optional)")
	fs.StringVar(&c.adapter, "adapter", "", `override adapter ("ollama"|"openai")`)
	fs.StringVar(&c.baseURL, "base-url", "", "override inference base URL")
	fs.StringVar(&c.model, "model", "", "override model name")
	fs.StringVar(&c.workspace, "workspace", "", "override workspace root")
	fs.StringVar(&c.telemetry, "telemetry", "", "override telemetry db path")
	fs.StringVar(&c.cache, "cache", "", "override context cache db path")
	fs.IntVar(&c.timeout, "timeout", 0, "override timeout seconds")
	return c
}

// load builds the effective config: file/defaults, then flags that were set.
func (c *common) load() (config.Config, error) {
	cfg, err := config.Load(c.configPath)
	if err != nil {
		return cfg, err
	}
	set := map[string]bool{}
	c.fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["adapter"] {
		cfg.Adapter = c.adapter
	}
	if set["base-url"] {
		cfg.BaseURL = c.baseURL
	}
	if set["model"] {
		cfg.Model = c.model
	}
	if set["workspace"] {
		cfg.WorkspaceRoot = c.workspace
	}
	if set["telemetry"] {
		cfg.TelemetryPath = c.telemetry
	}
	if set["cache"] {
		cfg.CachePath = c.cache
	}
	if set["timeout"] {
		cfg.TimeoutSeconds = c.timeout
	}
	return cfg, cfg.Validate()
}

func newGateway(cfg config.Config) inference.Gateway {
	if cfg.Adapter == "openai" {
		return &inference.OpenAIAdapter{
			BaseURL: cfg.BaseURL,
			Model:   cfg.Model,
			APIKey:  os.Getenv("TAV_API_KEY"),
		}
	}
	return &inference.OllamaAdapter{BaseURL: cfg.BaseURL, Model: cfg.Model}
}

// gatewayFactory is swapped in tests so verification-failure status recording
// can be proven end-to-end without a live model (V-1 regression).
var gatewayFactory = newGateway

// payloadFlags are shared by run and ask (routing decides the capability; the
// payload stays explicit).
type payloadFlags struct {
	input     *string
	inputFile *string
	fields    *string
	pattern   *string
	subpath   *string
}

func addPayload(fs *flag.FlagSet) payloadFlags {
	return payloadFlags{
		input:     fs.String("input", "", "inline input text"),
		inputFile: fs.String("input-file", "", "workspace-relative input file"),
		fields:    fs.String("fields", "", "comma-separated fields (text.extract)"),
		pattern:   fs.String("pattern", "", "regex pattern (files.search)"),
		subpath:   fs.String("path", "", "workspace-relative scope (files.search)"),
	}
}

// buildInput resolves payload flags into a capability Input. Returns a message
// and exit code when the payload is invalid (usage) or unreadable (error).
func buildInput(capName string, p payloadFlags, ws permission.Workspace) (capability.Input, int, string) {
	var in capability.Input
	switch capName {
	case "text.summarize", "text.extract":
		switch {
		case *p.input != "" && *p.inputFile != "":
			return in, exitUsage, "supply either -input or -input-file, not both"
		case *p.inputFile != "":
			text, err := ws.ReadFile(*p.inputFile)
			if err != nil {
				return in, exitError, err.Error()
			}
			in.Text = text
		case *p.input != "":
			in.Text = *p.input
		default:
			return in, exitUsage, capName + " requires -input or -input-file"
		}
		if capName == "text.extract" {
			for _, f := range strings.Split(*p.fields, ",") {
				if f = strings.TrimSpace(f); f != "" {
					in.Fields = append(in.Fields, f)
				}
			}
			if len(in.Fields) == 0 {
				return in, exitUsage, "text.extract requires -fields a,b,c"
			}
		}
	case "files.search":
		if *p.pattern == "" {
			return in, exitUsage, "files.search requires -pattern"
		}
		if _, err := regexp.Compile(*p.pattern); err != nil {
			return in, exitUsage, "files.search: invalid pattern: " + err.Error()
		}
		in.Pattern = *p.pattern
		in.SubPath = *p.subpath
	}
	return in, exitOK, ""
}

type usageOut struct {
	Source    string `json:"source"` // reported | unavailable | not_applicable
	TokensIn  *int   `json:"tokens_in"`
	TokensOut *int   `json:"tokens_out"`
}

type output struct {
	Capability string    `json:"capability,omitempty"`
	Mode       string    `json:"mode"` // explicit | nl
	Status     string    `json:"status"`
	Output     string    `json:"output,omitempty"`
	Escalated  bool      `json:"escalated,omitempty"`
	Reason     string    `json:"reason,omitempty"`
	Usage      usageOut  `json:"usage"`
	LatencyMS  int64     `json:"latency_ms"`
}

func usageSource(res capability.Result) string {
	switch {
	case !res.UsedGateway:
		return "not_applicable"
	case res.Usage.Reported:
		return "reported"
	default:
		return "unavailable"
	}
}

func statusFor(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "error"
	}
}

// runCtx builds the cancellation + timeout context (amendment A8).
func runCtx(timeout time.Duration) (context.Context, context.CancelFunc) {
	base, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithTimeout(base, timeout)
	return ctx, func() { cancel(); stop() }
}

// execute runs one capability, verifies output, records telemetry and emits
// the JSON result. The store must already be open.
func execute(cfg config.Config, reg *capability.Registry, gw inference.Gateway,
	mode, capName string, in capability.Input, store *telemetry.Store,
	stdout, stderr io.Writer) int {

	h, ok := reg.Get(capName)
	if !ok { // unreachable: routing guarantees registration
		fmt.Fprintln(stderr, "internal: capability not registered:", capName)
		return exitError
	}
	ctx, cancel := runCtx(cfg.Timeout())
	defer cancel()

	start := time.Now()
	res, err := h(ctx, gw, in)
	lat := time.Since(start).Milliseconds()

	status, code := "ok", exitOK
	if err != nil {
		status, code = statusFor(err), exitError
	} else if verr := verify.Check(capName, in, res.Output); verr != nil {
		status, code, err = "verify_failed", exitError, verr
	}

	src := usageSource(res)
	rec := telemetry.Record{
		Capability:  capName,
		Mode:        mode,
		Adapter:     cfg.Adapter,
		Model:       cfg.Model,
		Status:      status,
		UsageSource: src,
		LatencyMS:   lat,
	}
	if !res.UsedGateway {
		rec.Adapter, rec.Model = "none", ""
	}
	if src == "reported" {
		rec.TokensIn, rec.TokensOut = &res.Usage.TokensIn, &res.Usage.TokensOut
	}
	if err != nil {
		rec.Error = err.Error()
	}
	if ierr := store.Insert(rec); ierr != nil {
		fmt.Fprintln(stderr, ierr)
		if code == exitOK {
			code = exitError
		}
	}

	out := output{
		Capability: capName,
		Mode:       mode,
		Status:     status,
		Output:     res.Output,
		Usage:      usageOut{Source: src, TokensIn: rec.TokensIn, TokensOut: rec.TokensOut},
		LatencyMS:  lat,
	}
	_ = json.NewEncoder(stdout).Encode(out)
	return code
}

func cmdCapabilities(stdout io.Writer) int {
	reg := capability.NewRegistry(permission.Workspace{})
	_ = json.NewEncoder(stdout).Encode(map[string]any{"capabilities": reg.Names()})
	return exitOK
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	c := newCommon("run", stderr)
	p := addPayload(c.fs)
	// Two-pass parsing: Go's flag stops at the first positional, so the
	// capability comes first (`tav run <capability> [flags]`) and any flags
	// after it are parsed in a second pass.
	if err := c.fs.Parse(args); err != nil {
		return exitUsage
	}
	if c.fs.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: tav run <capability> [flags]")
		return exitUsage
	}
	capName := c.fs.Arg(0)
	if err := c.fs.Parse(c.fs.Args()[1:]); err != nil {
		return exitUsage
	}
	if c.fs.NArg() > 0 {
		fmt.Fprintln(stderr, "unexpected arguments: "+strings.Join(c.fs.Args(), " "))
		return exitUsage
	}

	cfg, err := c.load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	ws, err := permission.New(cfg.WorkspaceRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	reg := capability.NewRegistry(ws)
	dec, err := router.RouteExplicit(capName, reg.Names())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	in, code, msg := buildInput(dec.Capability, p, ws)
	if code != exitOK {
		fmt.Fprintln(stderr, msg)
		return code
	}
	store, err := telemetry.Open(cfg.TelemetryPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	defer store.Close()
	return execute(cfg, reg, gatewayFactory(cfg), "explicit", dec.Capability, in, store, stdout, stderr)
}

func cmdAsk(args []string, stdout, stderr io.Writer) int {
	c := newCommon("ask", stderr)
	p := addPayload(c.fs)
	// Two-pass parsing (same as run): the task is the first positional and
	// must be a single quoted argument; flags follow it.
	if err := c.fs.Parse(args); err != nil {
		return exitUsage
	}
	if c.fs.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: tav ask \"<task>\" [flags]")
		return exitUsage
	}
	task := strings.TrimSpace(c.fs.Arg(0))
	if err := c.fs.Parse(c.fs.Args()[1:]); err != nil {
		return exitUsage
	}
	if c.fs.NArg() > 0 {
		fmt.Fprintln(stderr, "quote the task as a single argument: tav ask \"...\" [flags]")
		return exitUsage
	}
	if task == "" {
		fmt.Fprintln(stderr, "usage: tav ask \"<task>\" [flags]")
		return exitUsage
	}
	cfg, err := c.load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	ws, err := permission.New(cfg.WorkspaceRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	reg := capability.NewRegistry(ws)
	dec := router.RouteNL(task, reg.Names())

	store, err := telemetry.Open(cfg.TelemetryPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	defer store.Close()

	if dec.Escalated {
		// TAV-10: return control to the caller; nothing is executed.
		rec := telemetry.Record{
			Capability: "none", Mode: "nl", Adapter: "none",
			Status: "escalated", UsageSource: "not_applicable", LatencyMS: 0,
			Error: dec.Reason,
		}
		if ierr := store.Insert(rec); ierr != nil {
			fmt.Fprintln(stderr, ierr)
			return exitError
		}
		_ = json.NewEncoder(stdout).Encode(output{
			Mode: "nl", Status: "escalated", Escalated: true, Reason: dec.Reason,
			Usage: usageOut{Source: "not_applicable"},
		})
		return exitEscalated
	}

	in, code, msg := buildInput(dec.Capability, p, ws)
	if code != exitOK {
		fmt.Fprintln(stderr, msg)
		return code
	}
	return execute(cfg, reg, gatewayFactory(cfg), "nl", dec.Capability, in, store, stdout, stderr)
}

func cmdTelemetry(args []string, stdout, stderr io.Writer) int {
	c := newCommon("telemetry", stderr)
	n := c.fs.Int("n", 20, "number of records to return")
	if err := c.fs.Parse(args); err != nil {
		return exitUsage
	}
	cfg, err := c.load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	store, err := telemetry.Open(cfg.TelemetryPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	defer store.Close()
	recs, err := store.Last(*n)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	if recs == nil {
		recs = []telemetry.Record{}
	}
	_ = json.NewEncoder(stdout).Encode(map[string]any{"records": recs})
	return exitOK
}

// optimizeResult wraps the pipeline result with its CLI envelope.
type optimizeResult struct {
	Capability string             `json:"capability"`
	Mode       string             `json:"mode"`
	Status     string             `json:"status"` // ok | fallback | error-ish
	Result     contextopt.Result  `json:"result"`
	Usage      usageOut           `json:"usage"`
	LatencyMS  int64              `json:"latency_ms"`
}

func cmdOptimize(args []string, stdout, stderr io.Writer) int {
	c := newCommon("optimize", stderr)
	p := addPayload(c.fs)
	query := c.fs.String("query", "", "retrieval query (lexical narrowing)")
	budget := c.fs.Int("budget", 0, "target budget in estimated tokens (0 = default)")
	profileID := c.fs.String("profile", "", "capability profile id (default from config)")
	profilesPath := c.fs.String("profiles", "configs/profiles.json", "capability profiles JSON")
	if err := c.fs.Parse(args); err != nil {
		return exitUsage
	}
	if c.fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: tav optimize [flags]")
		return exitUsage
	}
	cfg, err := c.load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	ws, err := permission.New(cfg.WorkspaceRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	// payload: exactly one of -input / -input-file
	var raw, sourceRef, sourceMTime string
	switch {
	case *p.input != "" && *p.inputFile != "":
		fmt.Fprintln(stderr, "supply either -input or -input-file, not both")
		return exitUsage
	case *p.inputFile != "":
		text, err := ws.ReadFile(*p.inputFile)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitError
		}
		raw, sourceRef = text, *p.inputFile
		if st, err := os.Stat(*p.inputFile); err == nil {
			sourceMTime = contextopt.FormatMTime(st.ModTime())
		}
	case *p.input != "":
		raw = *p.input
	default:
		fmt.Fprintln(stderr, "optimize requires -input or -input-file")
		return exitUsage
	}
	set, err := profiles.Load(*profilesPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	pid := *profileID
	if pid == "" {
		pid = cfg.DefaultProfile
	}
	cache, err := contextopt.OpenCache(cfg.CachePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	defer cache.Close()

	pl, err := contextopt.NewPipeline(contextopt.Options{
		Workspace:     ws.Root,
		SourceRef:     sourceRef,
		SourceMTime:   sourceMTime,
		BudgetTokens:  *budget,
		ProfileID:     pid,
		Profiles:      set,
		Adapter:       cfg.Adapter,
		Model:         cfg.Model,
		Cache:         cache,
		GatewayFactory: func(p profiles.Profile) inference.Gateway {
			return gatewayFactory(gatewayConfigForProfile(cfg, p))
		},
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	ctx, cancel := runCtx(cfg.Timeout())
	defer cancel()
	start := time.Now()
	res, err := pl.Run(ctx, raw, *query)
	lat := time.Since(start).Milliseconds()
	status, code := "ok", exitOK
	if err != nil {
		status, code = statusFor(err), exitError
	} else if res.Fallback != "" {
		status = "fallback" // delivered uncompressed; reason recorded, never hidden
	}
	rec := telemetry.Record{
		Capability: "context.optimize", Mode: "explicit", Adapter: "none",
		Status: status, UsageSource: "not_applicable", LatencyMS: lat,
	}
	if res.TokensBasis == "server" {
		rec.Adapter, rec.Model = cfg.Adapter, cfg.Model
		rec.UsageSource = "reported"
		rec.TokensIn, rec.TokensOut = &res.TokensIn, &res.TokensOut
	}
	if res.Rejected != "" {
		rec.Error = "rejected: " + res.Rejected
	} else if res.Fallback != "" {
		rec.Error = "fallback: " + res.Fallback
	} else if err != nil {
		rec.Error = err.Error()
	}
	store, terr := telemetry.Open(cfg.TelemetryPath)
	if terr != nil {
		fmt.Fprintln(stderr, terr)
		return exitError
	}
	defer store.Close()
	if ierr := store.Insert(rec); ierr != nil {
		fmt.Fprintln(stderr, ierr)
		if code == exitOK {
			code = exitError
		}
	}
	_ = json.NewEncoder(stdout).Encode(optimizeResult{
		Capability: "context.optimize", Mode: "explicit", Status: status,
		Result: res,
		Usage: usageOut{Source: rec.UsageSource, TokensIn: rec.TokensIn, TokensOut: rec.TokensOut},
		LatencyMS: lat,
	})
	return code
}

// gatewayConfigForProfile adapts the base config to the RESOLVED profile's
// adapter/model (N1 policy: the profile decides; the OpenAI dialect needs the
// /v1 suffix, added only when absent).
func gatewayConfigForProfile(cfg config.Config, p profiles.Profile) config.Config {
	pc := cfg
	pc.Adapter = p.Adapter
	pc.Model = p.Model
	if p.Adapter == "openai" {
		base := strings.TrimRight(pc.BaseURL, "/")
		if !strings.HasSuffix(base, "/v1") {
			pc.BaseURL = base + "/v1"
		}
	}
	return pc
}

func cmdCachePurge(args []string, stdout, stderr io.Writer) int {
	c := newCommon("cache", stderr)
	// Two-pass parsing: `tav cache purge [flags]` — "purge" is the first
	// positional, flags follow (Go's flag stops at positionals).
	if err := c.fs.Parse(args); err != nil {
		return exitUsage
	}
	if c.fs.NArg() == 0 || c.fs.Arg(0) != "purge" {
		fmt.Fprintln(stderr, "usage: tav cache purge [flags]")
		return exitUsage
	}
	if err := c.fs.Parse(c.fs.Args()[1:]); err != nil {
		return exitUsage
	}
	if c.fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: tav cache purge [flags]")
		return exitUsage
	}
	cfg, err := c.load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	ws, err := permission.New(cfg.WorkspaceRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	cache, err := contextopt.OpenCache(cfg.CachePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	defer cache.Close()
	n, err := cache.Purge(ws.Root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitError
	}
	_ = json.NewEncoder(stdout).Encode(map[string]any{
		"action": "cache.purge", "workspace": ws.Root, "purged": n,
	})
	return exitOK
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: tav <capabilities|run|ask|optimize|cache|telemetry> [flags]")
		return exitUsage
	}
	switch args[0] {
	case "capabilities":
		return cmdCapabilities(stdout)
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "ask":
		return cmdAsk(args[1:], stdout, stderr)
	case "optimize":
		return cmdOptimize(args[1:], stdout, stderr)
	case "cache":
		return cmdCachePurge(args[1:], stdout, stderr)
	case "telemetry":
		return cmdTelemetry(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return exitUsage
	}
}
