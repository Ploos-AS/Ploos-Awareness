// Package storage implements versioned, transactional SQLite persistence.
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Ploos-AS/Ploos-Awareness/internal/engine"
	_ "modernc.org/sqlite"
)

const SchemaVersion = 1

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsAny(path, "?#\x00") {
		return nil, fmt.Errorf("database path must be absolute and clean")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	resolvedParent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil || filepath.Clean(resolvedParent) != filepath.Dir(path) {
		return nil, fmt.Errorf("database parent path must not traverse symlinks")
	}
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("database path must not be a symlink")
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, fmt.Errorf("open private database file: %w", err)
	}
	file := os.NewFile(uintptr(fd), path)
	info, statErr := file.Stat()
	if statErr == nil && !info.Mode().IsRegular() {
		statErr = fmt.Errorf("database path must be a regular file")
	}
	if statErr == nil {
		statErr = file.Chmod(0600)
	}
	closeErr := file.Close()
	if statErr != nil {
		return nil, statErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}
func (s *Store) Close() error                   { return s.db.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *Store) DB() *sql.DB                    { return s.db }
func (s *Store) migrate(ctx context.Context) error {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > SchemaVersion {
		return fmt.Errorf("database schema %d is newer than supported %d", v, SchemaVersion)
	}
	if v == SchemaVersion {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	statements := []string{
		`CREATE TABLE sources (id TEXT PRIMARY KEY, payload BLOB NOT NULL, state TEXT NOT NULL, last_attempt TEXT, last_success TEXT, updated_at TEXT NOT NULL)`,
		`CREATE TABLE source_health (source_id TEXT PRIMARY KEY, state TEXT NOT NULL, last_attempt TEXT, last_success TEXT, last_error TEXT NOT NULL DEFAULT '', updated_at TEXT NOT NULL, FOREIGN KEY(source_id) REFERENCES sources(id) ON DELETE CASCADE)`,
		`CREATE TABLE items (id TEXT PRIMARY KEY, source_id TEXT NOT NULL, category TEXT NOT NULL, language TEXT NOT NULL, geographic_relevance TEXT NOT NULL, severity TEXT NOT NULL, retrieved_at TEXT NOT NULL, expires_at TEXT, payload BLOB NOT NULL, FOREIGN KEY(source_id) REFERENCES sources(id))`,
		`CREATE INDEX items_order_idx ON items(retrieved_at DESC,id ASC)`,
		`CREATE INDEX items_source_idx ON items(source_id)`,
		`CREATE INDEX items_category_idx ON items(category)`,
		`CREATE INDEX items_language_idx ON items(language)`,
		`CREATE INDEX items_severity_idx ON items(severity)`,
		`PRAGMA user_version=1`,
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) PutSources(ctx context.Context, sources []engine.Source) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, src := range sources {
		b, e := json.Marshal(src)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO sources(id,payload,state,updated_at) VALUES(?,?,?,?) ON CONFLICT(id) DO UPDATE SET payload=excluded.payload,state=excluded.state,updated_at=excluded.updated_at`, src.ID, b, src.State, now)
		if e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s *Store) Sources(ctx context.Context) ([]engine.Source, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.payload,h.state,h.last_attempt,h.last_success,h.last_error FROM sources s LEFT JOIN source_health h ON h.source_id=s.id ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []engine.Source{}
	for rows.Next() {
		var b []byte
		var state, attempt, success, message sql.NullString
		var src engine.Source
		if err := rows.Scan(&b, &state, &attempt, &success, &message); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &src); err != nil {
			return nil, err
		}
		applyHealth(&src, state, attempt, success, message)
		out = append(out, src)
	}
	return out, rows.Err()
}
func (s *Store) Source(ctx context.Context, id string) (engine.Source, error) {
	var b []byte
	var src engine.Source
	var state, attempt, success, message sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT s.payload,h.state,h.last_attempt,h.last_success,h.last_error FROM sources s LEFT JOIN source_health h ON h.source_id=s.id WHERE s.id=?`, id).Scan(&b, &state, &attempt, &success, &message)
	if errors.Is(err, sql.ErrNoRows) {
		return src, err
	}
	if err != nil {
		return src, err
	}
	if err = json.Unmarshal(b, &src); err != nil {
		return src, err
	}
	applyHealth(&src, state, attempt, success, message)
	return src, nil
}
func applyHealth(src *engine.Source, state, attempt, success, message sql.NullString) {
	if !src.Enabled {
		src.State = engine.StateDisabled
		src.LastError = ""
		src.LastAttempt = engine.Optional[time.Time]{}
		src.LastSuccess = engine.Optional[time.Time]{}
		return
	}
	if state.Valid {
		src.State = engine.SourceState(state.String)
	}
	src.LastError = message.String
	src.LastAttempt = parseTime(attempt)
	src.LastSuccess = parseTime(success)
}
func parseTime(v sql.NullString) engine.Optional[time.Time] {
	if !v.Valid {
		return engine.Optional[time.Time]{}
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		return engine.Optional[time.Time]{}
	}
	return engine.Optional[time.Time]{Known: true, Value: t}
}
func (s *Store) RecordHealth(ctx context.Context, id string, state engine.SourceState, attempt, success *time.Time, message string) error {
	if _, err := s.Source(ctx, id); err != nil {
		return err
	}
	switch state {
	case engine.StateNeverChecked, engine.StateHealthy, engine.StateDegraded, engine.StateFailed, engine.StateStale, engine.StateDisabled, engine.StateUnknown:
	default:
		return fmt.Errorf("invalid source health state %q", state)
	}
	message = safeErrorText(message)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO source_health(source_id,state,last_attempt,last_success,last_error,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(source_id) DO UPDATE SET state=excluded.state,last_attempt=excluded.last_attempt,last_success=excluded.last_success,last_error=excluded.last_error,updated_at=excluded.updated_at`, id, state, formatTime(attempt), formatTime(success), message, now)
	return err
}

func safeErrorText(message string) string {
	if message != "" {
		// Adapter error strings may contain request URLs or credential material.
		return "source request failed"
	}
	return ""
}
func formatTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

type Filter struct {
	Source, Category, Language, Geographic, Severity string
	Limit, Offset                                    int
}

func (s *Store) Items(ctx context.Context, f Filter) ([]engine.Item, int, error) {
	where := " WHERE 1=1"
	args := []any{}
	for _, v := range []struct{ column, value string }{{"source_id", f.Source}, {"category", f.Category}, {"language", f.Language}, {"geographic_relevance", f.Geographic}, {"severity", f.Severity}} {
		if v.value != "" {
			where += " AND " + v.column + "=?"
			args = append(args, v.value)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items"+where, args...).Scan(&count); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := s.db.QueryContext(ctx, "SELECT payload FROM items"+where+" ORDER BY retrieved_at DESC,id ASC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []engine.Item{}
	for rows.Next() {
		var b []byte
		var item engine.Item
		if err := rows.Scan(&b); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(b, &item); err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, count, rows.Err()
}
func (s *Store) Item(ctx context.Context, id string) (engine.Item, error) {
	var b []byte
	var item engine.Item
	err := s.db.QueryRowContext(ctx, "SELECT payload FROM items WHERE id=?", id).Scan(&b)
	if err != nil {
		return item, err
	}
	err = json.Unmarshal(b, &item)
	return item, err
}
func (s *Store) WriteItems(ctx context.Context, items []engine.Item) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range items {
		if err := item.Validate(); err != nil {
			return err
		}
		payload, err := json.Marshal(item)
		if err != nil {
			return err
		}
		lang := ""
		if item.Language.Known {
			lang = item.Language.Value
		}
		geo := ""
		if item.GeographicRelevance.Known {
			geo = item.GeographicRelevance.Name
		}
		sev := ""
		if item.Severity.Known {
			sev = item.Severity.Value
		}
		var expires any
		if item.ExpiresAt.Known {
			expires = item.ExpiresAt.Value.UTC().Format(time.RFC3339Nano)
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO items(id,source_id,category,language,geographic_relevance,severity,retrieved_at,expires_at,payload) VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET payload=excluded.payload`, item.ID, item.SourceID, item.Category, lang, geo, sev, item.RetrievedAt.UTC().Format(time.RFC3339Nano), expires, payload)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) Purge(ctx context.Context, days int, now time.Time) (int64, error) {
	if days < 1 {
		return 0, fmt.Errorf("retention days must be positive")
	}
	res, err := s.db.ExecContext(ctx, "DELETE FROM items WHERE retrieved_at < ? OR (expires_at IS NOT NULL AND expires_at <= ?)", now.UTC().AddDate(0, 0, -days).Format(time.RFC3339Nano), now.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) PurgeHealth(ctx context.Context, days int, now time.Time) (int64, error) {
	if days < 1 {
		return 0, fmt.Errorf("source health retention days must be positive")
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM source_health WHERE updated_at < ?`, now.UTC().AddDate(0, 0, -days).Format(time.RFC3339Nano))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
