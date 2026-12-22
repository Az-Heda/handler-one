package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"golang.org/x/crypto/argon2"
)

// FileName is the name of the encrypted secret file.
const FileName = ".secrets"

const (
	fileVersion = 1
	keyLen      = 32 // AES-256.
	saltLen     = 16
)

// kdfParams are the Argon2id parameters. They are saved in the file, so
// a later change of the defaults does not break an existing file.
type kdfParams struct {
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory_kib"`
	Threads uint8  `json:"threads"`
}

var defaultParams = kdfParams{Time: 3, Memory: 64 * 1024, Threads: 4}

// fileFormat is the JSON document in the file. The key is not in it.
type fileFormat struct {
	Version int       `json:"version"`
	KDF     string    `json:"kdf"`
	Params  kdfParams `json:"params"`
	Salt    []byte    `json:"salt"`
	Nonce   []byte    `json:"nonce"`
	Data    []byte    `json:"data"` // AES-256-GCM of the JSON map of secrets.
}

// File stores secrets in a file that a master password encrypts.
// The key comes from the master password with Argon2id.
type File struct {
	mu      sync.Mutex
	path    string
	params  kdfParams
	salt    []byte
	key     []byte
	secrets map[string]string
}

// OpenFile opens the encrypted file at path with the master password.
// When the file does not exist, it is created at the first Set.
// A wrong password gives ErrWrongPassword.
func OpenFile(path, password string) (*File, error) {
	if password == "" {
		return nil, errors.New("the master password must not be empty")
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return newFile(path, password)
	}
	if err != nil {
		return nil, fmt.Errorf("read secret file: %w", err)
	}
	return loadFile(path, password, raw)
}

// Exists reports whether the secret file exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func newFile(path, password string) (*File, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("create salt: %w", err)
	}
	f := &File{path: path, params: defaultParams, salt: salt, secrets: map[string]string{}}
	f.key = deriveKey(password, salt, f.params)
	return f, nil
}

func loadFile(path, password string, raw []byte) (*File, error) {
	var doc fileFormat
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("secret file is not valid: %w", err)
	}
	if doc.Version != fileVersion || doc.KDF != "argon2id" {
		return nil, fmt.Errorf("secret file version %d is not supported", doc.Version)
	}
	if doc.Params.Time == 0 || doc.Params.Memory == 0 || doc.Params.Threads == 0 {
		return nil, errors.New("secret file is not valid: bad key derivation parameters")
	}
	f := &File{path: path, params: doc.Params, salt: doc.Salt}
	f.key = deriveKey(password, doc.Salt, doc.Params)
	aead, err := newGCM(f.key)
	if err != nil {
		return nil, err
	}
	if len(doc.Nonce) != aead.NonceSize() {
		return nil, errors.New("secret file is not valid: bad nonce")
	}
	plain, err := aead.Open(nil, doc.Nonce, doc.Data, nil)
	if err != nil {
		return nil, ErrWrongPassword
	}
	if err := json.Unmarshal(plain, &f.secrets); err != nil {
		return nil, fmt.Errorf("secret file is not valid: %w", err)
	}
	if f.secrets == nil {
		f.secrets = map[string]string{}
	}
	return f, nil
}

func deriveKey(password string, salt []byte, p kdfParams) []byte {
	return argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, keyLen)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create cipher mode: %w", err)
	}
	return aead, nil
}

// Set implements Store.
func (f *File) Set(id int64, secret string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	prev, had := f.secrets[name(id)]
	f.secrets[name(id)] = secret
	if err := f.save(); err != nil {
		restore(f.secrets, name(id), prev, had)
		return err
	}
	return nil
}

// Get implements Store.
func (f *File) Get(id int64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.secrets[name(id)]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// Delete implements Store.
func (f *File) Delete(id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	prev, ok := f.secrets[name(id)]
	if !ok {
		return ErrNotFound
	}
	delete(f.secrets, name(id))
	if err := f.save(); err != nil {
		restore(f.secrets, name(id), prev, true)
		return err
	}
	return nil
}

func restore(m map[string]string, k, v string, had bool) {
	if had {
		m[k] = v
	} else {
		delete(m, k)
	}
}

func name(id int64) string { return strconv.FormatInt(id, 10) }

// save encrypts the secrets with a new nonce and replaces the file.
// It writes a temporary file first, so a failure keeps the old file.
func (f *File) save() error {
	plain, err := json.Marshal(f.secrets)
	if err != nil {
		return fmt.Errorf("encode secrets: %w", err)
	}
	aead, err := newGCM(f.key)
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("create nonce: %w", err)
	}
	doc := fileFormat{
		Version: fileVersion,
		KDF:     "argon2id",
		Params:  f.params,
		Salt:    f.salt,
		Nonce:   nonce,
		Data:    aead.Seal(nil, nonce, plain, nil),
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("encode secret file: %w", err)
	}
	return writeAtomic(f.path, out)
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".secrets-*")
	if err != nil {
		return fmt.Errorf("create temporary secret file: %w", err)
	}
	tmpName := tmp.Name()
	// CreateTemp uses mode 0600. Set it again to be explicit.
	_ = tmp.Chmod(0o600)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write secret file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("write secret file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("replace secret file: %w", err)
	}
	return nil
}
