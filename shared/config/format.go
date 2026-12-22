package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// Format is the syntax of a configuration file.
type Format int

// The supported formats.
const (
	JSON Format = iota
	YAML
	TOML
)

// extensions lists the file extensions that Find looks for. The first one is for new files.
var extensions = []string{".yaml", ".yml", ".json", ".toml"}

// FormatOf returns the format of a file from its extension. A file with another extension,
// or without one, is JSON.
func FormatOf(path string) Format {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		return YAML
	case ".toml":
		return TOML
	}
	return JSON
}

// Find returns the file name.<extension> in dir. If there is no such file, it returns the path
// of the YAML file, which does not exist. It is an error if there is more than one file.
func Find(dir, name string) (string, error) {
	var found []string
	for _, ext := range extensions {
		p := filepath.Join(dir, name+ext)
		_, err := os.Stat(p)
		switch {
		case err == nil:
			found = append(found, filepath.Base(p))
		case !errors.Is(err, os.ErrNotExist):
			return "", err
		}
	}
	switch len(found) {
	case 0:
		return filepath.Join(dir, name+extensions[0]), nil
	case 1:
		return filepath.Join(dir, found[0]), nil
	}
	return "", fmt.Errorf("more than one configuration file in %s: %s (keep only one)", dir, strings.Join(found, ", "))
}

// ToJSON converts the content of a configuration file to JSON. The application then reads all
// formats with one JSON decoder, so field names and checks are the same for each format.
// JSON content is returned without a change.
func ToJSON(data []byte, f Format) ([]byte, error) {
	var v any
	switch f {
	case JSON:
		return data, nil
	case YAML:
		var err error
		if v, err = readYAML(data); err != nil {
			return nil, err
		}
	case TOML:
		m := map[string]any{}
		if err := toml.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("toml: %w", err)
		}
		v = m
	}
	if v == nil { // an empty file
		v = map[string]any{}
	}
	return json.Marshal(v)
}

func readYAML(data []byte) (any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil
		}
		return nil, err
	}
	var next yaml.Node
	if err := dec.Decode(&next); !errors.Is(err, io.EOF) {
		return nil, errors.New("yaml: the file must hold one document")
	}
	keepDates(&doc)
	var v any
	if err := doc.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// keepDates keeps a value such as 2006-01-02 as text. Without this, YAML reads it as a time.
func keepDates(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode && n.Tag == "!!timestamp" {
		n.Tag = "!!str"
	}
	for _, c := range n.Content {
		keepDates(c)
	}
}

// Marshal writes v in the format f. The field names come from the json tags of v.
func Marshal(v any, f Format) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	if f == JSON {
		return append(data, '\n'), nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var tree any
	if err := dec.Decode(&tree); err != nil {
		return nil, err
	}
	tree = plain(tree)
	if f == YAML {
		return yaml.Marshal(tree)
	}
	return toml.Marshal(tree)
}

// plain converts JSON numbers to Go numbers and removes null values, which TOML cannot hold.
func plain(v any) any {
	switch t := v.(type) {
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i
		}
		f, _ := t.Float64()
		return f
	case map[string]any:
		for k, e := range t {
			if e == nil {
				delete(t, k)
				continue
			}
			t[k] = plain(e)
		}
	case []any:
		for i, e := range t {
			t[i] = plain(e)
		}
	}
	return v
}
