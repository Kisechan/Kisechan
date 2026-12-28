package render

import (
	"strings"
	"testing"
	"time"

	"github.com/Kisechan/Kisechan/internal/config"
	"github.com/Kisechan/Kisechan/internal/github"
)

func TestRenderProfileSVG(t *testing.T) {
	cfg := config.DefaultConfig()
	m := github.Metrics{
		TotalStars:    178,
		Commits1Y:     1245,
		PRsAndReviews: 89,
		ContributedTo: 11,
		TopLanguages: []github.LanguageStat{
			{Name: "Python", Color: "#3572A5", Bytes: 2418278, Percent: 47.4},
			{Name: "Rust", Color: "#dea584", Bytes: 796467, Percent: 15.6},
			{Name: "TypeScript", Color: "#3178c6", Bytes: 406937, Percent: 8.0},
			{Name: "C++", Color: "#f34b7d", Bytes: 350617, Percent: 6.9},
			{Name: "Astro", Color: "#ff5a03", Bytes: 235008, Percent: 4.6},
			{Name: "JavaScript", Color: "#f1e05a", Bytes: 199475, Percent: 3.9},
			{Name: "Go", Color: "#00ADD8", Bytes: 160460, Percent: 3.2},
			{Name: "Typst", Color: "#239dad", Bytes: 153497, Percent: 3.0},
		},
		UpdatedAt: time.Date(2026, 12, 28, 4, 0, 0, 0, time.UTC),
	}

	for _, theme := range []config.Theme{config.LightTheme, config.DarkTheme} {
		svg := RenderProfileSVG(cfg, m, theme)
		if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(strings.TrimSpace(svg), "</svg>") {
			t.Fatalf("%s: invalid svg envelope", theme.Name)
		}
		for _, want := range []string{
			"<title id=\"profile-title\">", "<desc id=\"profile-desc\">",
			"KISECHAN", "METRICS", "COMMITS (ONE YEAR)", "JLU SE &#39;23",
			"1,245", "Python", "2.31 MB", "47.4%", "Go", "157 KB", "Typst", theme.Accent,
		} {
			if !strings.Contains(svg, want) {
				t.Errorf("%s: expected SVG to contain %q", theme.Name, want)
			}
		}
	}
}

func TestRenderLinkSVG(t *testing.T) {
	blog, links := config.DefaultLinks()
	all := append([]config.LinkItem{blog}, links...)
	for _, item := range all {
		svg := RenderLinkSVG(item, config.LightTheme)
		if !strings.Contains(svg, item.Label) {
			t.Errorf("link %s missing label %q", item.ID, item.Label)
		}
		if !strings.Contains(svg, config.LightTheme.Link) {
			t.Errorf("link %s missing kscn.uk purple link color", item.ID)
		}
	}
}

func TestUpdateReadmeAlt(t *testing.T) {
	in := `<picture><img width="580" src="./assets/generated/profile-light.svg" alt="old alt" /></picture>`
	out, err := UpdateReadmeAlt(in, `Kisechan (JLU SE '23) | 178 Stars & 1,245 Commits`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := `<picture><img width="580" src="./assets/generated/profile-light.svg" alt="Kisechan (JLU SE &#39;23) | 178 Stars &amp; 1,245 Commits" /></picture>`
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestFormatBytes(t *testing.T) {
	cases := map[int64]string{
		512:     "512 B",
		160460:  "157 KB",
		796467:  "778 KB",
		2418278: "2.31 MB",
	}
	for in, want := range cases {
		if got := formatBytes(in); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	cases := map[int]string{
		0:       "0",
		42:      "42",
		999:     "999",
		1000:    "1,000",
		1234567: "1,234,567",
	}
	for in, want := range cases {
		if got := formatNumber(in); got != want {
			t.Errorf("formatNumber(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestStarBarAndRepoRowSVG(t *testing.T) {
	if r := starBarRatio(0); r != 0 {
		t.Errorf("starBarRatio(0) = %v, want 0", r)
	}
	if r := starBarRatio(500); r != 1.0 {
		t.Errorf("starBarRatio(500) = %v, want 1.0", r)
	}
	if r := starBarRatio(42807); r != 1.0 {
		t.Errorf("starBarRatio(42807) = %v, want 1.0", r)
	}
	if r := starBarRatio(22); r < 0.45 || r > 0.55 {
		t.Errorf("starBarRatio(22) = %v, expected ~0.5", r)
	}
	if got := formatStars(42807); got != "42.8k" {
		t.Errorf("formatStars(42807) = %q, want 42.8k", got)
	}
	if got := formatStars(549); got != "549" {
		t.Errorf("formatStars(549) = %q, want 549", got)
	}

	hdr := RenderSectionHeaderSVG("PROJECTS", config.LightTheme)
	if !strings.Contains(hdr, "PROJECTS") {
		t.Errorf("section header missing expected label")
	}

	repo := github.FeaturedRepoStat{
		Item: config.RepoItem{
			Slug:        "db-engine",
			DisplayName: "Kisechan/db-engine",
		},
		Stars:    7,
		Language: "Rust",
		Color:    "#dea584",
		URL:      "https://github.com/Kisechan/db-engine",
	}
	row := RenderRepoRowSVG(repo, true, config.DarkTheme)
	for _, want := range []string{"Kisechan/db-engine", "Rust", ">7<tspan", config.DarkTheme.SoftAccent} {
		if !strings.Contains(row, want) {
			t.Errorf("repo row SVG missing %q", want)
		}
	}
}

