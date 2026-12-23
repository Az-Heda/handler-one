// Package store is the SQLite repository. It has no UI code.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"handler-one/apps/sshman/internal/model"
	shared "handler-one/shared/config"

	_ "modernc.org/sqlite" // Pure Go SQLite driver.
)

// FileName is the name of the database file.
const FileName = ".sqlite3"

// Errors returned by the store.
var (
	ErrNotFound      = model.ErrNotFound
	ErrDuplicateName = model.ErrDuplicateName
)

// Store is the repository of connections and settings.
type Store struct {
	db *sql.DB
}

// DefaultPath returns the path of the database file. The file is in the
// configuration folder of the application, next to the executable.
func DefaultPath() (string, error) {
	dir, err := shared.AppDir("sshman")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, FileName), nil
}

// Open opens the database at path and creates it when it does not exist.
// It applies the pending migrations.
func Open(path string) (*Store, error) {
	if err := checkWritable(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if err := restrictFile(path); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// One connection: simple and safe for a single-user desktop tool.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set pragma: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// restrictFile creates the file when it does not exist and gives access to
// the owner only (mode 0600). Windows ignores most permission bits.
// There the folder access rules of the user apply.
func restrictFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("create database file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("create database file: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("set database file permissions: %w", err)
	}
	return nil
}

// checkWritable returns a clear error when dir is not a writable folder.
func checkWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".write-check-*")
	if err != nil {
		return fmt.Errorf("folder %q is not writable: %w", dir, err)
	}
	name := f.Name()
	f.Close()
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("remove check file: %w", err)
	}
	return nil
}
