package components

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"

	"handler-one/apps/postcli/internal/ui/theme"
)

// BodyKind tells how a response body is colored.
type BodyKind int

// Body kinds for display.
const (
	BodyPlain BodyKind = iota
	BodyJSONKind
	BodyMarkupKind
	BodyBinaryKind
)

// PrettyBody formats a response body as lines for display.
// JSON is indented. XML on a single line is indented. Binary data gives one info line.
func PrettyBody(contentType string, body []byte) ([]string, BodyKind) {
	return PrettyBodyWith(contentType, body, BodyOptions{AutoFormat: true})
}

// BodyOptions changes how a body is shown.
type BodyOptions struct {
	AutoFormat bool // indent JSON and XML
	Hex        bool // show binary data as a hex dump
}

// maxHexBytes is the size of the part of a binary body that the hex dump shows.
const maxHexBytes = 64 << 10

// HexDump formats data like "hexdump -C". It stops after maxHexBytes bytes.
func HexDump(data []byte) []string {
	cut := len(data) > maxHexBytes
	if cut {
		data = data[:maxHexBytes]
	}
	var out []string
	for i := 0; i < len(data); i += 16 {
		end := min(i+16, len(data))
		var hex, asc strings.Builder
		for j := i; j < i+16; j++ {
			if j < end {
				fmt.Fprintf(&hex, "%02x ", data[j])
				if data[j] >= 32 && data[j] < 127 {
					asc.WriteByte(data[j])
				} else {
					asc.WriteByte('.')
				}
			} else {
				hex.WriteString("   ")
			}
			if j == i+7 {
				hex.WriteByte(' ')
			}
		}
		out = append(out, fmt.Sprintf("%08x  %s |%s|", i, hex.String(), asc.String()))
	}
	if cut {
		out = append(out, "", fmt.Sprintf("… the dump shows the first %d bytes.", maxHexBytes))
	}
	return out
}

// PrettyBodyWith is PrettyBody with options.
func PrettyBodyWith(contentType string, body []byte, opt BodyOptions) ([]string, BodyKind) {
	if len(body) == 0 {
		return nil, BodyPlain
	}
	if bytes.IndexByte(body, 0) >= 0 || !utf8.Valid(body) {
		if opt.Hex {
			return HexDump(body), BodyBinaryKind
		}
		return []string{fmt.Sprintf("[binary data, %d bytes] Press the save key to write it to a file.", len(body))}, BodyBinaryKind
	}
	ct := strings.ToLower(contentType)
	trimmed := bytes.TrimSpace(body)
	kind := BodyPlain
	text := string(body)

	switch {
	case strings.Contains(ct, "json") || (len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid(trimmed)):
		var out bytes.Buffer
		if json.Valid(trimmed) {
			kind = BodyJSONKind
			if opt.AutoFormat && json.Indent(&out, trimmed, "", "  ") == nil {
				text = out.String()
			}
		}
	case strings.Contains(ct, "xml") || strings.Contains(ct, "html") || (len(trimmed) > 0 && trimmed[0] == '<'):
		kind = BodyMarkupKind
		if opt.AutoFormat && strings.Contains(ct, "xml") && strings.Count(text, "\n") <= 1 {
			if p, ok := indentXML(trimmed); ok {
				text = p
			}
		}
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\t", "    ")
	return strings.Split(strings.TrimRight(text, "\n"), "\n"), kind
}

func indentXML(data []byte) (string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	enc.Indent("", "  ")
	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", false
		}
		if cd, ok := tok.(xml.CharData); ok && len(bytes.TrimSpace(cd)) == 0 {
			continue
		}
		if err := enc.EncodeToken(tok); err != nil {
			return "", false
		}
	}
	if err := enc.Flush(); err != nil {
		return "", false
	}
	return out.String(), true
}

// ColorFunc colors one visible piece of a line.
type ColorFunc func(line string, th theme.Theme) string

// ColorFor returns the color function of a body kind.
func ColorFor(k BodyKind) ColorFunc {
	switch k {
	case BodyJSONKind:
		return ColorJSON
	case BodyMarkupKind:
		return ColorMarkup
	}
	return ColorPlain
}

// ColorPlain colors a line with the text color.
func ColorPlain(line string, th theme.Theme) string {
	return lipgloss.NewStyle().Foreground(th.Text).Render(line)
}

// ColorJSON colors one line of indented JSON.
func ColorJSON(line string, th theme.Theme) string {
	rs := []rune(line)
	var b strings.Builder
	text := lipgloss.NewStyle().Foreground(th.Text)
	key := lipgloss.NewStyle().Foreground(th.JSONKey)
	str := lipgloss.NewStyle().Foreground(th.JSONStr)
	num := lipgloss.NewStyle().Foreground(th.JSONNum)
	lit := lipgloss.NewStyle().Foreground(th.JSONLit)
	for i := 0; i < len(rs); {
		r := rs[i]
		switch {
		case r == '"':
			j := i + 1
			for j < len(rs) && rs[j] != '"' {
				if rs[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j+1, len(rs))
			k := j
			for k < len(rs) && rs[k] == ' ' {
				k++
			}
			if k < len(rs) && rs[k] == ':' {
				b.WriteString(key.Render(string(rs[i:j])))
			} else {
				b.WriteString(str.Render(string(rs[i:j])))
			}
			i = j
		case r == '-' || (r >= '0' && r <= '9'):
			j := i + 1
			for j < len(rs) && strings.ContainsRune("0123456789.eE+-", rs[j]) {
				j++
			}
			b.WriteString(num.Render(string(rs[i:j])))
			i = j
		case r >= 'a' && r <= 'z':
			j := i
			for j < len(rs) && rs[j] >= 'a' && rs[j] <= 'z' {
				j++
			}
			word := string(rs[i:j])
			if word == "true" || word == "false" || word == "null" {
				b.WriteString(lit.Render(word))
			} else {
				b.WriteString(text.Render(word))
			}
			i = j
		default:
			j := i + 1
			for j < len(rs) && !strings.ContainsRune(`"-0123456789abcdefghijklmnopqrstuvwxyz`, rs[j]) {
				j++
			}
			b.WriteString(text.Render(string(rs[i:j])))
			i = j
		}
	}
	return b.String()
}

// ColorMarkup colors the tags of one line of XML or HTML.
func ColorMarkup(line string, th theme.Theme) string {
	text := lipgloss.NewStyle().Foreground(th.Text)
	tag := lipgloss.NewStyle().Foreground(th.Tag)
	var b strings.Builder
	rest := line
	for len(rest) > 0 {
		open := strings.IndexByte(rest, '<')
		if open < 0 {
			b.WriteString(text.Render(rest))
			break
		}
		if open > 0 {
			b.WriteString(text.Render(rest[:open]))
		}
		end := strings.IndexByte(rest[open:], '>')
		if end < 0 {
			b.WriteString(tag.Render(rest[open:]))
			break
		}
		b.WriteString(tag.Render(rest[open : open+end+1]))
		rest = rest[open+end+1:]
	}
	return b.String()
}

// ColorHeader colors a "Name: value" line.
func ColorHeader(line string, th theme.Theme) string {
	name, value, ok := strings.Cut(line, ": ")
	if !ok {
		return ColorPlain(line, th)
	}
	return lipgloss.NewStyle().Foreground(th.JSONKey).Render(name+": ") + lipgloss.NewStyle().Foreground(th.Text).Render(value)
}

// IsBinary reports whether data is binary: it has a NUL byte or it is not valid UTF-8.
func IsBinary(data []byte) bool {
	return bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data)
}
