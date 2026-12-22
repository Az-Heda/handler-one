package app

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/keymap"
	"handler-one/apps/postcli/internal/ui/mouse"
)

// helpEntry is a clickable item of the help bar.
type helpEntry struct {
	action keymap.Action
	label  string
	x, w   int
}

var helpShort = map[keymap.Action]string{
	keymap.Send: "send", keymap.Save: "save", keymap.Search: "find", keymap.SwitchEnv: "env",
	keymap.ToggleSidebar: "sidebar", keymap.FocusNext: "next", keymap.Quit: "quit",
	keymap.TreeNewRequest: "new", keymap.TreeRename: "rename", keymap.TreeDelete: "delete",
	keymap.ContextMenu: "menu", keymap.CopyResponse: "copy", keymap.SaveResponse: "save body",
	keymap.TreeNewFolder: "folder", keymap.NewRequest: "new request", keymap.CloseDoc: "close",
}

// helpActions returns the actions of the help bar for the focus. The first ones are dropped last
// on a narrow terminal, except Quit, which is the very last.
func (m *Model) helpActions() []keymap.Action {
	var list []keymap.Action
	switch m.focus {
	case fSidebar:
		list = []keymap.Action{keymap.TreeNewRequest, keymap.TreeRename, keymap.TreeDelete, keymap.ContextMenu}
	case fRespBody:
		list = []keymap.Action{keymap.CopyResponse, keymap.SaveResponse}
	case fDocTabs:
		list = []keymap.Action{keymap.CloseDoc, keymap.ContextMenu}
	}
	list = append(list, keymap.Send, keymap.Save, keymap.Search, keymap.SwitchEnv, keymap.ToggleSidebar, keymap.FocusNext)
	seen := map[keymap.Action]bool{}
	out := list[:0:0]
	for _, a := range list {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	return append(out, keymap.Quit)
}

// helpEntries computes the text and the position of each help bar item.
func (m *Model) helpEntries() []helpEntry {
	var list []helpEntry
	for _, a := range m.helpActions() {
		key := m.keys.FirstKey(a)
		if key == "" {
			continue
		}
		label := key + " " + helpShort[a]
		list = append(list, helpEntry{action: a, label: label, w: ansi.StringWidth(label)})
	}
	total := func() int {
		t := 1
		for i, e := range list {
			if i > 0 {
				t += 2
			}
			t += e.w
		}
		return t
	}
	for total() > m.w {
		drop := -1
		for i := len(list) - 1; i >= 0; i-- {
			if list[i].action != keymap.Quit {
				drop = i
				break
			}
		}
		if drop < 0 {
			break
		}
		list = append(list[:drop], list[drop+1:]...)
	}
	x := 1
	for i := range list {
		list[i].x = x
		x += list[i].w + 2
	}
	return list
}

func (m *Model) renderHelp() string {
	keyStyle := lipgloss.NewStyle().Foreground(m.th.HelpKey).Background(m.th.HelpBG)
	descStyle := lipgloss.NewStyle().Foreground(m.th.Muted).Background(m.th.HelpBG)
	bg := lipgloss.NewStyle().Background(m.th.HelpBG)

	var b strings.Builder
	b.WriteString(bg.Render(" "))
	used := 1
	for i, e := range m.helpEntries() {
		if i > 0 {
			b.WriteString(bg.Render("  "))
			used += 2
		}
		key, desc, _ := strings.Cut(e.label, " ")
		b.WriteString(keyStyle.Render(key) + descStyle.Render(" "+desc))
		used += e.w
		m.zones.Add("help:"+string(e.action), mouse.Rect{X: e.x, Y: m.lay.Help.Y, W: e.w, H: 1})
	}
	if pad := m.w - used; pad > 0 {
		b.WriteString(bg.Render(strings.Repeat(" ", pad)))
	}
	return b.String()
}
