// Package config holds settings and key bindings.
package config

// Binding is one key binding with its help text.
type Binding struct {
	Keys  []string
	Key   string // text shown in help
	Help  string
	Short string // short text for the help bar; Help is used if empty
	// Screen marks a key that works only inside a full-screen view (rebase editor, conflict view).
	// The command palette does not list these keys.
	Screen bool
}

// Label returns the text for the help bar.
func (b Binding) Label() string {
	if b.Short != "" {
		return b.Short
	}
	return b.Help
}

// Matches reports whether the key string (from tea.KeyPressMsg.String) matches.
func (b Binding) Matches(s string) bool {
	for _, k := range b.Keys {
		if k == s {
			return true
		}
	}
	return false
}

// KeyMap lists all key bindings of the application.
type KeyMap struct {
	Quit        Binding
	Help        Binding
	NextPane    Binding
	PrevPane    Binding
	Up          Binding
	Down        Binding
	Left        Binding
	Right       Binding
	PageUp      Binding
	PageDown    Binding
	Top         Binding
	Bottom      Binding
	Enter       Binding
	Refresh     Binding
	Mode        Binding
	Stage       Binding
	StageAll    Binding
	UnstageAll  Binding
	Discard     Binding
	Commit      Binding
	Amend       Binding
	Stash       Binding
	Apply       Binding
	Pop         Binding
	NextHunk    Binding
	PrevHunk    Binding
	StageHunk   Binding
	Esc         Binding
	Checkout    Binding
	NewBranch   Binding
	Rename      Binding
	Delete      Binding
	Merge       Binding
	SetUpstream Binding
	Tag         Binding
	CherryPick  Binding
	Revert      Binding
	Fetch       Binding
	Pull        Binding
	Push        Binding
	ForcePush   Binding
	Abort       Binding

	Rebase          Binding
	InteractiveBase Binding
	Reset           Binding
	Reword          Binding
	Undo            Binding
	Filter          Binding
	Jump            Binding
	Pin             Binding
	Compare         Binding
	IgnoreSpace     Binding
	StageLines      Binding
	Reflog          Binding
	FileHistory     Binding
	Blame           Binding
	Search          Binding
	SideBySide      Binding
	Submodules      Binding
	Continue        Binding
	Skip            Binding
	Palette         Binding
	CommandLine     Binding
	Settings        Binding
	Projects        Binding
	Layouts         Binding

	TodoPick   Binding
	TodoSquash Binding
	TodoFixup  Binding
	TodoEdit   Binding
	TodoDrop   Binding
	EditResult Binding
	MoveUp     Binding
	MoveDown   Binding
	UseOurs    Binding
	UseTheirs  Binding
	UseBoth    Binding
	Remove     Binding
	AddItem    Binding
	SetGroup   Binding
	SetName    Binding
	HexInput   Binding
	Confirm    Binding
}

// DefaultKeys returns the default key bindings.
func DefaultKeys() KeyMap {
	return KeyMap{
		Quit:        Binding{Keys: []string{"q", "ctrl+c"}, Key: "q", Help: "quit", Short: "quit"},
		Help:        Binding{Keys: []string{"?"}, Key: "?", Help: "help", Short: "help"},
		NextPane:    Binding{Keys: []string{"tab"}, Key: "tab", Help: "next pane", Short: "pane"},
		PrevPane:    Binding{Keys: []string{"shift+tab"}, Key: "shift+tab", Help: "previous pane"},
		Up:          Binding{Keys: []string{"up", "k"}, Key: "↑/k", Help: "up", Short: "up"},
		Down:        Binding{Keys: []string{"down", "j"}, Key: "↓/j", Help: "down", Short: "down"},
		Left:        Binding{Keys: []string{"left", "h"}, Key: "←/h", Help: "scroll left (diff)"},
		Right:       Binding{Keys: []string{"right", "l"}, Key: "→/l", Help: "scroll right (diff)"},
		PageUp:      Binding{Keys: []string{"pgup", "ctrl+u"}, Key: "pgup", Help: "page up"},
		PageDown:    Binding{Keys: []string{"pgdown", "ctrl+d"}, Key: "pgdn", Help: "page down"},
		Top:         Binding{Keys: []string{"home", "g"}, Key: "home/g", Help: "first line"},
		Bottom:      Binding{Keys: []string{"end", "G"}, Key: "end/G", Help: "last line"},
		Enter:       Binding{Keys: []string{"enter"}, Key: "enter", Help: "jump to commit; open a conflict (changes); open a row (lists)"},
		Refresh:     Binding{Keys: []string{"r"}, Key: "r", Help: "reload"},
		Mode:        Binding{Keys: []string{"w"}, Key: "w", Help: "history / changes", Short: "history/changes"},
		Stage:       Binding{Keys: []string{"space", "s"}, Key: "space", Help: "stage / unstage file or hunk", Short: "stage"},
		StageAll:    Binding{Keys: []string{"A"}, Key: "A", Help: "stage all"},
		UnstageAll:  Binding{Keys: []string{"U"}, Key: "U", Help: "unstage all"},
		Discard:     Binding{Keys: []string{"d"}, Key: "d", Help: "discard file / drop stash"},
		Commit:      Binding{Keys: []string{"c"}, Key: "c", Help: "commit", Short: "commit"},
		Amend:       Binding{Keys: []string{"C"}, Key: "C", Help: "amend last commit (message and staged changes)"},
		Stash:       Binding{Keys: []string{"z"}, Key: "z", Help: "stash changes", Short: "stash"},
		Apply:       Binding{Keys: []string{"a"}, Key: "a", Help: "apply stash"},
		Pop:         Binding{Keys: []string{"p"}, Key: "p", Help: "pop stash"},
		NextHunk:    Binding{Keys: []string{"n", "]"}, Key: "n/]", Help: "next hunk"},
		PrevHunk:    Binding{Keys: []string{"N", "["}, Key: "N/[", Help: "previous hunk"},
		StageHunk:   Binding{Keys: []string{"S"}, Key: "S", Help: "stage / unstage current hunk"},
		Esc:         Binding{Keys: []string{"esc"}, Key: "esc", Help: "back"},
		Checkout:    Binding{Keys: []string{"o"}, Key: "o", Help: "checkout branch, tag or commit", Short: "checkout"},
		NewBranch:   Binding{Keys: []string{"b"}, Key: "b", Help: "new branch here (and switch to it)"},
		Rename:      Binding{Keys: []string{"R"}, Key: "R", Help: "rename local branch"},
		Delete:      Binding{Keys: []string{"D"}, Key: "D", Help: "delete branch or tag"},
		Merge:       Binding{Keys: []string{"m"}, Key: "m", Help: "merge into the current branch"},
		SetUpstream: Binding{Keys: []string{"u"}, Key: "u", Help: "set remote branch as upstream"},
		Tag:         Binding{Keys: []string{"t"}, Key: "t", Help: "tag this commit"},
		CherryPick:  Binding{Keys: []string{"y"}, Key: "y", Help: "cherry-pick this commit"},
		Revert:      Binding{Keys: []string{"v"}, Key: "v", Help: "revert this commit"},
		Fetch:       Binding{Keys: []string{"f"}, Key: "f", Help: "fetch all remotes", Short: "fetch"},
		Pull:        Binding{Keys: []string{"F"}, Key: "F", Help: "pull (mode in settings: ff-only, merge or rebase)", Short: "pull"},
		Push:        Binding{Keys: []string{"P"}, Key: "P", Help: "push", Short: "push"},
		ForcePush:   Binding{Keys: []string{"ctrl+f"}, Key: "ctrl+f", Help: "force push (with lease)"},
		Abort:       Binding{Keys: []string{"x"}, Key: "x", Help: "abort merge, cherry-pick, revert or rebase"},

		Rebase:          Binding{Keys: []string{"B"}, Key: "B", Help: "rebase the current branch onto this branch or commit"},
		InteractiveBase: Binding{Keys: []string{"I"}, Key: "I", Help: "interactive rebase of the commits after this commit"},
		Reset:           Binding{Keys: []string{"e"}, Key: "e", Help: "reset the current branch to this commit"},
		Reword:          Binding{Keys: []string{"W"}, Key: "W", Help: "reword this commit (change only its message)"},
		Filter:          Binding{Keys: []string{"V"}, Key: "V", Help: "filter the graph: hide or show branches, remotes and tags"},
		Jump:            Binding{Keys: []string{"J"}, Key: "J", Help: "jump to HEAD, the upstream, a branch, a tag or a hash"},
		Pin:             Binding{Keys: []string{"*"}, Key: "*", Help: "pin or unpin the selected branch or tag (pinned refs stay on top)"},
		IgnoreSpace:     Binding{Keys: []string{"i"}, Key: "i", Help: "ignore white space in diffs on / off"},
		StageLines:      Binding{Keys: []string{"ctrl+l"}, Key: "ctrl+l", Help: "line mode in the changes view: select lines to stage or unstage"},
		Compare:         Binding{Keys: []string{"="}, Key: "=", Help: "compare: mark a branch or commit, then mark a second one"},
		Undo:            Binding{Keys: []string{"Z"}, Key: "Z", Help: "undo the last operation (from the reflog)"},
		Reflog:          Binding{Keys: []string{"L"}, Key: "L", Help: "reflog (find and recover lost commits)"},
		FileHistory:     Binding{Keys: []string{"H"}, Key: "H", Help: "history of the selected file"},
		Blame:           Binding{Keys: []string{"ctrl+b"}, Key: "ctrl+b", Help: "blame of the selected file"},
		Search:          Binding{Keys: []string{"/"}, Key: "/", Help: "search commits (prefix author: or content:)", Short: "search"},
		SideBySide:      Binding{Keys: []string{"|"}, Key: "|", Help: "side-by-side diff on / off"},
		Submodules:      Binding{Keys: []string{"M"}, Key: "M", Help: "submodule status"},
		Continue:        Binding{Keys: []string{"X"}, Key: "X", Help: "continue merge, cherry-pick, revert or rebase"},
		Skip:            Binding{Keys: []string{"K"}, Key: "K", Help: "skip the current commit of a rebase, cherry-pick or revert"},
		Settings:        Binding{Keys: []string{","}, Key: ",", Help: "settings (layout, view, colors)", Short: "settings"},
		Projects:        Binding{Keys: []string{"ctrl+o"}, Key: "ctrl+o", Help: "projects: add and switch repositories", Short: "projects"},
		Layouts:         Binding{Keys: []string{"ctrl+y"}, Key: "ctrl+y", Help: "layouts: save and load named layouts", Short: "layouts"},
		Palette:         Binding{Keys: []string{"ctrl+p"}, Key: "ctrl+p", Help: "command palette", Short: "commands"},
		CommandLine:     Binding{Keys: []string{":"}, Key: ":", Help: "command line: type a command at the bottom", Short: "command"},

		TodoPick:   Binding{Keys: []string{"p"}, Key: "p", Help: "rebase editor: pick", Screen: true},
		TodoSquash: Binding{Keys: []string{"s"}, Key: "s", Help: "rebase editor: squash into the previous commit", Screen: true},
		TodoFixup:  Binding{Keys: []string{"f"}, Key: "f", Help: "rebase editor: fixup (squash, drop the message)", Screen: true},
		TodoEdit:   Binding{Keys: []string{"e"}, Key: "e", Help: "rebase editor: stop to edit the commit", Screen: true},
		TodoDrop:   Binding{Keys: []string{"d"}, Key: "d", Help: "rebase editor: drop the commit", Screen: true},
		EditResult: Binding{Keys: []string{"m"}, Key: "m", Help: "conflict view: edit the result of this conflict by hand", Screen: true},
		MoveUp:     Binding{Keys: []string{"shift+up", "K"}, Key: "shift+↑/K", Help: "rebase editor: move the commit up", Screen: true},
		MoveDown:   Binding{Keys: []string{"shift+down", "J"}, Key: "shift+↓/J", Help: "rebase editor: move the commit down", Screen: true},
		UseOurs:    Binding{Keys: []string{"o"}, Key: "o", Help: "conflict view: keep the upper side (ours)", Screen: true},
		UseTheirs:  Binding{Keys: []string{"t"}, Key: "t", Help: "conflict view: keep the lower side (theirs)", Screen: true},
		UseBoth:    Binding{Keys: []string{"b"}, Key: "b", Help: "conflict view: keep both sides", Screen: true},
		Remove:     Binding{Keys: []string{"x", "backspace", "delete"}, Key: "x", Help: "settings: reset a color. projects: remove the project. layouts: remove the layout", Screen: true},
		AddItem:    Binding{Keys: []string{"a"}, Key: "a", Help: "projects: add a repository folder. layouts: save the current layout", Screen: true},
		SetGroup:   Binding{Keys: []string{"g"}, Key: "g", Help: "projects: set or clear the group of the project", Screen: true},
		SetName:    Binding{Keys: []string{"n"}, Key: "n", Help: "projects: set or clear the name of the project", Screen: true},
		HexInput:   Binding{Keys: []string{"#"}, Key: "#", Help: "color picker: type a hex color", Screen: true},
		Confirm:    Binding{Keys: []string{"ctrl+s"}, Key: "ctrl+s", Help: "conflict view / rebase editor: apply", Screen: true},
	}
}

// ShortHelp returns the bindings for the help bar.
func (k KeyMap) ShortHelp() []Binding {
	return []Binding{k.NextPane, k.Down, k.Up, k.Checkout, k.Fetch, k.Pull, k.Push, k.Search, k.Mode, k.Projects, k.Palette, k.Help, k.Quit}
}

// WorkHelp returns the bindings for the help bar in the changes view.
func (k KeyMap) WorkHelp() []Binding {
	return []Binding{k.NextPane, k.Stage, k.Commit, k.Stash, k.Push, k.Mode, k.Help, k.Quit}
}

// HelpGroup is a titled list of bindings in the help view.
type HelpGroup struct {
	Title    string
	Bindings []Binding
}

// HelpGroups returns all bindings, grouped for the help view.
func (k KeyMap) HelpGroups() []HelpGroup {
	return []HelpGroup{
		{"Navigation", []Binding{k.NextPane, k.PrevPane, k.Up, k.Down, k.PageUp, k.PageDown, k.Top, k.Bottom,
			k.Left, k.Right, k.Enter, k.Esc, k.Refresh, k.Mode, k.Projects, k.Layouts, k.Settings, k.Palette, k.CommandLine, k.Help, k.Quit}},
		{"Changes view", []Binding{k.Stage, k.StageAll, k.UnstageAll, k.Discard, k.Commit, k.Amend, k.Stash, k.Apply, k.Pop,
			k.NextHunk, k.PrevHunk, k.StageHunk, k.StageLines}},
		{"Branches, tags and commits (history view)", []Binding{k.Checkout, k.NewBranch, k.Rename, k.Delete, k.Merge,
			k.SetUpstream, k.Tag, k.CherryPick, k.Revert, k.Reset, k.Rebase, k.InteractiveBase, k.Reword, k.Pin, k.Compare}},
		{"Remotes", []Binding{k.Fetch, k.Pull, k.Push, k.ForcePush}},
		{"Operation in progress", []Binding{k.Continue, k.Skip, k.Abort}},
		{"Search and history tools", []Binding{k.Search, k.Jump, k.Filter, k.Undo, k.Reflog, k.FileHistory, k.Blame, k.Submodules, k.SideBySide, k.IgnoreSpace}},
		{"Rebase editor, conflict view, settings, projects", []Binding{k.TodoPick, k.TodoSquash, k.TodoFixup, k.TodoEdit, k.TodoDrop,
			k.MoveUp, k.MoveDown, k.UseOurs, k.UseTheirs, k.UseBoth, k.EditResult, k.Confirm, k.Remove, k.AddItem, k.SetGroup, k.SetName, k.HexInput}},
	}
}

// FullHelp returns all bindings.
func (k KeyMap) FullHelp() []Binding {
	var out []Binding
	for _, g := range k.HelpGroups() {
		out = append(out, g.Bindings...)
	}
	return out
}

// PaletteItems returns the bindings that the command palette lists.
// It leaves out cursor movement, pane keys and keys that work only in full-screen views.
func (k KeyMap) PaletteItems() []Binding {
	skip := map[string]bool{}
	for _, b := range []Binding{k.Up, k.Down, k.Left, k.Right, k.PageUp, k.PageDown, k.Top, k.Bottom, k.Esc, k.Enter,
		k.NextPane, k.PrevPane, k.Palette, k.CommandLine} {
		skip[b.Help] = true
	}
	var out []Binding
	for _, b := range k.FullHelp() {
		if !b.Screen && !skip[b.Help] {
			out = append(out, b)
		}
	}
	return out
}
