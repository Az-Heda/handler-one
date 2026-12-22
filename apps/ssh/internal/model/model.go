// Package model holds the domain types of the application.
package model

import "time"

// Authentication methods of a Connection.
const (
	AuthPassword = "password"
	AuthKey      = "key"
)

// DefaultPort is the default SSH port.
const DefaultPort = 22

// Connection is a saved SSH connection. The password is not part of it.
// The password is stored in the secret store.
type Connection struct {
	ID              int64
	Name            string
	Host            string
	Port            int
	User            string
	AuthMethod      string
	KeyPath         string
	Description     string
	OS              string
	Tags            string // Comma-separated list.
	Notes           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	LastConnectedAt time.Time // Zero value: never connected.
}
