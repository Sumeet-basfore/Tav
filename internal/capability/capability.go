// Package capability registers Tav's three initial production capabilities
// (amendment A2) and executes them under the caller's context.
package capability

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"tav/internal/inference"
	"tav/internal/permission"
)

// MaxSearchMatches caps files.search output (spec §3.5).
const MaxSearchMatches = 200

// Input carries capability arguments resolved by the CLI before execution.
type Input struct {
	Text    string   // text.summarize, text.extract
	Fields  []string // text.extract
	Pattern string   // files.search (regex)
	SubPath string   // files.search scope, workspace-relative
}

// Result is a capability outcome. UsedGateway=false means no inference call
// happened (files.search) → telemetry records usage_source='not_applicable'.
type Result struct {
	Output      string
	Usage       inference.Usage
	UsedGateway bool
}

// Handler executes one capability.
type Handler func(ctx context.Context, gw inference.Gateway, in Input) (Result, error)

// Registry is the bounded set of capabilities routing may choose from (A4).
type Registry struct {
	ws       permission.Workspace
	order    []string
	handlers map[string]Handler
}

func NewRegistry(ws permission.Workspace) *Registry {
	r := &Registry{ws: ws, handlers: map[string]Handler{}}
	r.register("text.summarize", summarize)
	r.register("text.extract", extract)
	r.register("files.search", r.search)
	return r
}

func (r *Registry) register(name string, h Handler) {
	r.order = append(r.order, name)
	r.handlers[name] = h
}

// Names returns the registered capability names in registration order.
func (r *Registry) Names() []string {
	out := append([]string(nil), r.order...)
	sort.Strings(out)
	return out
}

func (r *Registry) Get(name string) (Handler, bool) {
	h, ok := r.handlers[name]
	return h, ok
}

// maxCompletionTokens bounds structured and summary outputs. Known A6
// divergence: the OpenAI-compatible dialect cannot disable thinking on
// hybrid-reasoning models, and a bounded budget truncates reasoning before
// any content is produced (observed at both 512 and 1024 tokens against this
// server) — such calls surface as verify_failed, never as false success. The
// bound gives non-reasoning providers and the native think:false path ample
// headroom for structured output.
const maxCompletionTokens = 1024

const summarizePrompt = "Summarize the following text concisely. " +
	"Reply with the summary only, no preamble."

func summarize(ctx context.Context, gw inference.Gateway, in Input) (Result, error) {
	if strings.TrimSpace(in.Text) == "" {
		return Result{}, fmt.Errorf("text.summarize: empty input")
	}
	resp, err := gw.Generate(ctx, inference.Request{
		Prompt:    summarizePrompt + "\n\n" + in.Text,
		MaxTokens: maxCompletionTokens,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Output: resp.Text, Usage: resp.Usage, UsedGateway: true}, nil
}

func extract(ctx context.Context, gw inference.Gateway, in Input) (Result, error) {
	if strings.TrimSpace(in.Text) == "" {
		return Result{}, fmt.Errorf("text.extract: empty input")
	}
	if len(in.Fields) == 0 {
		return Result{}, fmt.Errorf("text.extract: no fields requested")
	}
	prompt := fmt.Sprintf("Extract the requested fields from the text below.\n"+
		"Reply with ONLY one JSON object whose keys are exactly: %s.\n"+
		"No markdown, no commentary.\n\nText:\n%s",
		strings.Join(in.Fields, ", "), in.Text)
	resp, err := gw.Generate(ctx, inference.Request{Prompt: prompt, MaxTokens: maxCompletionTokens})
	if err != nil {
		return Result{}, err
	}
	return Result{Output: resp.Text, Usage: resp.Usage, UsedGateway: true}, nil
}

// errMatchCap stops the walk once the output cap is reached.
var errMatchCap = fmt.Errorf("search: match cap reached")

// search walks the workspace read-only, skipping symlinks and binaries, and
// returns path:line:text matches (capped). It performs no inference call.
func (r *Registry) search(ctx context.Context, _ inference.Gateway, in Input) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err // canceled before any work (A8)
	}
	if in.Pattern == "" {
		return Result{}, fmt.Errorf("files.search: empty pattern")
	}
	re, err := regexp.Compile(in.Pattern)
	if err != nil {
		return Result{}, fmt.Errorf("files.search: invalid pattern: %w", err)
	}
	sub := in.SubPath
	if sub == "" {
		sub = "."
	}
	var matches []string
	walkErr := r.ws.WalkFiles(sub, func(rel string, d fs.DirEntry) error {
		if err := ctx.Err(); err != nil {
			return err // cancellation (A8)
		}
		data, err := r.ws.ReadFile(rel) // bounded by MaxInputBytes (A8)
		if err != nil {
			return nil // unreadable file: skip, do not fail the search
		}
		if strings.ContainsRune(data, 0) {
			return nil // binary: skip
		}
		for i, line := range strings.Split(data, "\n") {
			if re.MatchString(line) {
				line = strings.TrimRight(line, "\r")
				if len(line) > 300 {
					line = line[:300] + "…"
				}
				matches = append(matches, fmt.Sprintf("%s:%d:%s", rel, i+1, line))
				if len(matches) >= MaxSearchMatches {
					return errMatchCap
				}
			}
		}
		return nil
	})
	if walkErr != nil && walkErr != errMatchCap {
		return Result{}, walkErr
	}
	return Result{Output: strings.Join(matches, "\n"), UsedGateway: false}, nil
}
