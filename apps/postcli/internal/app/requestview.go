package app

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/core"
	"handler-one/apps/postcli/internal/ui/mouse"
)

// renderRequest draws the content of the request pane (inside the border) and registers its zones.
func (m *Model) renderRequest() string {
	inner := innerRect(m.lay.Request)
	d := m.curDoc()
	muted := lipgloss.NewStyle().Foreground(m.th.Muted)
	if d == nil {
		return fit([]string{
			"",
			muted.Render("  No request is open."),
			"",
			muted.Render("  Select a request in the sidebar and press enter,"),
			muted.Render("  or press ctrl+n to create a new request."),
		}, inner.W, inner.H)
	}
	m.zones.Add("reqtabs", mouse.Rect{X: inner.X, Y: inner.Y + 1, W: inner.W, H: 1})

	lines := make([]string, 0, inner.H)

	// Row 0: method, URL, send button.
	method := strings.ToUpper(d.req.Method)
	mLabel := "[" + method + " ▾]"
	mw := ansi.StringWidth(mLabel)
	sLabel := "[ Send ]"
	if d.sending {
		sLabel = "[ Stop ]"
	}
	sw := ansi.StringWidth(sLabel)
	urlW := max(inner.W-mw-sw-2, 4)

	mStyle := m.methodStyle(method)
	if m.focus == fMethod {
		mStyle = mStyle.Reverse(true)
	}
	sStyle := lipgloss.NewStyle().Foreground(m.th.Accent).Bold(true)
	if d.sending {
		sStyle = lipgloss.NewStyle().Foreground(m.th.Bad).Bold(true)
	}
	if m.focus == fSend {
		sStyle = sStyle.Reverse(true)
	}
	urlRect := mouse.Rect{X: inner.X + mw + 1, Y: inner.Y, W: urlW, H: 1}
	m.zones.Add("method", mouse.Rect{X: inner.X, Y: inner.Y, W: mw, H: 1})
	m.zones.Add("url", urlRect)
	m.zones.Add("send", mouse.Rect{X: inner.X + mw + 1 + urlW + 1, Y: inner.Y, W: sw, H: 1})
	lines = append(lines, mStyle.Render(mLabel)+" "+d.url.Render(urlRect, m.focus == fURL, m.th)+" "+sStyle.Render(sLabel))

	// Row 1: tabs.
	lines = append(lines, d.reqTabs.Render(mouse.Rect{X: inner.X, Y: inner.Y + 1, W: inner.W, H: 1}, m.focus == fReqTabs, m.th))

	// Content.
	area := mouse.Rect{X: inner.X, Y: inner.Y + 2, W: inner.W, H: max(inner.H-2, 0)}
	if d.hasKindRow() && area.H > 0 {
		kind := string(d.req.Body.Kind)
		label := "Body type"
		if d.reqTabs.Active == tabAuth {
			kind, label = string(d.req.Auth.Kind), "Auth type"
		}
		st := lipgloss.NewStyle().Foreground(m.th.Accent)
		if m.focus == fKind {
			st = st.Reverse(true)
		}
		text := "‹ " + kind + " ›"
		lines = append(lines, muted.Render(label+": ")+st.Render(text)+muted.Render("   enter or click to choose"))
		m.zones.Add("kind", mouse.Rect{X: area.X, Y: area.Y, W: area.W, H: 1})
		area.Y++
		area.H--
	}
	a, b := d.contents()
	switch {
	case a == nil:
		lines = append(lines, m.emptyContent(d)...)
	case b == nil:
		m.zones.Add("content", area)
		lines = append(lines, strings.Split(a.Render(area, m.focus == fContent, m.th), "\n")...)
	default: // GraphQL: query above, variables below
		varsH := max(area.H/3, 3)
		queryH := max(area.H-varsH-1, 1)
		qa := mouse.Rect{X: area.X, Y: area.Y, W: area.W, H: queryH}
		va := mouse.Rect{X: area.X, Y: area.Y + queryH + 1, W: area.W, H: max(area.H-queryH-1, 1)}
		m.zones.Add("content", qa)
		m.zones.Add("content2", va)
		lines = append(lines, strings.Split(a.Render(qa, m.focus == fContent, m.th), "\n")...)
		lines = append(lines, muted.Render("Variables (JSON)"))
		lines = append(lines, strings.Split(b.Render(va, m.focus == fContent2, m.th), "\n")...)
	}
	return fit(lines, inner.W, inner.H)
}

// emptyContent returns the text of a tab that has no widget.
func (m *Model) emptyContent(d *Doc) []string {
	muted := lipgloss.NewStyle().Foreground(m.th.Muted)
	switch d.reqTabs.Active {
	case tabBody:
		return []string{"", muted.Render("This request has no body. Choose a body type above.")}
	case tabAuth:
		if d.req.Auth.Kind == core.AuthNone {
			return []string{"", muted.Render("No authentication is sent.")}
		}
		eff := core.Effective(core.Request{Auth: core.Auth{Kind: core.AuthInherit}}, d.node.Parents()).Auth
		if eff.Kind == core.AuthNone {
			return []string{"", muted.Render("Inherited from the folders and the collection: none.")}
		}
		return []string{"", muted.Render("Inherited from the folders and the collection: " + string(eff.Kind) + ".")}
	}
	return nil
}
