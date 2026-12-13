package contextopt

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

// Source identifies where a chunk came from (spec §6).
type Source struct {
	Ref      string `json:"ref"` // workspace-relative path or "inline"
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Hash     string `json:"hash"`  // content hash of the chunk
	MTime    string `json:"mtime"` // source mtime, RFC3339; "" for inline
}

// Chunk is a provenance-tracked unit of context.
type Chunk struct {
	Source
	Content string
}

// SplitChunks splits text into paragraph-level chunks with byte offsets.
func SplitChunks(text, ref, mtime string) []Chunk {
	var chunks []Chunk
	offset := 0
	for _, para := range strings.Split(text, "\n\n") {
		start := offset
		end := offset + len(para)
		offset = end + 2 // account for the separator
		if strings.TrimSpace(para) == "" {
			continue
		}
		h := sha256.Sum256([]byte(para))
		chunks = append(chunks, Chunk{
			Source:  Source{Ref: ref, Start: start, End: end, Hash: hex.EncodeToString(h[:8]), MTime: mtime},
			Content: para,
		})
	}
	return chunks
}

// SourceVersions fingerprints every distinct source (ref+hash+mtime) for the
// cache identity (spec §5): any source content change yields a new key.
func SourceVersions(chunks []Chunk) string {
	seen := map[string]bool{}
	var parts []string
	for _, c := range chunks {
		k := c.Ref + "|" + c.Hash + "|" + c.MTime
		if !seen[k] {
			seen[k] = true
			parts = append(parts, k)
		}
	}
	return strings.Join(parts, ";")
}

// FormatMTime formats t for provenance fields.
func FormatMTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
