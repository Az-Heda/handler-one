package ui

import (
	"strings"
	"testing"
)

func TestCommandLineMatches(t *testing.T) {
	a := newApp(t, makeRepo(3))
	press(a, ":")
	if a.modal == nil || a.modal.kind != modalCommand {
		t.Fatal(": does not open the command line")
	}
	first := func(query string) string {
		a.modal.input.SetValue(query)
		a.matchCommands()
		if len(a.modal.shown) == 0 {
			return ""
		}
		return a.commandName(a.modal.shown[0])
	}
	for query, want := range map[string]string{
		"b": "new_branch", "p": "pop", "P": "push", "new_branch": "new_branch",
		"new br": "new_branch", "force": "force_push", "zzz": "",
	} {
		if got := first(query); got != want {
			t.Errorf("%q: first match %q, want %q", query, got, want)
		}
	}
	first("branch")
	var names []string
	for _, b := range a.modal.shown {
		names = append(names, a.commandName(b))
	}
	for _, want := range []string{"new_branch", "delete", "rename"} {
		if !strings.Contains(" "+strings.Join(names, " ")+" ", " "+want+" ") {
			t.Errorf("branch does not list %s: %v", want, names)
		}
	}
	// The line is at the bottom and the view keeps its height.
	a.modal.input.SetValue("branch")
	lines := strings.Split(view(a), "\n")
	if len(lines) != 36 || !strings.HasPrefix(lines[len(lines)-1], ":branch") {
		t.Errorf("%d lines, last %q", len(lines), lines[len(lines)-1])
	}
	press(a, "esc")
	if a.modal != nil {
		t.Error("esc does not close")
	}
}

func TestCommandLineRuns(t *testing.T) {
	a := newApp(t, makeRepo(3))
	press(a, ":")
	typeText(a, "help")
	press(a, "enter")
	if a.modal != nil || !a.showHelp {
		t.Error("the command did not run")
	}
}

func TestCommandOnly(t *testing.T) {
	a := newApp(t, makeRepo(3))
	a.cfg.CommandOnly = true
	for _, k := range []string{"b", "q", "?", "w", ",", "P"} {
		press(a, k)
		if a.modal != nil || a.screen != nil || a.showHelp || a.mode != modeHistory || a.status != commandOnlyHint {
			t.Fatalf("%q did something: status %q", k, a.status)
		}
	}
	press(a, "j")
	if a.commitsList.cursor != 1 {
		t.Error("movement keys must work")
	}
	// A command runs although its key is off.
	press(a, ":")
	typeText(a, "settings")
	press(a, "enter")
	if a.screen == nil || a.screen.kind != screenSettings {
		t.Errorf("settings command did not run: %q", a.status)
	}
}
