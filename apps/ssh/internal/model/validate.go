package model

import (
	"errors"
	"strings"
)

// Validate checks the required fields and normalizes the Port.
// It changes c: it trims spaces, sets the default port and the default
// authentication method.
func (c *Connection) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.Host = strings.TrimSpace(c.Host)
	c.User = strings.TrimSpace(c.User)
	c.KeyPath = strings.TrimSpace(c.KeyPath)

	if c.Name == "" {
		return errors.New("name is required")
	}
	if c.Host == "" {
		return errors.New("host is required")
	}
	if c.User == "" {
		return errors.New("user is required")
	}
	if c.Port == 0 {
		c.Port = DefaultPort
	}
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	if c.AuthMethod == "" {
		c.AuthMethod = AuthPassword
	}
	switch c.AuthMethod {
	case AuthPassword:
	case AuthKey:
	default:
		return errors.New("authentication method must be password or key")
	}
	return nil
}
