package sshclient

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// Prompter asks the user questions during the connection. During a session
// the terminal belongs to the SSH client, so the questions use it directly.
type Prompter interface {
	// Confirm asks a yes/no question. Only the answer "yes" gives true.
	Confirm(question string) (bool, error)
	// Secret asks for a value and does not show the typed characters.
	Secret(prompt string) (string, error)
}

// Terminal is the Prompter that uses a terminal.
type Terminal struct {
	In  *os.File  // The terminal input.
	Out io.Writer // The terminal output.
}

// Confirm implements Prompter.
func (t *Terminal) Confirm(question string) (bool, error) {
	fmt.Fprintf(t.Out, "%s (yes/no): ", strings.ReplaceAll(question, "\n", "\r\n"))
	line, err := readLine(t.In)
	fmt.Fprint(t.Out, "\r\n")
	if err != nil {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(line), "yes"), nil
}

// Secret implements Prompter.
func (t *Terminal) Secret(prompt string) (string, error) {
	fmt.Fprint(t.Out, prompt)
	b, err := term.ReadPassword(int(t.In.Fd()))
	fmt.Fprint(t.Out, "\r\n")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// readLine reads one line. It reads one byte at a time, so it does not take
// input that belongs to the session after the line.
func readLine(r io.Reader) (string, error) {
	var sb strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				return sb.String(), nil
			}
			if buf[0] != '\r' {
				sb.WriteByte(buf[0])
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) && sb.Len() > 0 {
				return sb.String(), nil
			}
			return "", err
		}
	}
}
