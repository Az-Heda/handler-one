package secret

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/zalando/go-keyring"
)

// Service is the service name of the entries in the OS keyring.
const Service = "bubble-ssh"

const probeUser = "probe"

// Keyring stores secrets in the OS keyring.
type Keyring struct{}

// Probe checks that the OS keyring works. It writes and removes a test entry.
func (Keyring) Probe() error {
	if err := keyring.Set(Service, probeUser, "probe"); err != nil {
		return fmt.Errorf("keyring is not available: %w", err)
	}
	if err := keyring.Delete(Service, probeUser); err != nil {
		return fmt.Errorf("keyring is not available: %w", err)
	}
	return nil
}

// Set implements Store.
func (Keyring) Set(id int64, secret string) error {
	if err := keyring.Set(Service, user(id), secret); err != nil {
		return fmt.Errorf("save secret in keyring: %w", err)
	}
	return nil
}

// Get implements Store.
func (Keyring) Get(id int64) (string, error) {
	v, err := keyring.Get(Service, user(id))
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read secret from keyring: %w", err)
	}
	return v, nil
}

// Delete implements Store.
func (Keyring) Delete(id int64) error {
	err := keyring.Delete(Service, user(id))
	if errors.Is(err, keyring.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete secret from keyring: %w", err)
	}
	return nil
}

func user(id int64) string { return strconv.FormatInt(id, 10) }
