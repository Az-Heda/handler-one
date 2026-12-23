package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"handler-one/apps/sshman/internal/model"
)

const connectionColumns = `id, name, host, port, user, auth_method, key_path,
	description, os, tags, notes, created_at, updated_at, last_connected_at`

// Create validates and saves a new connection. It sets ID, CreatedAt and
// UpdatedAt on c.
func (s *Store) Create(c *model.Connection) error {
	if err := c.Validate(); err != nil {
		return err
	}
	now := time.Now().UTC().Truncate(time.Second)
	res, err := s.db.Exec(`INSERT INTO connections
		(name, host, port, user, auth_method, key_path, description, os, tags,
		 notes, created_at, updated_at, last_connected_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.Host, c.Port, c.User, c.AuthMethod, c.KeyPath, c.Description,
		c.OS, c.Tags, c.Notes, now.Unix(), now.Unix(), toUnix(c.LastConnectedAt))
	if err != nil {
		return wrapWriteError("create connection", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("read new connection id: %w", err)
	}
	c.ID, c.CreatedAt, c.UpdatedAt = id, now, now
	return nil
}

// Get returns the connection with the given ID.
func (s *Store) Get(id int64) (model.Connection, error) {
	row := s.db.QueryRow("SELECT "+connectionColumns+" FROM connections WHERE id = ?", id)
	c, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Connection{}, ErrNotFound
	}
	if err != nil {
		return model.Connection{}, fmt.Errorf("get connection: %w", err)
	}
	return c, nil
}

// List returns all connections, sorted by name (case-insensitive).
func (s *Store) List() ([]model.Connection, error) {
	rows, err := s.db.Query("SELECT " + connectionColumns +
		" FROM connections ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	defer rows.Close()
	var list []model.Connection
	for rows.Next() {
		c, err := scanConnection(rows)
		if err != nil {
			return nil, fmt.Errorf("read connection: %w", err)
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	return list, nil
}

// Update validates and saves the changes of c. It sets UpdatedAt on c.
// It does not change CreatedAt or LastConnectedAt.
func (s *Store) Update(c *model.Connection) error {
	if err := c.Validate(); err != nil {
		return err
	}
	now := time.Now().UTC().Truncate(time.Second)
	res, err := s.db.Exec(`UPDATE connections SET
		name = ?, host = ?, port = ?, user = ?, auth_method = ?, key_path = ?,
		description = ?, os = ?, tags = ?, notes = ?, updated_at = ?
		WHERE id = ?`,
		c.Name, c.Host, c.Port, c.User, c.AuthMethod, c.KeyPath, c.Description,
		c.OS, c.Tags, c.Notes, now.Unix(), c.ID)
	if err != nil {
		return wrapWriteError("update connection", err)
	}
	if err := requireOneRow(res); err != nil {
		return err
	}
	c.UpdatedAt = now
	return nil
}

// Delete removes the connection with the given ID.
// The caller removes the secret of the connection.
func (s *Store) Delete(id int64) error {
	res, err := s.db.Exec("DELETE FROM connections WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete connection: %w", err)
	}
	return requireOneRow(res)
}

// TouchLastConnected sets LastConnectedAt of a connection to t.
func (s *Store) TouchLastConnected(id int64, t time.Time) error {
	res, err := s.db.Exec("UPDATE connections SET last_connected_at = ? WHERE id = ?",
		toUnix(t), id)
	if err != nil {
		return fmt.Errorf("update last connected: %w", err)
	}
	return requireOneRow(res)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanConnection(sc scanner) (model.Connection, error) {
	var c model.Connection
	var created, updated, last int64
	err := sc.Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.User, &c.AuthMethod,
		&c.KeyPath, &c.Description, &c.OS, &c.Tags, &c.Notes,
		&created, &updated, &last)
	if err != nil {
		return model.Connection{}, err
	}
	c.CreatedAt = fromUnix(created)
	c.UpdatedAt = fromUnix(updated)
	c.LastConnectedAt = fromUnix(last)
	return c, nil
}

func requireOneRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func wrapWriteError(context string, err error) error {
	if strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrDuplicateName
	}
	return fmt.Errorf("%s: %w", context, err)
}

// toUnix converts a time to Unix seconds. The zero time becomes 0.
func toUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// fromUnix converts Unix seconds to a UTC time. 0 becomes the zero time.
func fromUnix(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0).UTC()
}
