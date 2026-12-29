// Package store is the SQLite database: append-only migrations and the pre-update snapshot.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // pure Go SQLite, so CGO stays off
)

// Store owns the database.
type Store struct{ db *sql.DB }

// migrations are positional and append only. Never edit one that has shipped.
// Each migration is the statements that make one schema version, applied in a single transaction.
var migrations = [][]string{
	{`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT`},
	{
		`CREATE TABLE recipes (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		serves INTEGER NOT NULL,
		minutes INTEGER NOT NULL DEFAULT 0,
		source TEXT NOT NULL DEFAULT 'written',
		source_url TEXT NOT NULL DEFAULT '',
		photo TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	) STRICT`,
		`CREATE TABLE recipe_ingredients (
		recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
		position INTEGER NOT NULL,
		amount REAL,
		unit TEXT NOT NULL DEFAULT '',
		food TEXT NOT NULL DEFAULT '',
		text TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (recipe_id, position)
	) STRICT`,
		`CREATE TABLE recipe_steps (
		recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
		position INTEGER NOT NULL,
		text TEXT NOT NULL,
		PRIMARY KEY (recipe_id, position)
	) STRICT`,
		`CREATE TABLE collections (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		name_key TEXT NOT NULL UNIQUE
	) STRICT`,
		`CREATE TABLE collection_recipes (
		collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
		recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
		PRIMARY KEY (collection_id, recipe_id)
	) STRICT`,
	},
}

// Open creates the file private to its owner and brings it up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("make data directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // the operator's own data directory
	switch {
	case err == nil:
		_ = f.Close()
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("create database: %w", err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// One connection while there is nothing to read. Add a reader pool with the first real query
	// (house sheet 2.4, trap 22).
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

// Version is the number of migrations applied.
func (s *Store) Version(ctx context.Context) (int, error) {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return v, nil
}

func (s *Store) migrate(ctx context.Context) error {
	have, err := s.Version(ctx)
	if err != nil {
		return err
	}
	if have > len(migrations) {
		return fmt.Errorf("the database is at version %d, newer than this build (%d)", have, len(migrations))
	}
	for i := have; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", i+1, err)
		}
		for _, stmt := range migrations[i] {
			if _, err = tx.ExecContext(ctx, stmt); err != nil {
				break
			}
		}
		if err == nil {
			// PRAGMA takes no placeholder; the value is a loop counter.
			_, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1))
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", i+1, err)
		}
	}
	return nil
}

// Snapshot writes a consistent copy to path, replacing any earlier one.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("make backup directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear old snapshot: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return fmt.Errorf("protect snapshot: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	return nil
}
