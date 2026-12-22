package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"handler-one/shared/theme"
)

// commonName is the name of the common file without the extension.
const commonName = "common"

// Common holds the settings of all applications. An application's own file overrides them.
// A setting that is not in the file has its zero value.
type Common struct {
	Theme string `json:"theme,omitempty"`
	Mouse *bool  `json:"mouse,omitempty"`
}

// CommonFile returns the path of the common file: config/common.<extension> next to the
// executable. The file does not have to exist.
func CommonFile() (string, error) {
	dir, err := AppDir("") // the configuration folder itself
	if err != nil {
		return "", err
	}
	return Find(dir, commonName)
}

// LoadCommon reads the common file. A missing file is not an error.
func LoadCommon() (Common, error) {
	path, err := CommonFile()
	if err != nil {
		return Common{}, err
	}
	return readCommon(path)
}

func readCommon(path string) (Common, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Common{}, nil
	}
	if err != nil {
		return Common{}, err
	}
	if data, err = ToJSON(data, FormatOf(path)); err != nil {
		return Common{}, fmt.Errorf("%s: %w", path, err)
	}
	var c Common
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Common{}, fmt.Errorf("%s: %w", path, err)
	}
	if c.Theme != "" && !theme.Valid(c.Theme) {
		return Common{}, fmt.Errorf("%s: theme must be one of %s, not %q", path, strings.Join(theme.Names(), ", "), c.Theme)
	}
	return c, nil
}
