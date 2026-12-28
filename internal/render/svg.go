package render

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/Kisechan/Kisechan/internal/config"
	"github.com/Kisechan/Kisechan/internal/github"
)

const (
	fontSans = `Avenir Next, -apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif`
	fontMono = `'Source Code Pro', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace`
)

// RenderProfileSVG generates the main flat editorial profile & metrics SVG (640x392).
// Designed with zero nested cards and zero capsule badges, synced to kscn.uk's purple palette.
func RenderProfileSVG(cfg config.ProfileConfig, m github.Metrics, theme config.Theme) string {
	const (
		width  = 640
		height = 392
	)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s GitHub Metrics">`+"\n",
		width, height, width, height, html.EscapeString(cfg.HeaderTitle))

	// Top editorial hairline + purple accent rule
	fmt.Fprintf(&b, `  <line x1="0" y1="1" x2="%d" y2="1" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)
	fmt.Fprintf(&b, `  <rect x="0" y="0" width="52" height="2.5" fill="%s"/>`+"\n", theme.Accent)

	// Header row: KISECHAN // METRICS   UPDATED YYYY-MM-DD
	fmt.Fprintf(&b, `  <text x="0" y="28" font-family="%s" font-size="12.5" font-weight="700" letter-spacing="1.6" fill="%s">%s<tspan fill="%s" font-weight="400"> // %s</tspan></text>`+"\n",
		fontMono, theme.Accent, html.EscapeString(cfg.HeaderTitle), theme.Muted, html.EscapeString(cfg.HeaderSubtitle))
	fmt.Fprintf(&b, `  <text x="%d" y="28" text-anchor="end" font-family="%s" font-size="10.5" letter-spacing="0.8" fill="%s">UPDATED %s</text>`+"\n",
		width, fontMono, theme.Muted, m.UpdatedAt.Format("2006-01-02"))

	// Concise identity lines (flat typography, no badges)
	fmt.Fprintf(&b, `  <text x="0" y="64" font-family="%s" font-size="17" font-weight="600" fill="%s">%s</text>`+"\n",
		fontSans, theme.Heading, html.EscapeString(cfg.Affiliation))
	fmt.Fprintf(&b, `  <text x="0" y="88" font-family="%s" font-size="13.5" font-weight="400" fill="%s">%s</text>`+"\n",
		fontSans, theme.Text, html.EscapeString(cfg.Interests))
	fmt.Fprintf(&b, `  <text x="0" y="112" font-family="%s" font-size="12" font-weight="400" fill="%s">%s</text>`+"\n",
		fontMono, theme.Muted, html.EscapeString(cfg.StackLine))

	// Hairline divider
	fmt.Fprintf(&b, `  <line x1="0" y1="134" x2="%d" y2="134" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)

	// 4-column open editorial metrics (no inner boxes)
	type kpi struct {
		label  string
		value  string
		accent bool
		x      int
	}
	kpis := []kpi{
		{label: "TOTAL STARS", value: formatNumber(m.TotalStars), accent: false, x: 0},
		{label: "COMMITS (ONE YEAR)", value: formatNumber(m.Commits1Y), accent: true, x: 152},
		{label: "PRS & REVIEWS", value: formatNumber(m.PRsAndReviews), accent: false, x: 356},
		{label: "CONTRIBUTED", value: formatNumber(m.ContributedTo), accent: false, x: 516},
	}

	// Subtle vertical guide ticks between KPI columns
	for _, xTick := range []int{134, 338, 498} {
		fmt.Fprintf(&b, `  <line x1="%d" y1="156" x2="%d" y2="206" stroke="%s" stroke-width="1"/>`+"\n", xTick, xTick, theme.Hairline)
	}
	for _, item := range kpis {
		valColor := theme.Heading
		if item.accent {
			valColor = theme.Accent
		}
		fmt.Fprintf(&b, `  <text x="%d" y="166" font-family="%s" font-size="10" font-weight="600" letter-spacing="1.0" fill="%s">%s</text>`+"\n",
			item.x, fontMono, theme.Muted, html.EscapeString(item.label))
		fmt.Fprintf(&b, `  <text x="%d" y="202" font-family="%s" font-size="27" font-weight="600" fill="%s">%s</text>`+"\n",
			item.x, fontSans, valColor, html.EscapeString(item.value))
	}

	// Hairline divider
	fmt.Fprintf(&b, `  <line x1="0" y1="226" x2="%d" y2="226" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)

	// Top Languages header
	fmt.Fprintf(&b, `  <text x="0" y="250" font-family="%s" font-size="10" font-weight="600" letter-spacing="1.1" fill="%s">TOP LANGUAGES</text>`+"\n",
		fontMono, theme.Muted)
	fmt.Fprintf(&b, `  <text x="%d" y="250" text-anchor="end" font-family="%s" font-size="10" letter-spacing="0.6" fill="%s">OWNED &amp; ORG REPOS</text>`+"\n",
		width, fontMono, theme.Muted)

	// Flat 4px stacked language bar (sharp, no pill rounding)
	barY := 264
	barH := 4
	fmt.Fprintf(&b, `  <rect x="0" y="%d" width="%d" height="%d" fill="%s"/>`+"\n", barY, width, barH, theme.BarTrack)

	var shownPct float64
	for _, lang := range m.TopLanguages {
		shownPct += lang.Percent
	}
	curX := 0.0
	for i, lang := range m.TopLanguages {
		segW := (lang.Percent / 100.0) * float64(width)
		if segW < 2.0 {
			segW = 2.0
		}
		drawW := segW
		if i < len(m.TopLanguages)-1 && drawW > 2.5 {
			drawW -= 1.5
		}
		if curX+drawW > float64(width) {
			drawW = math.Max(0, float64(width)-curX)
		}
		if drawW > 0 {
			fmt.Fprintf(&b, `  <rect x="%.1f" y="%d" width="%.1f" height="%d" fill="%s"/>`+"\n",
				curX, barY, drawW, barH, html.EscapeString(lang.Color))
		}
		curX += segW
	}
	if shownPct < 99.5 && curX < float64(width)-2 {
		remW := float64(width) - curX - 1.5
		if remW > 0 {
			fmt.Fprintf(&b, `  <rect x="%.1f" y="%d" width="%.1f" height="%d" fill="%s"/>`+"\n",
				curX+1.5, barY, remW, barH, theme.Hairline)
		}
	}

	// 2-column x 4-row Swiss ledger for Top 8 languages (name + code size + share)
	// Subtle vertical center divider between the two columns
	fmt.Fprintf(&b, `  <line x1="320" y1="284" x2="320" y2="372" stroke="%s" stroke-width="1"/>`+"\n", theme.Hairline)

	colStart := []int{0, 340}
	colEnd := []int{300, 640}
	rowYs := []int{294, 318, 342, 366}

	for i, lang := range m.TopLanguages {
		if i >= 8 {
			break
		}
		col := i % 2
		row := i / 2
		x0 := colStart[col]
		xEnd := colEnd[col]
		y := rowYs[row]

		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="7" height="7" fill="%s"/>`+"\n",
			x0, y-7, html.EscapeString(lang.Color))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" font-family="%s" font-size="12" font-weight="500" fill="%s">%s</text>`+"\n",
			x0+14, y, fontSans, theme.Text, html.EscapeString(lang.Name))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="%s" font-size="11" fill="%s">%s</text>`+"\n",
			xEnd-56, y, fontMono, theme.Muted, html.EscapeString(formatBytes(lang.Bytes)))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="%s" font-size="11.5" font-weight="500" fill="%s">%.1f%%</text>`+"\n",
			xEnd, y, fontMono, theme.Text, lang.Percent)
	}

	// Bottom editorial hairline
	fmt.Fprintf(&b, `  <line x1="0" y1="388" x2="%d" y2="388" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)
	b.WriteString("</svg>\n")
	return b.String()
}

// RenderLinkSVG renders a flat typographic inline link SVG in kscn.uk's purple link style (no capsule, no border).
func RenderLinkSVG(item config.LinkItem, theme config.Theme) string {
	const height = 24
	w := item.Width

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s%s">`+"\n",
		w, height, w, height, html.EscapeString(item.Prefix), html.EscapeString(item.Label))

	textX := 0
	if item.LeadSep {
		fmt.Fprintf(&b, `  <text x="2" y="16" font-family="%s" font-size="12" fill="%s">/</text>`+"\n", fontMono, theme.Separator)
		textX = 16
	}

	fmt.Fprintf(&b, `  <text x="%d" y="16" font-family="%s" font-size="12.5" font-weight="500" fill="%s">`, textX, fontSans, theme.Link)
	if item.Prefix != "" {
		fmt.Fprintf(&b, `<tspan font-weight="400" fill="%s">%s</tspan>`, theme.Muted, html.EscapeString(item.Prefix))
	}
	b.WriteString(html.EscapeString(item.Label))
	if item.Trail != "" {
		fmt.Fprintf(&b, `<tspan fill="%s"> %s</tspan>`, theme.Accent, html.EscapeString(item.Trail))
	}
	b.WriteString("</text>\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func formatBytes(n int64) string {
	const (
		kb = 1024.0
		mb = 1024.0 * 1024.0
	)
	f := float64(n)
	switch {
	case f >= mb:
		return fmt.Sprintf("%.2f MB", f/mb)
	case f >= kb:
		return fmt.Sprintf("%.0f KB", math.Round(f/kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func formatNumber(n int) string {
	if n < 0 {
		return "-" + formatNumber(-n)
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
