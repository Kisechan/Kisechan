package render

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strings"

	"github.com/Kisechan/Kisechan/internal/config"
	"github.com/Kisechan/Kisechan/internal/github"
)

var profileImgAltRe = regexp.MustCompile(`(<img\b[^>]*src="\./assets/generated/profile-light\.svg"[^>]*\balt=")[^"]*(")`)

const (
	fontSans = `Avenir Next, -apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif`
	fontMono = `'Source Code Pro', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace`
)

// RenderProfileSVG generates the main flat editorial profile & metrics SVG (580x430).
// Sized at 580px so it always sits side-by-side with the right-floated OC (175px) on desktop GitHub viewports.
func RenderProfileSVG(cfg config.ProfileConfig, m github.Metrics, theme config.Theme) string {
	const (
		width  = 580
		height = 430
	)

	summary := BuildProfileSummary(cfg, m)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="profile-title profile-desc">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `  <title id="profile-title">%s GitHub Metrics</title>`+"\n", html.EscapeString(cfg.HeaderTitle))
	fmt.Fprintf(&b, `  <desc id="profile-desc">%s</desc>`+"\n", html.EscapeString(summary))

	// Top editorial hairline + purple accent rule
	fmt.Fprintf(&b, `  <line x1="0" y1="1" x2="%d" y2="1" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)
	fmt.Fprintf(&b, `  <rect x="0" y="0" width="54" height="2.5" fill="%s"/>`+"\n", theme.Accent)

	// Header row: KISECHAN // METRICS   UPDATED YYYY-MM-DD
	fmt.Fprintf(&b, `  <text x="0" y="30" font-family="%s" font-size="14" font-weight="700" letter-spacing="1.6" fill="%s">%s<tspan fill="%s" font-weight="400"> // %s</tspan></text>`+"\n",
		fontMono, theme.Accent, html.EscapeString(cfg.HeaderTitle), theme.Muted, html.EscapeString(cfg.HeaderSubtitle))
	fmt.Fprintf(&b, `  <text x="%d" y="30" text-anchor="end" font-family="%s" font-size="12" letter-spacing="0.8" fill="%s">UPDATED %s</text>`+"\n",
		width, fontMono, theme.Muted, m.UpdatedAt.Format("2006-01-02"))

	// Concise identity lines (flat typography, no badges)
	fmt.Fprintf(&b, `  <text x="0" y="68" font-family="%s" font-size="20" font-weight="600" fill="%s">%s</text>`+"\n",
		fontSans, theme.Heading, html.EscapeString(cfg.Affiliation))
	fmt.Fprintf(&b, `  <text x="0" y="95" font-family="%s" font-size="15.5" font-weight="400" fill="%s">%s</text>`+"\n",
		fontSans, theme.Text, html.EscapeString(cfg.Interests))
	fmt.Fprintf(&b, `  <text x="0" y="121" font-family="%s" font-size="13.5" font-weight="400" fill="%s">%s</text>`+"\n",
		fontMono, theme.Muted, html.EscapeString(cfg.StackLine))

	// Hairline divider
	fmt.Fprintf(&b, `  <line x1="0" y1="144" x2="%d" y2="144" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)

	// 4-column open editorial metrics (no inner boxes)
	type kpi struct {
		label  string
		value  string
		accent bool
		x      int
	}
	kpis := []kpi{
		{label: "TOTAL STARS", value: formatNumber(m.TotalStars), accent: false, x: 0},
		{label: "COMMITS (ONE YEAR)", value: formatNumber(m.Commits1Y), accent: true, x: 128},
		{label: "PRS & REVIEWS", value: formatNumber(m.PRsAndReviews), accent: false, x: 326},
		{label: "CONTRIBUTED", value: formatNumber(m.ContributedTo), accent: false, x: 472},
	}

	// Subtle vertical guide ticks between KPI columns
	for _, xTick := range []int{112, 310, 456} {
		fmt.Fprintf(&b, `  <line x1="%d" y1="166" x2="%d" y2="222" stroke="%s" stroke-width="1"/>`+"\n", xTick, xTick, theme.Hairline)
	}
	for _, item := range kpis {
		valColor := theme.Heading
		if item.accent {
			valColor = theme.Accent
		}
		fmt.Fprintf(&b, `  <text x="%d" y="178" font-family="%s" font-size="11" font-weight="600" letter-spacing="0.8" fill="%s">%s</text>`+"\n",
			item.x, fontMono, theme.Muted, html.EscapeString(item.label))
		fmt.Fprintf(&b, `  <text x="%d" y="218" font-family="%s" font-size="31" font-weight="600" fill="%s">%s</text>`+"\n",
			item.x, fontSans, valColor, html.EscapeString(item.value))
	}

	// Hairline divider
	fmt.Fprintf(&b, `  <line x1="0" y1="244" x2="%d" y2="244" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)

	// Top Languages header
	fmt.Fprintf(&b, `  <text x="0" y="269" font-family="%s" font-size="11" font-weight="600" letter-spacing="1.0" fill="%s">TOP LANGUAGES</text>`+"\n",
		fontMono, theme.Muted)
	fmt.Fprintf(&b, `  <text x="%d" y="269" text-anchor="end" font-family="%s" font-size="11" letter-spacing="0.6" fill="%s">OWNED &amp; ORG REPOS</text>`+"\n",
		width, fontMono, theme.Muted)

	// Flat 5px stacked language bar (sharp, no pill rounding)
	barY := 284
	barH := 5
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
	fmt.Fprintf(&b, `  <line x1="290" y1="306" x2="290" y2="408" stroke="%s" stroke-width="1"/>`+"\n", theme.Hairline)

	colStart := []int{0, 308}
	colEnd := []int{272, 580}
	rowYs := []int{319, 347, 375, 403}

	for i, lang := range m.TopLanguages {
		if i >= 8 {
			break
		}
		col := i % 2
		row := i / 2
		x0 := colStart[col]
		xEnd := colEnd[col]
		y := rowYs[row]

		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="8" height="8" fill="%s"/>`+"\n",
			x0, y-8, html.EscapeString(lang.Color))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" font-family="%s" font-size="13.5" font-weight="500" fill="%s">%s</text>`+"\n",
			x0+16, y, fontSans, theme.Text, html.EscapeString(lang.Name))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="%s" font-size="12" fill="%s">%s</text>`+"\n",
			xEnd-60, y, fontMono, theme.Muted, html.EscapeString(formatBytes(lang.Bytes)))
		fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="%s" font-size="12.5" font-weight="500" fill="%s">%.1f%%</text>`+"\n",
			xEnd, y, fontMono, theme.Text, lang.Percent)
	}

	// Bottom editorial hairline
	fmt.Fprintf(&b, `  <line x1="0" y1="426" x2="%d" y2="426" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)
	b.WriteString("</svg>\n")
	return b.String()
}

// RenderLinkSVG renders a flat typographic inline link SVG in kscn.uk's purple link style (no capsule, no border).
func RenderLinkSVG(item config.LinkItem, theme config.Theme) string {
	const height = 28
	w := item.Width

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s%s">`+"\n",
		w, height, w, height, html.EscapeString(item.Prefix), html.EscapeString(item.Label))

	textX := 0
	if item.LeadSep {
		fmt.Fprintf(&b, `  <text x="2" y="19" font-family="%s" font-size="13.5" fill="%s">/</text>`+"\n", fontMono, theme.Separator)
		textX = 18
	}

	fmt.Fprintf(&b, `  <text x="%d" y="19" font-family="%s" font-size="14.5" font-weight="500" fill="%s">`, textX, fontSans, theme.Link)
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

// BuildProfileSummary produces a concise plain-text summary of all profile metrics for alt text and SVG <desc>.
func BuildProfileSummary(cfg config.ProfileConfig, m github.Metrics) string {
	langs := make([]string, 0, len(m.TopLanguages))
	for i, lang := range m.TopLanguages {
		if i >= 8 {
			break
		}
		langs = append(langs, fmt.Sprintf("%s %.1f%% (%s)", lang.Name, lang.Percent, formatBytes(lang.Bytes)))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s) | %s | Stack: %s | GitHub Metrics (updated %s): %s Stars, %s Commits (one year), %s PRs & Reviews, %s Contributed repos",
		cfg.Username,
		cfg.Affiliation,
		cfg.Interests,
		strings.Join(strings.Fields(strings.ReplaceAll(cfg.StackLine, "/", " ")), ", "),
		m.UpdatedAt.Format("2006-01-02"),
		formatNumber(m.TotalStars),
		formatNumber(m.Commits1Y),
		formatNumber(m.PRsAndReviews),
		formatNumber(m.ContributedTo),
	)
	if len(langs) > 0 {
		fmt.Fprintf(&b, " | Top Languages: %s", strings.Join(langs, ", "))
	}
	return b.String()
}

// UpdateReadmeAlt replaces the alt attribute of the profile SVG <img> tag in README.md.
func UpdateReadmeAlt(readmeContent, altText string) (string, error) {
	if !profileImgAltRe.MatchString(readmeContent) {
		return "", fmt.Errorf("profile image tag not found in README")
	}
	escaped := html.EscapeString(altText)
	updated := profileImgAltRe.ReplaceAllString(readmeContent, "${1}"+strings.ReplaceAll(escaped, "$", "$$")+"${2}")
	return updated, nil
}

// RenderSectionHeaderSVG renders a compact muted section label (580x24) matching TOP LANGUAGES.
func RenderSectionHeaderSVG(title string, theme config.Theme) string {
	const (
		width  = 580
		height = 24
	)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n",
		width, height, width, height, html.EscapeString(title))
	fmt.Fprintf(&b, `  <text x="0" y="17" font-family="%s" font-size="11" font-weight="600" letter-spacing="1.0" fill="%s">%s</text>`+"\n",
		fontMono, theme.Muted, html.EscapeString(title))
	b.WriteString("</svg>\n")
	return b.String()
}

// RenderRepoRowSVG renders a compact single-line clickable repository row (580x26) aligned to the left column.
// No description, restrained colors, language before stars, and a 500-star capped horizontal bar.
func RenderRepoRowSVG(repo github.FeaturedRepoStat, isLast bool, theme config.Theme) string {
	const (
		width = 580
		barX  = 378
		barY  = 11
		barW  = 118.0
		barH  = 4
	)
	height := 26
	if isLast {
		height = 36 // Extra breathing room + bottom hairline ending the section
	}

	starStr := formatStars(repo.Stars)
	altSummary := BuildRepoSummary(repo)
	fillW := starBarRatio(repo.Stars) * barW

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="repo-title repo-desc">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `  <title id="repo-title">%s</title>`+"\n", html.EscapeString(repo.Item.DisplayName))
	fmt.Fprintf(&b, `  <desc id="repo-desc">%s</desc>`+"\n", html.EscapeString(altSummary))

	// Repo name (calm body text, not loud accent)
	fmt.Fprintf(&b, `  <text x="0" y="17" font-family="%s" font-size="13.5" font-weight="500" fill="%s">%s</text>`+"\n",
		fontSans, theme.Text, html.EscapeString(repo.Item.DisplayName))

	// Language square + name (right before star bar)
	fmt.Fprintf(&b, `  <rect x="266" y="9" width="7" height="7" fill="%s"/>`+"\n", html.EscapeString(repo.Color))
	fmt.Fprintf(&b, `  <text x="279" y="17" font-family="%s" font-size="12" fill="%s">%s</text>`+"\n",
		fontMono, theme.Muted, html.EscapeString(repo.Language))

	// Flat horizontal star bar (soft purple, capped at 500 stars = 100%)
	fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="%.0f" height="%d" fill="%s"/>`+"\n", barX, barY, barW, barH, theme.BarTrack)
	if fillW > 0 {
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="%.1f" height="%d" fill="%s"/>`+"\n", barX, barY, fillW, barH, theme.SoftAccent)
	}

	// Star count + subtle star glyph
	fmt.Fprintf(&b, `  <text x="%d" y="17" text-anchor="end" font-family="%s" font-size="12.5" font-weight="500" fill="%s">%s<tspan fill="%s"> ★</tspan></text>`+"\n",
		width, fontMono, theme.Text, html.EscapeString(starStr), theme.Muted)

	if isLast {
		fmt.Fprintf(&b, `  <line x1="0" y1="33" x2="%d" y2="33" stroke="%s" stroke-width="1"/>`+"\n", width, theme.Hairline)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// BuildRepoSummary returns an accessible plain-text summary for one featured repo row.
func BuildRepoSummary(repo github.FeaturedRepoStat) string {
	return fmt.Sprintf("%s (%s, %s stars)", repo.Item.DisplayName, repo.Language, formatStars(repo.Stars))
}

// UpdateReadmeRepoAlts updates the alt attributes for all featured repo row <img> tags in README.md.
func UpdateReadmeRepoAlts(readmeContent string, repos []github.FeaturedRepoStat) string {
	updated := readmeContent
	for _, repo := range repos {
		pattern := fmt.Sprintf(`(<img\b[^>]*src="\./assets/generated/repo-%s-light\.svg"[^>]*\balt=")[^"]*(")`, regexp.QuoteMeta(repo.Item.Slug))
		re := regexp.MustCompile(pattern)
		escaped := html.EscapeString(BuildRepoSummary(repo))
		updated = re.ReplaceAllString(updated, "${1}"+strings.ReplaceAll(escaped, "$", "$$")+"${2}")
	}
	return updated
}

// starBarRatio computes a log-normalized fill ratio in [0, 1], saturating at 500 stars = 1.0.
func starBarRatio(stars int) float64 {
	if stars <= 0 {
		return 0
	}
	if stars >= 500 {
		return 1.0
	}
	return math.Log10(float64(stars)+1) / math.Log10(501)
}

// formatStars formats star counts compactly (e.g. 7, 549, 42.8k).
func formatStars(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%d", n)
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
