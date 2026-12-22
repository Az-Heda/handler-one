//go:build !windows

package sshclient

// prepareConsole does nothing. Only the Windows console needs setup.
func prepareConsole() func() { return func() {} }
