// Package profiles loads and enforces model/provider capability profiles
// (M2 spec §8), including the founder-adopted N1 compatibility policy:
// mitigation excludes a configuration from compression; it is never a
// verified provider-side resolution, and user selections are never silently
// rerouted.
package profiles

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Profile struct {
	ID                 string `json:"id"`
	Adapter            string `json:"adapter"` // ollama | openai
	Model              string `json:"model"`
	Dialect            string `json:"dialect"`
	ThinkControl       string `json:"think_control"`     // native | none
	UsageReporting     string `json:"usage_reporting"`   // full | partial | none
	MaxContextTokens   int    `json:"max_context_tokens"`
	StructuredOutput   bool   `json:"structured_output"`
	CompressionAllowed bool   `json:"compression_allowed"`
	N1Status           string `json:"n1_status"` // none | mitigated
	Verified           bool   `json:"verified"`
	Notes              string `json:"notes"`
}

type Set struct {
	path    string
	list    []Profile
	byID    map[string]Profile
}

// ErrRejected names a configuration the pipeline must refuse. It never
// carries an implicit alternative: the caller's selection stays rejected.
type ErrRejected struct {
	ProfileID string
	Reason    string
}

func (e *ErrRejected) Error() string {
	return fmt.Sprintf("profile %q rejected for compression: %s", e.ProfileID, e.Reason)
}

// Load reads and validates a profile file. Validation enforces dialect
// consistency and the N1 policy: a profile marked n1_status=mitigated must
// not be compression-allowed (mitigation = exclusion, not resolution).
func Load(path string) (Set, error) {
	s := Set{path: path, byID: map[string]Profile{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return s, fmt.Errorf("profiles: read %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &s.list); err != nil {
		return s, fmt.Errorf("profiles: parse %s: %w", path, err)
	}
	if len(s.list) == 0 {
		return s, fmt.Errorf("profiles: %s defines no profiles", path)
	}
	for _, p := range s.list {
		if err := p.validate(); err != nil {
			return s, fmt.Errorf("profiles: %w", err)
		}
		if _, dup := s.byID[p.ID]; dup {
			return s, fmt.Errorf("profiles: duplicate id %q", p.ID)
		}
		s.byID[p.ID] = p
	}
	return s, nil
}

func (p Profile) validate() error {
	switch p.Adapter {
	case "ollama", "openai":
	default:
		return fmt.Errorf("profile %q: adapter %q must be ollama or openai", p.ID, p.Adapter)
	}
	switch p.ThinkControl {
	case "native", "none":
	default:
		return fmt.Errorf("profile %q: think_control %q must be native or none", p.ID, p.ThinkControl)
	}
	switch p.N1Status {
	case "none", "mitigated":
	default:
		return fmt.Errorf("profile %q: n1_status %q must be none or mitigated", p.ID, p.N1Status)
	}
	if p.Adapter == "openai" && p.ThinkControl == "native" {
		return fmt.Errorf("profile %q: openai dialect cannot claim native think control", p.ID)
	}
	if p.N1Status == "mitigated" && p.CompressionAllowed {
		return fmt.Errorf("profile %q: N1-mitigated profiles must not be compression-allowed "+
			"(mitigation is exclusion, not a verified resolution)", p.ID)
	}
	if p.Model == "" || p.ID == "" {
		return fmt.Errorf("profile %q: id and model are required", p.ID)
	}
	return nil
}

// ForCompression resolves a profile for compression duty. Any reason to
// refuse — unknown id, policy exclusion, unverified — returns ErrRejected so
// the pipeline can fall back loudly instead of rerouting (N1 policy).
func (s Set) ForCompression(id string) (Profile, error) {
	p, ok := s.byID[id]
	if !ok {
		return Profile{}, &ErrRejected{ProfileID: id, Reason: "unknown profile"}
	}
	if !p.CompressionAllowed {
		return Profile{}, &ErrRejected{ProfileID: id,
			Reason: "compression not allowed (capability profile / N1 policy)"}
	}
	if !p.Verified {
		return Profile{}, &ErrRejected{ProfileID: id, Reason: "profile not verified"}
	}
	return p, nil
}

// Get returns a profile by id without policy filtering (for reporting the
// user's actual selection alongside a rejection).
func (s Set) Get(id string) (Profile, bool) {
	p, ok := s.byID[id]
	return p, ok
}

// IDs lists profile ids in file order.
func (s Set) IDs() []string {
	out := make([]string, 0, len(s.list))
	for _, p := range s.list {
		out = append(out, p.ID)
	}
	return out
}

// String renders a one-line summary for reports.
func (p Profile) String() string {
	return strings.Join([]string{p.ID, p.Adapter, p.Model,
		fmt.Sprintf("n1=%s", p.N1Status), fmt.Sprintf("verified=%v", p.Verified)}, " ")
}
