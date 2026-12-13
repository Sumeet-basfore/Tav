package contextopt

import (
	"math"
	"regexp"
	"sort"
	"strings"
)

// Scored is a retrieval candidate with its deterministic BM25 score.
type Scored struct {
	Index int     `json:"index"`
	Score float64 `json:"score"`
	Chunk Chunk   `json:"chunk"`
}

var (
	tokenRe   = regexp.MustCompile(`[a-z0-9]+`)
	stopwords = map[string]bool{
		"the": true, "a": true, "an": true, "of": true, "and": true, "or": true,
		"to": true, "in": true, "is": true, "it": true, "for": true, "on": true,
		"with": true, "as": true, "at": true, "by": true, "be": true, "this": true,
		"that": true, "are": true, "was": true, "were": true, "from": true,
	}
)

func tokenize(s string) []string {
	var out []string
	for _, t := range tokenRe.FindAllString(strings.ToLower(s), -1) {
		if !stopwords[t] && len(t) > 1 {
			out = append(out, t)
		}
	}
	return out
}

// Retrieve ranks chunks against a query with BM25 (k1=1.2, b=0.75).
// Deterministic: identical inputs yield identical order (ties broken by
// chunk index). Zero tokens — this is Phase-1 lexical retrieval (spec §3).
func Retrieve(query string, chunks []Chunk, k int) []Scored {
	if len(chunks) == 0 {
		return nil
	}
	qTerms := tokenize(query)
	if len(qTerms) == 0 {
		return nil
	}
	const k1, b = 1.2, 0.75
	n := float64(len(chunks))
	// document frequencies
	df := map[string]int{}
	docs := make([]map[string]int, len(chunks))
	var lens []float64
	for i, c := range chunks {
		terms := tokenize(c.Content)
		tf := map[string]int{}
		for _, t := range terms {
			tf[t]++
		}
		docs[i] = tf
		lens = append(lens, float64(len(terms)))
		for t := range tf {
			df[t]++
		}
	}
	avgLen := 0.0
	for _, l := range lens {
		avgLen += l
	}
	avgLen /= n

	out := make([]Scored, 0, len(chunks))
	for i, c := range chunks {
		score := 0.0
		for _, t := range qTerms {
			f := float64(docs[i][t])
			if f == 0 {
				continue
			}
		idf := math.Log(1 + (n-f+0.5)/(f+0.5))
			score += idf * (f * (k1 + 1)) / (f + k1*(1-b+b*lens[i]/avgLen))
		}
		if score > 0 {
			out = append(out, Scored{Index: i, Score: score, Chunk: c})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Index < out[j].Index
	})
	if k > 0 && len(out) > k {
		out = out[:k]
	}
	return out
}

// RetrievalHash fingerprints retrieval config for cache identity (spec §5).
func RetrievalHash() string {
	return "bm25:k1=1.2,b=0.75,v1"
}
