package secret

import (
	"errors"
	"fmt"
	"path/filepath"
)

// Backend names returned by Open.
const (
	BackendKeyring = "keyring"
	BackendFile    = "encrypted file"
)

// maxAttempts is the number of master password tries.
const maxAttempts = 3

// PasswordFunc asks the user for the master password. create is true when
// the secret file does not exist yet: the user then chooses a new password.
// attempt starts at 1 and grows after each wrong password.
type PasswordFunc func(create bool, attempt int) (string, error)

// Open returns the secret store. It uses the OS keyring when it works.
// Otherwise it uses the encrypted file in dir and asks for the master
// password. It returns the name of the backend.
func Open(dir string, ask PasswordFunc) (Store, string, error) {
	kr := Keyring{}
	if err := kr.Probe(); err == nil {
		return kr, BackendKeyring, nil
	}
	path := filepath.Join(dir, FileName)
	create := !Exists(path)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pw, err := ask(create, attempt)
		if err != nil {
			return nil, "", fmt.Errorf("read master password: %w", err)
		}
		f, err := OpenFile(path, pw)
		if errors.Is(err, ErrWrongPassword) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		return f, BackendFile, nil
	}
	return nil, "", ErrWrongPassword
}
