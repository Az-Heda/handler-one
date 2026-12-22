package app

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"handler-one/apps/postcli/internal/ui/components"
	"handler-one/apps/postcli/internal/ui/mouse"
)

func fmtDuration(d time.Duration) string {
	switch {
	case d <= 0:
		return "0 ms"
	case d < time.Millisecond:
		return fmt.Sprintf("%d µs", d.Microseconds())
	case d < time.Second:
		return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}

func fmtSize(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
}

// buildViewers fills the viewers of the response tabs from the response.
func (d *Doc) buildViewers(opt components.BodyOptions) {
	r := d.resp
	if r == nil {
		for i := range d.viewers {
			d.viewers[i].SetLines(nil, nil)
		}
		return
	}
	// Body
	lines, kind := components.PrettyBodyWith(r.ContentType, r.Body, opt)
	if len(lines) == 0 {
		lines = []string{"(empty body)"}
	}
	if r.Truncated {
		lines = append(lines, "", "… the body was cut at "+fmtSize(r.Size)+".")
	}
	d.bodyKind = kind
	d.viewers[rtabBody].SetLines(lines, components.ColorFor(kind))

	// Headers
	var hl []string
	for _, h := range r.Headers {
		hl = append(hl, h.Key+": "+h.Value)
	}
	if len(hl) == 0 {
		hl = []string{"(no headers)"}
	}
	d.viewers[rtabHeaders].SetLines(hl, components.ColorHeader)

	// Cookies
	var cl []string
	for _, c := range r.Cookies {
		cl = append(cl, c.Name+" = "+c.Value)
		var attrs []string
		if c.Domain != "" {
			attrs = append(attrs, "Domain="+c.Domain)
		}
		if c.Path != "" {
			attrs = append(attrs, "Path="+c.Path)
		}
		if c.Expires != "" {
			attrs = append(attrs, "Expires="+c.Expires)
		}
		if c.Secure {
			attrs = append(attrs, "Secure")
		}
		if c.HTTPOnly {
			attrs = append(attrs, "HttpOnly")
		}
		if len(attrs) > 0 {
			cl = append(cl, "    "+strings.Join(attrs, "; "))
		}
	}
	if len(cl) == 0 {
		cl = []string{"(no cookies)"}
	}
	d.viewers[rtabCookies].SetLines(cl, nil)

	// Timing
	t := r.Timing
	parts := []struct {
		name string
		d    time.Duration
	}{{"DNS lookup", t.DNS}, {"Connect", t.Connect}, {"TLS handshake", t.TLS}, {"Waiting (first byte)", t.Wait}, {"Download", t.Download}}
	var tl []string
	for _, p := range parts {
		n := 0
		if t.Total > 0 {
			n = int(float64(p.d) / float64(t.Total) * 30)
			if p.d > 0 && n == 0 {
				n = 1
			}
		}
		tl = append(tl, fmt.Sprintf("%-22s %10s  %s", p.name, fmtDuration(p.d), strings.Repeat("█", n)))
	}
	tl = append(tl, "", fmt.Sprintf("%-22s %10s", "Total", fmtDuration(t.Total)))
	if r.FinalURL != "" {
		tl = append(tl, "", "URL: "+r.FinalURL, "Protocol: "+r.Proto)
	}
	d.viewers[rtabTiming].SetLines(tl, nil)

	// Raw
	rl := []string{r.Proto + " " + r.StatusText}
	rl = append(rl, hl...)
	rl = append(rl, "")
	if components.IsBinary(r.Body) {
		rl = append(rl, fmt.Sprintf("[binary data, %d bytes]", len(r.Body)))
	} else {
		rl = append(rl, strings.Split(strings.ReplaceAll(string(r.Body), "\r\n", "\n"), "\n")...)
	}
	d.viewers[rtabRaw].SetLines(rl, nil)
}

func (m *Model) statusStyle(code int) lipgloss.Style {
	c := m.th.Good
	switch {
	case code >= 400:
		c = m.th.Bad
	case code >= 300:
		c = m.th.Info
	}
	return lipgloss.NewStyle().Foreground(c).Bold(true)
}

// renderResponse draws the content of the response pane (inside the border) and registers its zones.
func (m *Model) renderResponse() string {
	inner := innerRect(m.lay.Response)
	d := m.curDoc()
	muted := lipgloss.NewStyle().Foreground(m.th.Muted)
	if d == nil {
		return fit(nil, inner.W, inner.H)
	}
	tabsRect := mouse.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: 1}
	m.zones.Add("resptabs", tabsRect)

	// Row 0: tabs on the left, status on the right.
	status := ""
	statusW := 0
	if d.resp != nil {
		plain := fmt.Sprintf("%s · %s · %s", d.resp.StatusText, fmtDuration(d.resp.Timing.Total), fmtSize(d.resp.Size))
		statusW = ansi.StringWidth(plain) + 1
		status = m.statusStyle(d.resp.Status).Render(plain)
	}
	tabW := max(inner.W-statusW, 10)
	tabs := d.respTabs.Render(mouse.Rect{X: inner.X, Y: inner.Y, W: tabW, H: 1}, m.focus == fRespTabs, m.th)
	head := tabs
	if status != "" && tabW+statusW <= inner.W {
		head = tabs + strings.Repeat(" ", max(inner.W-tabW-statusW+1, 0)) + status
	}

	body := mouse.Rect{X: inner.X, Y: inner.Y + 1, W: inner.W, H: max(inner.H-1, 0)}
	m.zones.Add("respbody", body)
	lines := []string{head}
	switch {
	case d.sending:
		lines = append(lines, "", muted.Render("  Sending…  press esc to cancel."))
	case d.respErr != "":
		lines = append(lines, "", lipgloss.NewStyle().Foreground(m.th.Bad).Render("  "+d.respErr))
	case d.resp == nil:
		lines = append(lines, "", muted.Render("  Press "+m.keys.FirstKey("send")+" to send the request."))
	default:
		v := &d.viewers[d.respTabs.Active]
		lines = append(lines, strings.Split(v.Render(body, m.th), "\n")...)
	}
	return fit(lines, inner.W, inner.H)
}
