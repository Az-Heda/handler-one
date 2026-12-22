package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	shared "handler-one/shared/config"
)

// parseDocument reads the content of a configuration file as a YAML tree, which the schema
// checks. The extension of path gives the format: .json, .toml, else YAML. An empty file
// gives a node of kind 0. Errors in TOML files have no line numbers.
func parseDocument(path string, data []byte) (yaml.Node, error) {
	var doc yaml.Node
	toml := shared.FormatOf(path) == shared.TOML
	switch {
	case toml:
		var err error
		if data, err = shared.ToJSON(data, shared.TOML); err != nil {
			return doc, err
		}
	case strings.EqualFold(filepath.Ext(path), ".json"):
		// YAML also reads JSON and keeps the line numbers, but it accepts more than JSON.
		if len(bytes.TrimSpace(data)) > 0 && !json.Valid(data) {
			return doc, errors.New("the file is not valid JSON")
		}
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return doc, errors.New(yamlMessage(err))
	}
	if toml {
		clearLines(&doc) // the lines are those of the converted text
	}
	return doc, nil
}

func clearLines(n *yaml.Node) {
	n.Line = 0
	for _, c := range n.Content {
		clearLines(c)
	}
}

// encodeDocument writes the tree in the format of path. Only YAML keeps the comments.
func encodeDocument(path string, doc *yaml.Node) ([]byte, error) {
	f := shared.FormatOf(path)
	if f == shared.TOML || strings.EqualFold(filepath.Ext(path), ".json") {
		var tree map[string]any
		if err := doc.Decode(&tree); err != nil {
			return nil, err
		}
		return shared.Marshal(tree, f)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
