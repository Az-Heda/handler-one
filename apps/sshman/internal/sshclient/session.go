package sshclient

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/muesli/cancelreader"
	"golang.org/x/crypto/ssh"
	"golang.org/x/term"

	"handler-one/apps/sshman/internal/model"
)

const (
	dialTimeout  = 15 * time.Second
	resizePeriod = 250 * time.Millisecond
	defaultCols  = 80
	defaultRows  = 24
)

// session implements Session with golang.org/x/crypto/ssh.
type session struct {
	conn       model.Connection
	password   string
	knownHosts string

	stdin     io.Reader
	stdout    io.Writer
	stderr    io.Writer
	connected atomic.Bool
}

// SetStdin implements tea.ExecCommand.
func (s *session) SetStdin(r io.Reader) { s.stdin = r }

// SetStdout implements tea.ExecCommand.
func (s *session) SetStdout(w io.Writer) { s.stdout = w }

// SetStderr implements tea.ExecCommand.
func (s *session) SetStderr(w io.Writer) { s.stderr = w }

// Connected implements Session.
func (s *session) Connected() bool { return s.connected.Load() }

// Run implements tea.ExecCommand. It connects, opens a shell with a PTY and
// waits until the shell ends. Bubble Tea gives the terminal to this method.
func (s *session) Run() error {
	out := s.stdout
	if out == nil {
		out = os.Stdout
	}
	prompter := &Terminal{In: os.Stdin, Out: out}

	addr := net.JoinHostPort(s.conn.Host, strconv.Itoa(s.conn.Port))
	fmt.Fprintf(out, "Connecting to %s@%s ...\r\n", s.conn.User, addr)

	auth, cleanup, err := authMethods(s.conn, s.password, prompter)
	if err != nil {
		return err
	}
	defer cleanup()
	hostKey, err := HostKeyCallback(s.knownHosts, prompter)
	if err != nil {
		return err
	}
	client, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{
		User:            s.conn.User,
		Auth:            auth,
		HostKeyCallback: hostKey,
		Timeout:         dialTimeout,
	})
	if err != nil {
		return fmt.Errorf("connect to %s: %w", addr, err)
	}
	defer client.Close()
	s.connected.Store(true)

	sess, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("open session: %w", err)
	}
	defer sess.Close()
	return s.shell(sess, out)
}

// shell runs an interactive shell with a PTY on sess.
func (s *session) shell(sess *ssh.Session, out io.Writer) error {
	in := os.Stdin
	inFd, outFd := int(in.Fd()), int(os.Stdout.Fd())
	if !term.IsTerminal(inFd) {
		return errors.New("the standard input is not a terminal")
	}

	restoreConsole := prepareConsole()
	defer restoreConsole()

	cols, rows := terminalSize(outFd)
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := sess.RequestPty(terminalName(), rows, cols, modes); err != nil {
		return fmt.Errorf("request PTY: %w", err)
	}

	state, err := term.MakeRaw(inFd)
	if err != nil {
		return fmt.Errorf("set raw mode: %w", err)
	}
	defer term.Restore(inFd, state)

	sess.Stdout = out
	if s.stderr != nil {
		sess.Stderr = s.stderr
	} else {
		sess.Stderr = out
	}
	stopInput, err := forwardInput(sess, s.stdin)
	if err != nil {
		return err
	}
	defer stopInput()

	if err := sess.Shell(); err != nil {
		return fmt.Errorf("start shell: %w", err)
	}
	done := make(chan struct{})
	defer close(done)
	go watchResize(sess, outFd, cols, rows, done)

	return ignoreExit(sess.Wait())
}

// forwardInput copies the terminal input to the remote shell. The copy uses a
// reader that can be cancelled. Without it, the copy would stay blocked on
// the input after the session ends and would take the next key press that
// belongs to the interface.
func forwardInput(sess *ssh.Session, in io.Reader) (stop func(), err error) {
	if in == nil {
		in = os.Stdin
	}
	pipe, err := sess.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open input pipe: %w", err)
	}
	cr, err := cancelreader.NewReader(in)
	if err != nil {
		return nil, fmt.Errorf("open cancellable input: %w", err)
	}
	go func() {
		_, _ = io.Copy(pipe, cr)
		_ = pipe.Close()
	}()
	return func() {
		cr.Cancel()
		_ = cr.Close()
	}, nil
}

// watchResize sends the new terminal size to the server. It polls the size,
// because Windows has no resize signal.
func watchResize(sess *ssh.Session, fd, cols, rows int, done <-chan struct{}) {
	t := time.NewTicker(resizePeriod)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			c, r := terminalSize(fd)
			if c != cols || r != rows {
				cols, rows = c, r
				_ = sess.WindowChange(rows, cols)
			}
		}
	}
}

func terminalSize(fd int) (cols, rows int) {
	cols, rows, err := term.GetSize(fd)
	if err != nil || cols <= 0 || rows <= 0 {
		return defaultCols, defaultRows
	}
	return cols, rows
}

func terminalName() string {
	if t := os.Getenv("TERM"); t != "" {
		return t
	}
	return "xterm-256color"
}

// ignoreExit hides the exit status of the remote shell. A shell that ends
// with a non-zero status is a normal end of the session.
func ignoreExit(err error) error {
	var exit *ssh.ExitError
	var missing *ssh.ExitMissingError
	if errors.As(err, &exit) || errors.As(err, &missing) {
		return nil
	}
	return err
}
