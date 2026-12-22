package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/usercmd"
)

// customPrefix marks a palette item that is a custom command. The rest of the key is the index in the configuration.
const customPrefix = "cmd:"

const (
	userCmdTimeout = 10 * time.Minute
	userOutLines   = 15
	userOutChars   = 1500
)

// userCmdMsg ends a custom command.
type userCmdMsg struct {
	id   int
	name string
	out  string
	err  error
}

// paletteItems returns the commands of the palette: all key bindings, then the custom commands.
func (a *App) paletteItems() []config.Binding {
	items := a.keys.PaletteItems()
	for i, c := range a.cfg.Commands {
		items = append(items, config.Binding{
			Keys: []string{customPrefix + strconv.Itoa(i)}, Key: "run", Help: c.Name + ":  " + oneLine(c.Command),
		})
	}
	return items
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// customIndex returns the index of the custom command that a palette item stands for.
func customIndex(b config.Binding) (int, bool) {
	if len(b.Keys) == 0 || !strings.HasPrefix(b.Keys[0], customPrefix) {
		return 0, false
	}
	i, err := strconv.Atoi(strings.TrimPrefix(b.Keys[0], customPrefix))
	return i, err == nil
}

// userEnv returns the variables for a custom command: the root folder and the selected commit, branch and file.
func (a *App) userEnv() []string {
	hash, branch, file := "", "", ""
	if a.mode == modeChanges {
		branch = a.work.status.Branch
		if _, e, _, ok := a.workTarget(); ok {
			file = e.Path
		}
	} else {
		if len(a.commits) > 0 {
			hash = a.commits[min(a.commitsList.cursor, len(a.commits)-1)].Hash
		}
		if h, ok := a.headRef(); ok {
			branch = h.Name
		}
		if len(a.files) > 0 && a.detailHash != "" {
			file = a.files[min(a.filesList.cursor, len(a.files)-1)].Path
		}
	}
	return []string{"GITLANE_ROOT=" + a.repo.Root(), "GITLANE_HASH=" + hash, "GITLANE_BRANCH=" + branch, "GITLANE_FILE=" + file}
}

// runCustom runs the custom command with this index. The first run of a command in a session asks for confirmation.
func (a *App) runCustom(i int) tea.Cmd {
	if i < 0 || i >= len(a.cfg.Commands) {
		a.status = "This custom command does not exist any more."
		return nil
	}
	c := a.cfg.Commands[i]
	if a.cmdOK[c.Command] {
		return a.startUser(c)
	}
	text := fmt.Sprintf("Run this command with %s in\n%s\n\n  %s\n\nThe environment has GITLANE_ROOT, GITLANE_HASH, GITLANE_BRANCH and GITLANE_FILE.\nThe program asks only once for each command in a session.",
		usercmd.Shell(), a.repo.Root(), c.Command)
	a.modal = newConfirm("Run custom command: "+c.Name, text, func() tea.Cmd {
		if a.cmdOK == nil {
			a.cmdOK = map[string]bool{}
		}
		a.cmdOK[c.Command] = true
		return a.startUser(c)
	})
	return nil
}

func (a *App) startUser(c config.Command) tea.Cmd {
	a.opSeq++
	id := a.opSeq
	ch := make(chan tea.Msg, 1)
	ctx, cancel := context.WithTimeout(context.Background(), userCmdTimeout)
	a.modal = &modal{kind: modalProgress, title: c.Name, id: id, ch: ch, cancel: cancel}
	a.modal.addLine("Running: " + oneLine(c.Command))
	root, env := a.repo.Root(), a.userEnv()
	go func() {
		defer cancel()
		out, err := usercmd.Run(ctx, root, c.Command, env)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		ch <- userCmdMsg{id: id, name: c.Name, out: out, err: err}
	}()
	return waitMsg(ch)
}

// tail keeps the last lines of the output of a command.
func tail(s string) string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	lines := strings.Split(s, "\n")
	cut := false
	if len(lines) > userOutLines {
		lines, cut = lines[len(lines)-userOutLines:], true
	}
	s = strings.Join(lines, "\n")
	if r := []rune(s); len(r) > userOutChars {
		s, cut = string(r[len(r)-userOutChars:]), true
	}
	if cut {
		s = "…\n" + s
	}
	return s
}

func (a *App) onUserCmd(msg userCmdMsg) tea.Cmd {
	if m := a.modal; m != nil && m.kind == modalProgress && m.id == msg.id {
		a.modal = nil
	}
	out := tail(msg.out)
	switch {
	case errors.Is(msg.err, context.Canceled):
		a.status = msg.name + ": canceled"
	case errors.Is(msg.err, context.DeadlineExceeded):
		a.modal = newMessage(msg.name+": timeout", "The command ran longer than "+userCmdTimeout.String()+" and was stopped.\n\n"+out)
	case msg.err != nil:
		a.modal = newMessage(msg.name+": failed", msg.err.Error()+"\n\n"+out)
	case out != "":
		a.modal = newMessage(msg.name+": done", out)
	default:
		a.status = msg.name + ": done"
	}
	// The command can change the repository.
	return tea.Batch(a.refreshWork(), a.reload())
}
