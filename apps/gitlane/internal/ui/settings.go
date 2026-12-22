package ui

import (
	"context"
	"fmt"
	"image/color"
	"maps"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"handler-one/apps/gitlane/internal/config"
)

type settingKind int

const (
	setBool settingKind = iota
	setNum
	setChoice
	setColor
)

// setting is one row of the settings view.
type setting struct {
	section string
	label   string
	kind    settingKind
	// bool: toggle. num and choice: dir is -1 or +1.
	value  func(c config.Config) string
	change func(c *config.Config, dir int)
}

func stepNum(v *int, dir, step, lo, hi int) {
	*v = min(max(*v+dir*step, lo), hi)
}

func boolSetting(section, label string, get func(*config.Config) *bool) setting {
	return setting{section: section, label: label, kind: setBool,
		value: func(c config.Config) string {
			if *get(&c) {
				return "on"
			}
			return "off"
		},
		change: func(c *config.Config, _ int) { b := get(c); *b = !*b }}
}

func numSetting(section, label string, get func(*config.Config) *int, step, lo, hi int, show func(int) string) setting {
	return setting{section: section, label: label, kind: setNum,
		value:  func(c config.Config) string { return show(*get(&c)) },
		change: func(c *config.Config, dir int) { stepNum(get(c), dir, step, lo, hi) }}
}

// choiceSetting cycles through a list of names.
func choiceSetting(section, label string, names []string, get func(*config.Config) *string) setting {
	return setting{section: section, label: label, kind: setChoice,
		value: func(c config.Config) string { return *get(&c) },
		change: func(c *config.Config, dir int) {
			v := get(c)
			n := len(names)
			*v = names[((slices.Index(names, *v)+dir)%n+n)%n]
		}}
}

func plain(n int) string { return fmt.Sprint(n) }

// settingItems lists all rows. Color rows are added from the theme names.
func settingItems() []setting {
	items := []setting{
		choiceSetting("Behavior", "Key map preset (default, vim)", config.KeyPresets, func(c *config.Config) *string { return &c.KeyMap }),
		choiceSetting("Colors", "Theme preset", config.ThemePresets, func(c *config.Config) *string { return &c.Theme }),
		choiceSetting("Behavior", "Project order (name, added, recent)", config.ProjectSorts, func(c *config.Config) *string { return &c.ProjectSort }),
		boolSetting("Behavior", "Command mode (only : and movement keys)", func(c *config.Config) *bool { return &c.CommandOnly }),
		boolSetting("Behavior", "Mouse (click and wheel)", func(c *config.Config) *bool { return &c.Mouse }),
		{section: "Behavior", label: "Pull mode (ff-only, merge, rebase)", kind: setChoice,
			value: func(c config.Config) string { return c.Git.PullMode },
			change: func(c *config.Config, dir int) {
				i := slices.Index(config.PullModes, c.Git.PullMode)
				n := len(config.PullModes)
				c.Git.PullMode = config.PullModes[((i+dir)%n+n)%n]
			}},
		numSetting("Behavior", "Status refresh (ms, 0 = off)", func(c *config.Config) *int { return &c.Layout.PollMS }, 500, 0, 10000, plain),
		boolSetting("Behavior", "Side-by-side diff at start", func(c *config.Config) *bool { return &c.Layout.SideBySide }),
		boolSetting("View", "ASCII commit graph", func(c *config.Config) *bool { return &c.Layout.ASCIIGraph }),
		boolSetting("View", "Show commit graph", func(c *config.Config) *bool { return &c.View.ShowGraph }),
		boolSetting("View", "Show author column", func(c *config.Config) *bool { return &c.View.ShowAuthor }),
		{section: "View", label: "Date format", kind: setChoice,
			value: func(c config.Config) string { return c.View.DateFormat },
			change: func(c *config.Config, dir int) {
				i := slices.Index(config.DateFormats, c.View.DateFormat)
				n := len(config.DateFormats)
				c.View.DateFormat = config.DateFormats[((i+dir)%n+n)%n]
			}},
		boolSetting("View", "Syntax colors in diffs", func(c *config.Config) *bool { return &c.View.Syntax }),
		boolSetting("View", "Mark changed words in diffs", func(c *config.Config) *bool { return &c.View.WordDiff }),
		boolSetting("View", "Ignore white space in diffs at start", func(c *config.Config) *bool { return &c.View.IgnoreWhitespace }),
		numSetting("View", "Tab width in diffs", func(c *config.Config) *int { return &c.View.TabWidth }, 1, 1, 8, plain),
		boolSetting("Title bar", "Show ahead / behind", func(c *config.Config) *bool { return &c.StatusBar.AheadBehind }),
		boolSetting("Title bar", "Show stash count", func(c *config.Config) *bool { return &c.StatusBar.Stash }),
		boolSetting("Title bar", "Show operation in progress", func(c *config.Config) *bool { return &c.StatusBar.Operation }),
		numSetting("Layout", "Commit list height (%)", func(c *config.Config) *int { return &c.Layout.TopHeightPercent }, 5, 25, 80, plain),
		{section: "Layout", label: "Branch pane width (0 = auto)", kind: setNum,
			value: func(c config.Config) string { return plain(c.Layout.RefsWidth) },
			change: func(c *config.Config, dir int) {
				w := c.Layout.RefsWidth
				switch {
				case w == 0 && dir > 0:
					w = 12
				case w <= 12 && dir < 0:
					w = 0
				case w > 0:
					w = min(max(w+dir*2, 12), 60)
				}
				c.Layout.RefsWidth = w
			}},
		numSetting("Layout", "Hide branch pane below (columns)", func(c *config.Config) *int { return &c.Layout.HideRefsBelow }, 10, 0, 300, plain),
	}
	for _, n := range ColorNames() {
		items = append(items, setting{section: "Colors", label: n, kind: setColor})
	}
	return items
}

// ---- default and effective colors ----

func hexOf(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

// defaultColor returns the built-in color of a theme name.
func defaultColor(name string, dark bool) string {
	t := NewTheme(dark)
	tg, ok := colorTargets()[name]
	if !ok {
		return "#000000"
	}
	st := tg.style(&t)
	if tg.background {
		return hexOf(st.GetBackground())
	}
	return hexOf(st.GetForeground())
}

// effectiveColor returns the configured color, or the default.
func effectiveColor(cfg config.Config, name string, dark bool) string {
	if v, ok := cfg.EffectiveColors()[name]; ok {
		if dark {
			return v.Dark
		}
		return v.Light
	}
	return defaultColor(name, dark)
}

// colorToHex turns a configured color (#rrggbb or 0-255) into "#rrggbb" for the swatches.
func colorToHex(s string) string {
	if strings.HasPrefix(s, "#") {
		return s
	}
	var n int
	fmt.Sscanf(s, "%d", &n)
	return hexOf(lipgloss.Color(fmt.Sprint(n)))
}

// ---- screen ----

func (a *App) openSettings() tea.Cmd {
	s := &screen{kind: screenSettings, title: "Settings"}
	s.variant = 1
	if !a.isDark {
		s.variant = 0
	}
	return a.openScreen(s, func(context.Context) screenDataMsg { return screenDataMsg{} })
}

// changeConfig applies a changed copy of the configuration and saves it.
func (a *App) changeConfig(mut func(c *config.Config)) {
	c := a.cfg
	// Maps are shared with a.cfg: copy them before a change.
	c.Colors = maps2(a.cfg.Colors)
	c.Layouts = maps.Clone(a.cfg.Layouts)
	c.Commands = slices.Clone(a.cfg.Commands)
	c.ProjectNames = maps.Clone(a.cfg.ProjectNames)
	c.ProjectGroups = maps.Clone(a.cfg.ProjectGroups)
	c.ProjectUsed = maps.Clone(a.cfg.ProjectUsed)
	mut(&c)
	if err := a.ApplyConfig(c); err != nil {
		a.status = "Setting rejected: " + err.Error()
		return
	}
	a.persist()
}

func maps2(m map[string]config.ColorValue) map[string]config.ColorValue {
	out := make(map[string]config.ColorValue, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// persist writes the configuration file.
func (a *App) persist() {
	if a.cfgPath == "" {
		a.status = "Changed for this session only: no configuration file path."
		return
	}
	if err := config.Save(a.cfgPath, a.cfg); err != nil {
		a.status = "Cannot save the configuration: " + err.Error()
		return
	}
	a.status = "Saved " + a.cfgPath
}

func (a *App) onSettingsKey(k string) (tea.Cmd, bool) {
	s := a.screen
	items := settingItems()
	if len(items) == 0 {
		return nil, false
	}
	it := items[min(s.list.cursor, len(items)-1)]
	dir := 0
	switch {
	case a.keys.Left.Matches(k):
		dir = -1
	case a.keys.Right.Matches(k), a.keys.Enter.Matches(k), a.keys.Stage.Matches(k):
		dir = 1
	case a.keys.NextPane.Matches(k):
		s.variant = 1 - s.variant
		return nil, true
	case a.keys.Remove.Matches(k):
		if it.kind == setColor {
			name := it.label
			a.changeConfig(func(c *config.Config) { delete(c.Colors, name) })
		}
		return nil, true
	default:
		return nil, false
	}
	if it.kind == setColor {
		if dir > 0 && !a.keys.Right.Matches(k) {
			a.openPicker(it.label)
		} else {
			s.variant = min(max(s.variant+dir, 0), 1)
		}
		return nil, true
	}
	a.changeConfig(func(c *config.Config) { it.change(c, dir) })
	a.resize()
	return nil, true
}

func (a *App) viewSettings(l screenLayout) string {
	s := a.screen
	if s.picker != nil {
		return a.viewPicker(l)
	}
	items := settingItems()
	h := l.listH - 2
	w := a.width - 2
	start, end := s.list.window(len(items), h)
	var lines []string
	for i := start; i < end; i++ {
		it := items[i]
		sel := i == s.list.cursor
		sec := fit(it.section, 9)
		label := fit(it.label, 36)
		var plainTxt, styled string
		if it.kind == setColor {
			label = fit(it.label, 14)
			lt, dk := effectiveColor(a.cfg, it.label, false), effectiveColor(a.cfg, it.label, true)
			mark := func(v int) string {
				if sel && s.variant == v {
					return ">"
				}
				return " "
			}
			sw := func(hex string) string {
				return lipgloss.NewStyle().Background(lipgloss.Color(colorToHex(hex))).Render("   ")
			}
			_, custom := a.cfg.Colors[it.label]
			tag := ""
			if custom {
				tag = " (changed)"
			}
			plainTxt = sec + " " + label + " " + mark(0) + "light " + lt + "  " + mark(1) + "dark " + dk + tag
			styled = a.theme.Muted.Render(sec) + " " + label + " " + mark(0) + sw(lt) + " light " + lt + "  " + mark(1) + sw(dk) + " dark " + dk + tag
		} else {
			val := it.value(a.cfg)
			plainTxt = sec + " " + label + " " + val
			styled = a.theme.Muted.Render(sec) + " " + label + " " + a.theme.Hash.Render(val)
		}
		lines = append(lines, a.row(plainTxt, styled, sel, w))
	}
	return box(a.theme, "Settings (saved at once)", lines, a.width, l.listH, true)
}

// ---- color picker ----

// picker chooses a color from the Tailwind palette or by hex.
type picker struct {
	name    string
	variant int // 0 light, 1 dark
	row     int // 0..len(tailwind)-1 are hues, len(tailwind) is the base row (black, white)
	col     int
	typing  bool
	input   textinput.Model
	scroll  int
}

func baseColors() []string { return []string{"#000000", "#ffffff"} }

func (p *picker) rows() int { return len(tailwind) + 1 }

func (p *picker) cols() int {
	if p.row == len(tailwind) {
		return len(baseColors())
	}
	return 11
}

func (p *picker) current() (hex, name string) {
	if p.row == len(tailwind) {
		c := min(p.col, len(baseColors())-1)
		return baseColors()[c], []string{"black", "white"}[c]
	}
	h := tailwind[p.row]
	c := min(p.col, 10)
	return h.Shades[c], h.Name + "-" + twShades[c]
}

func (a *App) openPicker(name string) {
	s := a.screen
	p := &picker{name: name, variant: s.variant}
	cur := effectiveColor(a.cfg, name, s.variant == 1)
	p.row, p.col = len(tailwind), 0
	for ri, h := range tailwind {
		for ci, v := range h.Shades {
			if strings.EqualFold(v, colorToHex(cur)) {
				p.row, p.col = ri, ci
			}
		}
	}
	ti := textinput.New()
	ti.Prompt = "hex> "
	ti.Placeholder = "#rrggbb or 0-255"
	st := ti.Styles()
	st.Cursor.Blink = false
	ti.SetStyles(st)
	p.input = ti
	s.picker = p
	a.scrollPicker()
}

func (a *App) pickColor(hex string) {
	s := a.screen
	p := s.picker
	if !config.ValidColor(hex) {
		a.status = "Invalid color: use #rrggbb or a number from 0 to 255."
		return
	}
	name, variant := p.name, p.variant
	a.changeConfig(func(c *config.Config) {
		if c.Colors == nil {
			c.Colors = map[string]config.ColorValue{}
		}
		v, ok := c.Colors[name]
		if !ok {
			v = config.ColorValue{Light: defaultColor(name, false), Dark: defaultColor(name, true)}
		}
		if variant == 1 {
			v.Dark = hex
		} else {
			v.Light = hex
		}
		c.Colors[name] = v
	})
	s.picker = nil
}

func (a *App) onPickerKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := a.screen.picker
	k := msg.String()
	if k == "ctrl+c" {
		return a, tea.Quit
	}
	if p.typing {
		switch k {
		case "esc":
			p.typing = false
		case "enter":
			a.pickColor(strings.TrimSpace(p.input.Value()))
		default:
			var cmd tea.Cmd
			p.input, cmd = p.input.Update(msg)
			return a, cmd
		}
		return a, nil
	}
	a.status = ""
	defer a.scrollPicker()
	switch {
	case k == "esc" || a.keys.Quit.Matches(k):
		a.screen.picker = nil
	case a.keys.HexInput.Matches(k):
		p.typing = true
		p.input.SetValue("")
		p.input.Focus()
	case a.keys.NextPane.Matches(k):
		p.variant = 1 - p.variant
	case a.keys.Enter.Matches(k), a.keys.Stage.Matches(k):
		hex, _ := p.current()
		a.pickColor(hex)
	case a.keys.Up.Matches(k):
		p.row = (p.row - 1 + p.rows()) % p.rows()
		p.col = min(p.col, p.cols()-1)
	case a.keys.Down.Matches(k):
		p.row = (p.row + 1) % p.rows()
		p.col = min(p.col, p.cols()-1)
	case a.keys.Left.Matches(k):
		p.col = max(p.col-1, 0)
	case a.keys.Right.Matches(k):
		p.col = min(p.col+1, p.cols()-1)
	case a.keys.Top.Matches(k):
		p.row, p.col = 0, 0
	case a.keys.Bottom.Matches(k):
		p.row = len(tailwind)
		p.col = min(p.col, p.cols()-1)
	}
	return a, nil
}

func (a *App) viewPicker(l screenLayout) string {
	p := a.screen.picker
	w := a.width - 2
	variant := "light"
	if p.variant == 1 {
		variant = "dark"
	}
	visible := a.pickerRows()
	var lines []string
	head := fit("", 10)
	for _, sh := range twShades {
		head += fmt.Sprintf("%-4s", sh)
	}
	lines = append(lines, a.theme.Muted.Render(head))
	for r := p.scroll; r < min(p.scroll+visible, p.rows()); r++ {
		var name string
		var cells []string
		if r == len(tailwind) {
			name = "base"
			cells = baseColors()
		} else {
			name = tailwind[r].Name
			cells = tailwind[r].Shades[:]
		}
		line := fit(name, 10)
		if r == p.row {
			line = a.theme.Hash.Render(fit(name, 10))
		}
		for c, hex := range cells {
			st := lipgloss.NewStyle().Background(lipgloss.Color(hex))
			txt := "    "
			if r == p.row && c == p.col {
				txt = " ◆  "
				st = st.Foreground(contrast(hex)).Bold(true)
			}
			line += st.Render(txt)
		}
		lines = append(lines, line)
	}
	hex, name := p.current()
	cur := effectiveColor(a.cfg, p.name, p.variant == 1)
	lines = append(lines, "",
		fmt.Sprintf(" %s (%s): now %s   choose %s %s",
			p.name, variant, cur, name, lipgloss.NewStyle().Background(lipgloss.Color(hex)).Render("      ")+" "+hex),
	)
	if p.typing {
		p.input.SetWidth(max(w-8, 10))
		lines = append(lines, " "+p.input.View()+"   enter: use    esc: back")
	} else {
		lines = append(lines, a.theme.Muted.Render(" arrows: choose   enter: use   #: type a hex color   tab: light / dark   esc: back"))
	}
	return box(a.theme, "Pick a color · Tailwind palette", lines, a.width, l.listH, true)
}

// contrast returns black or white, whichever is easier to read on the background.
func contrast(hex string) color.Color {
	var r, g, b int
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	if (299*r+587*g+114*b)/1000 > 140 {
		return lipgloss.Color("#000000")
	}
	return lipgloss.Color("#ffffff")
}

// pickerRows returns how many palette rows fit. The header and the footer use 5 lines.
func (a *App) pickerRows() int { return max(a.scrLay().listH-2-5, 3) }

// scrollPicker keeps the cursor row visible.
func (a *App) scrollPicker() {
	p := a.screen.picker
	if p == nil {
		return
	}
	v := a.pickerRows()
	if p.row < p.scroll {
		p.scroll = p.row
	}
	if p.row >= p.scroll+v {
		p.scroll = p.row - v + 1
	}
}
