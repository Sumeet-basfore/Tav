// Package telemetry records one row per Tav invocation in SQLite (TAV-07 as
// amended by A1: execution telemetry only, no knowledge store). Unavailable
// token usage is represented explicitly as NULL with usage_source='unavailable'
// (amendment A7); no savings are ever computed here (B1).
package telemetry

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // pure-Go driver, no cgo
)

const schema = `
CREATE TABLE IF NOT EXISTS execution (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	ts         TEXT NOT NULL,
	capability TEXT NOT NULL,
	mode       TEXT NOT NULL, -- explicit | nl
	adapter    TEXT NOT NULL, -- ollama | openai | none
	model      TEXT,
	status     TEXT NOT NULL, -- ok | escalated | error | timeout | canceled | verify_failed
	usage_source TEXT NOT NULL, -- reported | unavailable | not_applicable
	tokens_in  INTEGER,        -- NULL when usage not reported
	tokens_out INTEGER,
	latency_ms INTEGER NOT NULL,
	error      TEXT
);`

type Record struct {
	Capability  string `json:"capability"`
	Mode        string `json:"mode"`           // explicit | nl
	Adapter     string `json:"adapter"`        // ollama | openai | none
	Model       string `json:"model,omitempty"`
	Status      string `json:"status"`
	UsageSource string `json:"usage_source"` // reported | unavailable | not_applicable
	TokensIn    *int   `json:"tokens_in"` // nil → NULL
	TokensOut   *int   `json:"tokens_out"`
	LatencyMS   int64  `json:"latency_ms"`
	Error       string `json:"error,omitempty"`
}

type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the telemetry database at path.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("telemetry: open %s: %w", path, err)
	}
	// Single-process CLI: modest busy timeout, rollback journal (one file).
	for _, pragma := range []string{
		"PRAGMA busy_timeout=5000",
		"PRAGMA journal_mode=DELETE",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("telemetry: %s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("telemetry: schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Insert(r Record) error {
	if r.Capability == "" || r.Status == "" || r.UsageSource == "" {
		return fmt.Errorf("telemetry: incomplete record (capability/status/usage_source required)")
	}
	_, err := s.db.Exec(`
INSERT INTO execution
	(ts, capability, mode, adapter, model, status, usage_source,
	 tokens_in, tokens_out, latency_ms, error)
VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		time.Now().UTC().Format(time.RFC3339Nano), r.Capability, r.Mode,
		r.Adapter, nullStr(r.Model), r.Status, r.UsageSource,
		r.TokensIn, r.TokensOut, r.LatencyMS, nullStr(r.Error))
	if err != nil {
		return fmt.Errorf("telemetry: insert: %w", err)
	}
	return nil
}

// Last returns the n most recent records, newest first.
func (s *Store) Last(n int) ([]Record, error) {
	rows, err := s.db.Query(`
SELECT ts, capability, mode, adapter, model, status, usage_source,
       tokens_in, tokens_out, latency_ms, error
FROM execution ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, fmt.Errorf("telemetry: query: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var (
			r       Record
			ts      string
			model   sql.NullString
			errText sql.NullString
			tin, tout sql.NullInt64
		)
		if err := rows.Scan(&ts, &r.Capability, &r.Mode, &r.Adapter, &model,
			&r.Status, &r.UsageSource, &tin, &tout, &r.LatencyMS, &errText); err != nil {
			return nil, fmt.Errorf("telemetry: scan: %w", err)
		}
		if model.Valid {
			r.Model = model.String
		}
		if errText.Valid {
			r.Error = errText.String
		}
		if tin.Valid {
			v := int(tin.Int64)
			r.TokensIn = &v
		}
		if tout.Valid {
			v := int(tout.Int64)
			r.TokensOut = &v
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Close() error { return s.db.Close() }

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
