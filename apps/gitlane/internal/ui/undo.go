package ui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/gitlane/internal/git"
)

// undoPlanMsg carries the result of PlanUndo. repo tells which repository made it.
type undoPlanMsg struct {
	repo git.Client
	plan git.UndoPlan
	err  error
}

// undo reads the reflog and asks for confirmation. The key works in both views.
func (a *App) undo() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		p, err := repo.PlanUndo(context.Background())
		return undoPlanMsg{repo: repo, plan: p, err: err}
	}
}

func (a *App) onUndoPlan(msg undoPlanMsg) {
	if msg.repo != a.repo || a.modal != nil {
		return // the user opened another repository or dialog meanwhile
	}
	if msg.err != nil {
		a.modal = newMessage("Cannot undo", msg.err.Error())
		return
	}
	p := msg.plan
	text := fmt.Sprintf("Undo the last operation?\n\n%s\n\n%s\n\nCommand: %s", p.Entry.Message, p.Summary, p.Command())
	a.modal = newConfirm("Undo", text, func() tea.Cmd {
		return a.runOp("undo", true, func(ctx context.Context) error { return a.repo.Undo(ctx, p) })
	})
}

func shortRef(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}

// openReword opens the message dialog for a commit. The full message loads in the background.
func (a *App) openReword(c git.Commit) tea.Cmd {
	m, cmd := newCommitModal(false, c.Subject)
	m.reword = c.Hash
	m.title = "Reword " + c.ShortHash()
	a.modal = m
	repo, hash := a.repo, c.Hash
	return tea.Batch(cmd, func() tea.Msg {
		s, err := repo.CommitMessage(context.Background(), hash)
		return headMessageMsg{hash: hash, msg: s, err: err}
	})
}

// onMessageLoaded puts a loaded commit message into the open commit dialog.
func (a *App) onMessageLoaded(msg headMessageMsg) {
	m := a.modal
	if m == nil || m.kind != modalCommit {
		return
	}
	switch {
	case msg.hash != "" && m.reword == msg.hash:
		// Keep what the user typed while the message loaded.
		if msg.err == nil && m.area.Value() == m.prev {
			m.area.SetValue(msg.msg)
			m.prev = msg.msg
		} else if msg.err != nil {
			m.errMsg = msg.err.Error()
		}
	case msg.hash == "" && m.amend && m.reword == "":
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return
		}
		m.area.SetValue(msg.msg)
		m.prev = msg.msg
	}
}
