package store

import (
	"database/sql"
	"fmt"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func Open(path string) (*DB, error) {
	if err := filepath.Dir(path); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=journal_mode(DELETE)&_pragma=synchronous(FULL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	raw.SetMaxOpenConns(1)
	raw.SetMaxIdleConns(1)
	if err := raw.Ping(); err != nil {
		raw.Close()
		return nil, fmt.Errorf("connect SQLite: %w", err)
	}
	db := &DB{DB: raw}
	if err := db.migrate(); err != nil {
		raw.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER NOT NULL
);
INSERT INTO schema_version(version)
SELECT 1 WHERE NOT EXISTS (SELECT 1 FROM schema_version);

CREATE TABLE IF NOT EXISTS queue_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL CHECK(type IN ('web','git','file','query')),
    url TEXT NOT NULL,
    depth INTEGER NOT NULL DEFAULT 0 CHECK(depth >= 0),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK(status IN ('pending','fetching','ready','failed')),
    error_msg TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    synced_at TEXT
);

CREATE TABLE IF NOT EXISTS artifacts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    queue_id INTEGER REFERENCES queue_items(id) ON DELETE SET NULL,
    title TEXT NOT NULL DEFAULT '',
    slug TEXT NOT NULL DEFAULT '',
    local_path TEXT NOT NULL,
    blake3_hash TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0 CHECK(size_bytes >= 0),
    mime_type TEXT NOT NULL DEFAULT '',
    tags TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_name TEXT NOT NULL,
    manifest_hash TEXT NOT NULL,
    encrypted INTEGER NOT NULL DEFAULT 0 CHECK(encrypted IN (0,1)),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notes TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_queue_status ON queue_items(status);
CREATE INDEX IF NOT EXISTS idx_artifacts_queue ON artifacts(queue_id);
CREATE INDEX IF NOT EXISTS idx_artifacts_hash ON artifacts(blake3_hash);
CREATE INDEX IF NOT EXISTS idx_snapshots_project ON snapshots(project_name);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("apply database schema: %w", err)
	}
	return nil
}

func (db *DB) QueueCount() (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM queue_items").Scan(&count)
	return count, err
}
