package contextopt

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// CacheKey is the exact-input cache identity (spec §5). EVERY component
// participates: input content, workspace authorization scope, capability/
// pipeline version, filter and retrieval config, budget, model configuration
// and per-source versions. Any change anywhere yields a different key, which
// is what makes stale/incompatible entries unreachable and prevents
// cross-workspace leakage.
type CacheKey struct {
	InputHash        string `json:"input_hash"`
	WorkspaceScope   string `json:"workspace_scope"`
	CapabilityVersion string `json:"capability_version"`
	FilterHash       string `json:"filter_hash"`
	RetrievalHash    string `json:"retrieval_hash"`
	Budget           int    `json:"budget"`
	ModelConfigHash  string `json:"model_config_hash"`
	SourceVersions   string `json:"source_versions"`
}

// Hash returns the SHA-256 of the canonical key encoding.
func (k CacheKey) Hash() string {
	raw, _ := json.Marshal(k) // struct fields are fixed → canonical order
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// ModelConfigHash fingerprints adapter+model+profile for cache identity.
func ModelConfigHash(adapter, model, profileID string) string {
	h := sha256.Sum256([]byte(adapter + "|" + model + "|" + profileID))
	return hex.EncodeToString(h[:8])
}

// Entry is a cached delivery. NEVER contains the raw input — only its hash
// (spec §5 persistence controls). Retention: expires_at; deletion: TTL and
// Purge (scoped to a workspace).
type Entry struct {
	KeyHash    string    `json:"key_hash"`
	Workspace  string    `json:"workspace"`
	Output     string    `json:"output"`
	Provenance string    `json:"provenance"` // JSON []Source
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

const cacheSchema = `
CREATE TABLE IF NOT EXISTS context_cache (
	key_hash   TEXT PRIMARY KEY,
	workspace  TEXT NOT NULL,
	output     TEXT NOT NULL,
	provenance TEXT NOT NULL,
	created_at TEXT NOT NULL,
	expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cache_workspace ON context_cache(workspace);`

// Cache is the SQLite-backed context cache (spec §5).
type Cache struct {
	db *sql.DB
}

// OpenCache opens (creating if needed) the cache database at path.
func OpenCache(path string) (*Cache, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("cache: open %s: %w", path, err)
	}
	for _, pragma := range []string{"PRAGMA busy_timeout=5000", "PRAGMA journal_mode=DELETE"} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("cache: %s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(cacheSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("cache: schema: %w", err)
	}
	return &Cache{db: db}, nil
}

func (c *Cache) Close() error { return c.db.Close() }

// Get returns a live entry for this key AND workspace. Expired entries and
// entries stored under a different workspace never come back (key already
// encodes scope; the row check is defense in depth).
func (c *Cache) Get(key CacheKey, workspace string, now time.Time) (Entry, bool) {
	var e Entry
	var created, expires string
	err := c.db.QueryRow(
		`SELECT key_hash, workspace, output, provenance, created_at, expires_at
		 FROM context_cache WHERE key_hash = ?`, key.Hash()).
		Scan(&e.KeyHash, &e.Workspace, &e.Output, &e.Provenance, &created, &expires)
	if err != nil {
		return Entry{}, false
	}
	if e.Workspace != workspace {
		return Entry{}, false // cross-workspace guard
	}
	e.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	e.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
	if !now.Before(e.ExpiresAt) {
		return Entry{}, false // stale
	}
	return e, true
}

// Put stores a delivery with the given TTL. Only the OUTPUT and provenance
// are persisted — never the raw input (spec §5).
func (c *Cache) Put(key CacheKey, workspace, output string, sources []Source,
	ttl time.Duration, now time.Time) error {
	raw, _ := json.Marshal(sources)
	_, err := c.db.Exec(
		`INSERT OR REPLACE INTO context_cache
		 (key_hash, workspace, output, provenance, created_at, expires_at)
		 VALUES (?,?,?,?,?,?)`,
		key.Hash(), workspace, output, string(raw),
		now.UTC().Format(time.RFC3339Nano),
		now.Add(ttl).UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("cache: put: %w", err)
	}
	return nil
}

// Purge deletes all cache entries for one workspace (deletion control,
// spec §5) and returns how many were removed.
func (c *Cache) Purge(workspace string) (int64, error) {
	res, err := c.db.Exec(`DELETE FROM context_cache WHERE workspace = ?`, workspace)
	if err != nil {
		return 0, fmt.Errorf("cache: purge: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// Count returns live (unexpired) entries for a workspace at now.
func (c *Cache) Count(workspace string, now time.Time) (int64, error) {
	row := c.db.QueryRow(
		`SELECT COUNT(*) FROM context_cache WHERE workspace = ? AND expires_at > ?`,
		workspace, now.UTC().Format(time.RFC3339Nano))
	var n int64
	if err := row.Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
