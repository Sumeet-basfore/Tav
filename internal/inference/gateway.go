// Package inference is the gateway between Tav and existing inference servers
// (TAV-03). Two independent adapters implement Gateway; provider behavior is
// never assumed equal (spec §3.3, amendment A6).
package inference

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Usage carries reported token counts. Reported=false means the provider did
// not supply usage; callers must persist that explicitly (amendment A7) and
// must never derive savings from it.
type Usage struct {
	Reported  bool
	TokensIn  int
	TokensOut int
}

type Request struct {
	System    string
	Prompt    string
	MaxTokens int
}

type Response struct {
	Text  string
	Usage Usage
}

// Gateway generates one completion. Implementations must honor ctx for
// cancellation and timeouts (deadlines come from ctx only, amendment A8) and
// must identify the failing adapter in errors.
type Gateway interface {
	Generate(ctx context.Context, req Request) (Response, error)
}

// ErrProvider marks a non-2xx or malformed provider response.
var ErrProvider = errors.New("provider error")

// ProviderError identifies which adapter failed and why.
type ProviderError struct {
	Adapter string
	Status  int
	Detail  string
}

func (e *ProviderError) Error() string {
	if e.Status > 0 {
		return fmt.Sprintf("%s: status %d: %s", e.Adapter, e.Status, e.Detail)
	}
	return fmt.Sprintf("%s: %s", e.Adapter, e.Detail)
}

func (e *ProviderError) Unwrap() error { return ErrProvider }

// readAll caps provider response bodies at 1 MiB.
func readAll(resp *http.Response) ([]byte, error) {
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}
