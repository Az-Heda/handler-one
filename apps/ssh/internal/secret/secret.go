// Package secret stores the passwords of the connections.
//
// The default backend is the OS keyring. When no keyring is available,
// the package uses an encrypted file that a master password protects.
// The key of each secret is the ID of the connection.
package secret

import "errors"

// Errors returned by the backends.
var (
	ErrNotFound      = errors.New("secret not found")
	ErrWrongPassword = errors.New("wrong master password")
)

// Store keeps one secret for each connection ID.
// Errors never contain the secret value.
type Store interface {
	// Set saves the secret of a connection. It replaces an existing secret.
	Set(id int64, secret string) error
	// Get returns the secret of a connection, or ErrNotFound.
	Get(id int64) (string, error)
	// Delete removes the secret of a connection, or returns ErrNotFound.
	Delete(id int64) error
}
