package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// OllamaAdapter speaks Ollama's native /api/chat endpoint. It sets think:false
// because hybrid-reasoning models otherwise exhaust the token budget on
// reasoning and return empty content (observed in M0, journal entry 009).
type OllamaAdapter struct {
	BaseURL string
	Model   string
	Client  *http.Client // no client-level timeout: ctx governs deadlines
}

type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Think    bool            `json:"think"`
	Options  ollamaOptions   `json:"options"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature"`
	NumPredict  int     `json:"num_predict"`
}

type ollamaResponse struct {
	Message ollamaMessage `json:"message"`
	// Pointer fields: absent counts mean usage was not reported (A7).
	PromptEvalCount *int `json:"prompt_eval_count"`
	EvalCount       *int `json:"eval_count"`
	Done            bool `json:"done"`
}

func (a *OllamaAdapter) Generate(ctx context.Context, req Request) (Response, error) {
	msgs := []ollamaMessage{}
	if req.System != "" {
		msgs = append(msgs, ollamaMessage{Role: "system", Content: req.System})
	}
	msgs = append(msgs, ollamaMessage{Role: "user", Content: req.Prompt})
	body, err := json.Marshal(ollamaRequest{
		Model:    a.Model,
		Messages: msgs,
		Stream:   false,
		Think:    false,
		Options:  ollamaOptions{Temperature: 0, NumPredict: req.MaxTokens},
	})
	if err != nil {
		return Response{}, &ProviderError{Adapter: "ollama", Detail: err.Error()}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(a.BaseURL, "/")+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return Response{}, &ProviderError{Adapter: "ollama", Detail: err.Error()}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := a.client().Do(httpReq)
	if err != nil {
		// Wrap (not replace) so context deadline/cancellation stay detectable.
		return Response{}, fmt.Errorf("ollama: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := readAll(resp)
	if err != nil {
		return Response{}, &ProviderError{Adapter: "ollama", Detail: err.Error()}
	}
	if resp.StatusCode != http.StatusOK {
		return Response{}, &ProviderError{Adapter: "ollama", Status: resp.StatusCode,
			Detail: truncate(string(raw), 200)}
	}
	var or ollamaResponse
	if err := json.Unmarshal(raw, &or); err != nil {
		return Response{}, &ProviderError{Adapter: "ollama", Detail: "decode: " + err.Error()}
	}
	if !or.Done {
		return Response{}, &ProviderError{Adapter: "ollama", Detail: "incomplete response (done=false)"}
	}
	out := Response{Text: or.Message.Content}
	if or.PromptEvalCount != nil && or.EvalCount != nil {
		out.Usage = Usage{Reported: true, TokensIn: *or.PromptEvalCount, TokensOut: *or.EvalCount}
	}
	return out, nil
}

func (a *OllamaAdapter) client() *http.Client {
	if a.Client != nil {
		return a.Client
	}
	return &http.Client{}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

var _ Gateway = (*OllamaAdapter)(nil)
