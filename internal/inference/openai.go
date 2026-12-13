package inference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// OpenAIAdapter speaks the de-facto OpenAI-compatible /chat/completions
// dialect. Its usage semantics differ from Ollama's: counts live in an
// optional `usage` object that some servers omit entirely — that omission is
// reported as Usage.Reported=false, never as zero (amendment A7).
type OpenAIAdapter struct {
	BaseURL string
	Model   string
	APIKey  string // optional; many local servers ignore it
	Client  *http.Client
}

type openaiRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type openaiResponse struct {
	Choices []struct {
		Message openaiMessage `json:"message"`
	} `json:"choices"`
	Usage *openaiUsage `json:"usage"` // absent → usage unavailable
}

func (a *OpenAIAdapter) Generate(ctx context.Context, req Request) (Response, error) {
	msgs := []openaiMessage{}
	if req.System != "" {
		msgs = append(msgs, openaiMessage{Role: "system", Content: req.System})
	}
	msgs = append(msgs, openaiMessage{Role: "user", Content: req.Prompt})
	body, err := json.Marshal(openaiRequest{
		Model:       a.Model,
		Messages:    msgs,
		Temperature: 0,
		MaxTokens:   req.MaxTokens,
	})
	if err != nil {
		return Response{}, &ProviderError{Adapter: "openai", Detail: err.Error()}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(a.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Response{}, &ProviderError{Adapter: "openai", Detail: err.Error()}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if a.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+a.APIKey)
	}
	resp, err := a.client().Do(httpReq)
	if err != nil {
		// Wrap (not replace) so context deadline/cancellation stay detectable.
		return Response{}, fmt.Errorf("openai: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := readAll(resp)
	if err != nil {
		return Response{}, &ProviderError{Adapter: "openai", Detail: err.Error()}
	}
	if resp.StatusCode != http.StatusOK {
		return Response{}, &ProviderError{Adapter: "openai", Status: resp.StatusCode,
			Detail: truncate(string(raw), 200)}
	}
	var or openaiResponse
	if err := json.Unmarshal(raw, &or); err != nil {
		return Response{}, &ProviderError{Adapter: "openai", Detail: "decode: " + err.Error()}
	}
	if len(or.Choices) == 0 {
		return Response{}, &ProviderError{Adapter: "openai", Detail: "no choices in response"}
	}
	out := Response{Text: or.Choices[0].Message.Content}
	if or.Usage != nil {
		out.Usage = Usage{Reported: true, TokensIn: or.Usage.PromptTokens, TokensOut: or.Usage.CompletionTokens}
	}
	return out, nil
}

func (a *OpenAIAdapter) client() *http.Client {
	if a.Client != nil {
		return a.Client
	}
	return &http.Client{}
}

var _ Gateway = (*OpenAIAdapter)(nil)
