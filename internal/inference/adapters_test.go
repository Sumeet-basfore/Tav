package inference

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Ollama dialect: done flag + eval counts (M0-observed native API).
const ollamaBody = `{"message":{"content":"OK."},"prompt_eval_count":13,"eval_count":3,"done":true}`

// OpenAI dialect: choices + usage object.
const openaiBody = `{"choices":[{"message":{"content":"OK"}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`

// OpenAI without usage: some compatible servers omit it entirely.
const openaiNoUsage = `{"choices":[{"message":{"content":"OK"}}]}`

func TestOllamaAdapterReportsUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("path = %s, want /api/chat", r.URL.Path)
		}
		if !strings.Contains(readBody(r), `"think":false`) {
			t.Error("native request must disable thinking")
		}
		w.Write([]byte(ollamaBody))
	}))
	defer srv.Close()

	a := &OllamaAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}
	resp, err := a.Generate(context.Background(), Request{Prompt: "hi", MaxTokens: 64})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "OK." || !resp.Usage.Reported || resp.Usage.TokensIn != 13 || resp.Usage.TokensOut != 3 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestOllamaAdapterMissingCountsMeansUnreported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"message":{"content":"x"},"done":true}`))
	}))
	defer srv.Close()

	a := &OllamaAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}
	resp, err := a.Generate(context.Background(), Request{Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage.Reported {
		t.Fatal("missing counts must not be reported as usage")
	}
}

func TestOpenAIAdapterReportsUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %s, want /chat/completions", r.URL.Path)
		}
		w.Write([]byte(openaiBody))
	}))
	defer srv.Close()

	a := &OpenAIAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}
	resp, err := a.Generate(context.Background(), Request{Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "OK" || !resp.Usage.Reported || resp.Usage.TokensIn != 10 || resp.Usage.TokensOut != 5 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// A6: provider dialects differ — absent `usage` is unavailable, not zero.
func TestOpenAIAdapterAbsentUsageIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(openaiNoUsage))
	}))
	defer srv.Close()

	a := &OpenAIAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}
	resp, err := a.Generate(context.Background(), Request{Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage.Reported || resp.Usage.TokensIn != 0 {
		t.Fatalf("absent usage must be unreported, got %+v", resp.Usage)
	}
}

func TestAdaptersMapErrorStatusPerProvider(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("busy"))
	}))
	defer srv.Close()

	for _, tc := range []struct {
		name string
		gen  func() (Response, error)
	}{
		{"ollama", func() (Response, error) {
			return (&OllamaAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}).Generate(context.Background(), Request{Prompt: "x"})
		}},
		{"openai", func() (Response, error) {
			return (&OpenAIAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}).Generate(context.Background(), Request{Prompt: "x"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.gen()
			if !errors.Is(err, ErrProvider) {
				t.Fatalf("expected ErrProvider, got %v", err)
			}
			var pe *ProviderError
			if !errors.As(err, &pe) || pe.Adapter != tc.name || pe.Status != 503 {
				t.Fatalf("wrong ProviderError: %v", err)
			}
		})
	}
}

// A8: deadlines come from ctx only; a canceled ctx must abort the call.
func TestAdaptersHonorContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte(ollamaBody))
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := (&OllamaAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}).Generate(ctx, Request{Prompt: "x"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	_, err = (&OpenAIAdapter{BaseURL: srv.URL, Model: "m", Client: srv.Client()}).Generate(ctx, Request{Prompt: "x"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

func readBody(r *http.Request) string {
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return b.String()
}
