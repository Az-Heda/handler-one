package ui

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
)

// Opener opens the repository in a folder. The program uses git.Open. Tests can replace it.
type Opener func(ctx context.Context, path string) (git.Client, error)

func defaultOpener(ctx context.Context, path string) (git.Client, error) {
	r, err := git.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// SetConfigPath sets the file where settings and projects are saved.
func (a *App) SetConfigPath(p string) { a.cfgPath = p }

type projectRow struct {
	path    string
	name    string
	exists  bool
	current bool
	group   string // "" = no group
	used    int64  // Unix seconds of the last use, 0 = never
	prefix  string // text before the path (the group)
	suffix  string // text after the path (state and last use)
}

// sortProjects orders the rows: groups by name (case does not matter), projects without a group last.
// Inside a group the mode decides: "name" (case does not matter, then the path), "recent" (last use
// first) or "added". The sort is stable, so equal rows keep the order of addition.
func sortProjects(rows []projectRow, mode string) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.group != b.group {
			if a.group == "" || b.group == "" {
				return b.group == ""
			}
			return strings.ToLower(a.group) < strings.ToLower(b.group)
		}
		switch mode {
		case "name":
			if x, y := strings.ToLower(a.name), strings.ToLower(b.name); x != y {
				return x < y
			}
			return a.path < b.path
		case "recent":
			return a.used > b.used
		}
		return false
	})
}

// groupOf returns the group of a project folder from the configuration.
func (a *App) groupOf(path string) string { return a.cfg.ProjectGroups[path] }

func (a *App) now() time.Time {
	if a.clock != nil {
		return a.clock()
	}
	return time.Now()
}

type projectAddedMsg struct {
	root string
	err  error
}

type projectOpenedMsg struct {
	repo git.Client
	path string
	err  error
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (a *App) refreshProjects() {
	s := a.screen
	if s == nil || s.kind != screenProjects {
		return
	}
	keep := ""
	if len(s.projects) > 0 {
		keep = s.projects[min(s.list.cursor, len(s.projects)-1)].path
	}
	rows := make([]projectRow, 0, len(a.cfg.Projects))
	for _, p := range a.cfg.Projects {
		_, err := os.Stat(p)
		r := projectRow{path: p, name: a.cfg.ProjectName(p), exists: err == nil, current: !a.noRepo && samePath(p, a.repo.Root()), group: a.groupOf(p), used: a.cfg.ProjectUsed[p]}
		if r.group != "" {
			r.prefix = "[" + r.group + "] "
		}
		switch {
		case r.current:
			r.suffix = "  (current)"
		case !r.exists:
			r.suffix = "  (folder missing)"
		}
		if r.used > 0 {
			r.suffix += "  used " + time.Unix(r.used, 0).Format(a.cfg.View.DateFormat)
		}
		rows = append(rows, r)
	}
	sortProjects(rows, a.cfg.ProjectSort)
	nameW := 0
	for _, r := range rows {
		nameW = max(nameW, ansi.StringWidth(r.prefix+r.name))
	}
	for i := range rows {
		rows[i].name += strings.Repeat(" ", nameW-ansi.StringWidth(rows[i].prefix+rows[i].name)) // align the paths
	}
	s.projects = rows
	cur := s.list.cursor
	if i := slices.IndexFunc(rows, func(r projectRow) bool { return r.path == keep }); i >= 0 {
		cur = i // the cursor follows the project when the order changes
	}
	s.list.set(cur, len(s.projects), a.scrLay().listH-2)
}

func (a *App) openProjects() tea.Cmd {
	cmd := a.openScreen(&screen{kind: screenProjects, title: "Projects"}, func(context.Context) screenDataMsg { return screenDataMsg{} })
	a.refreshProjects()
	return cmd
}

func (a *App) onProjectsKey(k string) (tea.Cmd, bool) {
	s := a.screen
	switch {
	case a.keys.AddItem.Matches(k):
		a.modal = newInput("Add project", "Folder of a Git repository (the folder can be anywhere inside it):", a.repo.Root(), func(path string) tea.Cmd {
			if path == "" {
				return nil
			}
			open := a.open
			return func() tea.Msg {
				r, err := open(context.Background(), path)
				if err != nil {
					return projectAddedMsg{err: err}
				}
				return projectAddedMsg{root: r.Root()}
			}
		})
		return nil, true
	case a.keys.Settings.Matches(k):
		cmd := a.openSettings()
		a.screen.back = s
		return cmd, true
	case a.keys.SetName.Matches(k):
		if len(s.projects) == 0 {
			return nil, true
		}
		p := s.projects[min(s.list.cursor, len(s.projects)-1)]
		a.modal = newInput("Project name", "Name of "+p.path+" (empty: folder name):", a.cfg.ProjectName(p.path), func(name string) tea.Cmd {
			a.setName(p.path, name)
			return nil
		})
		return nil, true
	case a.keys.SetGroup.Matches(k):
		if len(s.projects) == 0 {
			return nil, true
		}
		p := s.projects[min(s.list.cursor, len(s.projects)-1)]
		a.modal = newInput("Project group", "Group of "+p.path+" (empty: no group):", p.group, func(name string) tea.Cmd {
			a.setGroup(p.path, name)
			return nil
		})
		return nil, true
	case a.keys.Remove.Matches(k):
		if len(s.projects) == 0 {
			return nil, true
		}
		path := s.projects[min(s.list.cursor, len(s.projects)-1)].path
		a.modal = newConfirm("Remove project", "Remove "+path+" from the list?\nThe folder stays on the disk.", func() tea.Cmd {
			a.changeConfig(func(c *config.Config) {
				c.Projects = slices.DeleteFunc(slices.Clone(c.Projects), func(p string) bool { return p == path })
				delete(c.ProjectNames, path)
				delete(c.ProjectGroups, path)
				delete(c.ProjectUsed, path)
			})
			a.refreshProjects()
			return nil
		})
		return nil, true
	case a.keys.Enter.Matches(k):
		if len(s.projects) == 0 {
			a.status = "No projects yet. Press a to add one."
			return nil, true
		}
		p := s.projects[min(s.list.cursor, len(s.projects)-1)]
		if p.current {
			a.closeScreen()
			return nil, true
		}
		open := a.open
		return func() tea.Msg {
			r, err := open(context.Background(), p.path)
			return projectOpenedMsg{repo: r, path: p.path, err: err}
		}, true
	}
	return nil, false
}

func (a *App) onProjectAdded(msg projectAddedMsg) {
	if msg.err != nil {
		a.modal = newMessage("Cannot add project", msg.err.Error())
		return
	}
	if slices.ContainsFunc(a.cfg.Projects, func(p string) bool { return samePath(p, msg.root) }) {
		a.status = "Already in the list: " + msg.root
		return
	}
	a.changeConfig(func(c *config.Config) { c.Projects = append(slices.Clone(c.Projects), msg.root) })
	a.refreshProjects()
}

// setName sets the name of a project. An empty name or the folder name removes the entry.
func (a *App) setName(path, name string) {
	name = strings.TrimSpace(name)
	a.changeConfig(func(c *config.Config) {
		if name == "" || name == filepath.Base(filepath.Clean(path)) {
			delete(c.ProjectNames, path)
			return
		}
		if c.ProjectNames == nil {
			c.ProjectNames = map[string]string{}
		}
		c.ProjectNames[path] = name
	})
	a.refreshProjects()
}

// setGroup sets the group of a project. An empty name removes the group.
func (a *App) setGroup(path, name string) {
	name = strings.TrimSpace(name)
	a.changeConfig(func(c *config.Config) {
		if name == "" {
			delete(c.ProjectGroups, path)
			return
		}
		if c.ProjectGroups == nil {
			c.ProjectGroups = map[string]string{}
		}
		c.ProjectGroups[path] = name
	})
	a.refreshProjects()
}

// markUsed stores the time of the last use of the project that has this folder. Other folders are ignored.
func (a *App) markUsed(root string) {
	i := slices.IndexFunc(a.cfg.Projects, func(p string) bool { return samePath(p, root) })
	if i < 0 {
		return
	}
	path, ts := a.cfg.Projects[i], a.now().Unix()
	a.changeConfig(func(c *config.Config) {
		if c.ProjectUsed == nil {
			c.ProjectUsed = map[string]int64{}
		}
		c.ProjectUsed[path] = ts
	})
}

// MarkUsed records the start of the program in the repository as a use of its project.
func (a *App) MarkUsed() { a.markUsed(a.repo.Root()) }

func (a *App) onProjectOpened(msg projectOpenedMsg) tea.Cmd {
	if msg.err != nil {
		a.modal = newMessage("Cannot open project", msg.path+"\n\n"+msg.err.Error())
		return nil
	}
	a.markUsed(msg.repo.Root())
	return a.switchRepo(msg.repo)
}

// switchRepo replaces the repository. All state of the views is reset, then loaded again from the new repository.
func (a *App) switchRepo(repo git.Client) tea.Cmd {
	a.closeScreen()
	for _, c := range []context.CancelFunc{a.cancelDetail, a.cancelDiff, a.work.cancelDiff} {
		if c != nil {
			c()
		}
	}
	n := New(repo)
	n.cfg, n.keys, n.cfgPath, n.isDark, n.theme, n.open = a.cfg, a.keys, a.cfgPath, a.isDark, a.theme, a.open
	n.clock = a.clock
	n.width, n.height = a.width, a.height
	n.graph.ascii, n.sbs = a.graph.ascii, a.sbs
	// Messages of the old repository can still arrive: new counters make them stale.
	n.commitsGen, n.opSeq, n.screenSeq, n.selSeq = a.commitsGen+1, a.opSeq+1, a.screenSeq+1, a.selSeq+1
	n.work.seq = a.work.seq + 1
	n.work.ticking, n.work.pollEach = a.work.ticking, a.work.pollEach
	n.status = "Opened " + repo.Root()
	*a = *n
	a.resize()
	return tea.Batch(a.reload(), a.refreshWork())
}
