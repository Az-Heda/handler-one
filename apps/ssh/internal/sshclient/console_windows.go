//go:build windows

package sshclient

import (
	"os"

	"golang.org/x/sys/windows"
)

// prepareConsole turns on the virtual terminal modes of the Windows console.
// With them, the console sends key presses (arrows, function keys) as escape
// sequences and shows the escape sequences that the server sends.
// It returns a function that restores the previous modes.
func prepareConsole() func() {
	in := windows.Handle(os.Stdin.Fd())
	out := windows.Handle(os.Stdout.Fd())

	var inMode, outMode uint32
	inOK := windows.GetConsoleMode(in, &inMode) == nil
	outOK := windows.GetConsoleMode(out, &outMode) == nil
	if inOK {
		_ = windows.SetConsoleMode(in, inMode|windows.ENABLE_VIRTUAL_TERMINAL_INPUT)
	}
	if outOK {
		_ = windows.SetConsoleMode(out, outMode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	}
	return func() {
		if inOK {
			_ = windows.SetConsoleMode(in, inMode)
		}
		if outOK {
			_ = windows.SetConsoleMode(out, outMode)
		}
	}
}
