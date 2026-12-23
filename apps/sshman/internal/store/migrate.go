package store

import (
	"database/sql"
	"fmt"
)

// migrations is the ordered list of schema changes.
// Entry i moves the schema from version i to version i+1.
// Never edit an entry that was released. Add a new entry.
var migrations = []string{
	`CREATE TABLE connections (
		id                INTEGER PRIMARY KEY AUTOINCREMENT,
		name              TEXT NOT NULL UNIQUE,
		host              TEXT NOT NULL,
		port              INTEGER NOT NULL DEFAULT 22,
		user              TEXT NOT NULL,
		auth_method       TEXT NOT NULL DEFAULT 'password'
		                  CHECK (auth_method IN ('password', 'key')),
		key_path          TEXT NOT NULL DEFAULT '',
		description       TEXT NOT NULL DEFAULT '',
		os                TEXT NOT NULL DEFAULT '',
		tags              TEXT NOT NULL DEFAULT '',
		notes             TEXT NOT NULL DEFAULT '',
		created_at        INTEGER NOT NULL,
		updated_at        INTEGER NOT NULL,
		last_connected_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);`,
}

// migrate applies the pending migrations. It uses PRAGMA user_version
// as the schema version. Each migration runs in one transaction.
func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version > len(migrations) {
		return fmt.Errorf("database schema version %d is newer than the supported version %d",
			version, len(migrations))
	}
	for i := version; i < len(migrations); i++ {
		if err := applyMigration(db, i); err != nil {
			return err
		}
	}
	return nil
}

func applyMigration(db *sql.DB, i int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration %d: %w", i+1, err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(migrations[i]); err != nil {
		return fmt.Errorf("apply migration %d: %w", i+1, err)
	}
	// PRAGMA does not accept parameters. The value is an integer from code.
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
		return fmt.Errorf("set schema version %d: %w", i+1, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %d: %w", i+1, err)
	}
	return nil
}
