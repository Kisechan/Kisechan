package config

// Theme defines the kscn.uk-synced color tokens for a light or dark SVG render.
type Theme struct {
	Name      string
	Accent    string // Primary purple (--color-accent)
	Link      string // Interactive purple (--color-link)
	Heading   string // High-contrast title (--color-accent-2)
	Text      string // Body text (--color-global-text)
	Muted     string // Secondary metadata (--color-muted)
	Hairline  string // Subtle 1px editorial divider
	BarTrack  string // Subtle track behind language bar
	Separator string // Slash separator between links
}

var (
	LightTheme = Theme{
		Name:      "light",
		Accent:    "#5C3093",
		Link:      "#6D43A6",
		Heading:   "#121212",
		Text:      "#22272A",
		Muted:     "#5D6370",
		Hairline:  "#E4DFEC",
		BarTrack:  "#EFEBF5",
		Separator: "#C5BED2",
	}

	DarkTheme = Theme{
		Name:      "dark",
		Accent:    "#D8BFFF",
		Link:      "#C5AAF8",
		Heading:   "#EDEDED",
		Text:      "#C9C9C9",
		Muted:     "#B7B3C2",
		Hairline:  "#302F3B",
		BarTrack:  "#262530",
		Separator: "#545166",
	}
)

// ProfileConfig holds static profile metadata and repository filtering rules.
type ProfileConfig struct {
	Username        string
	HeaderTitle     string
	HeaderSubtitle  string
	Affiliation     string
	Interests       string
	StackLine       string
	ExcludedRepos   map[string]bool
	HiddenLanguages map[string]bool
	MaxLanguages    int
}

// DefaultConfig returns Kisechan's audited profile configuration.
func DefaultConfig() ProfileConfig {
	return ProfileConfig{
		Username:       "Kisechan",
		HeaderTitle:    "KISECHAN",
		HeaderSubtitle: "METRICS",
		Affiliation:    "JLU SE '23 → SJTU SAI '27",
		Interests:      "Embodied Intelligence, Multimodal Learning, Systems",
		StackLine:      "Rust  /  Go  /  TypeScript  /  Python  /  Typst",
		ExcludedRepos: map[string]bool{
			// Legacy / course / static repos previously excluded
			"Kisechan/Blog-Source":             true,
			"Kisechan/Status":                  true,
			"Kisechan/Kisechan.github.io":      true,
			"Kisechan/Algorithm":               true,
			"Kisechan/StatusLive-Self":         true,
			"Kisechan/cpp-assignments":         true,
			"Kisechan/Java-Assignments":        true,
			"Kisechan/ordering-system":         true,
			"Kisechan/takeout-ordering-system": true,
			// Audited noise / upstream mirrors / profile repo
			"Kisechan/Kisechan":             true,
			"Kisechan/paper-trace":          true,
			"Kisechan/Picture-Bed-Kisechan": true,
			"wendaining/seekdb":             true,
			"wendaining/powercontext":       true,
		},
		HiddenLanguages: map[string]bool{
			"HTML":             true,
			"CSS":              true,
			"SCSS":             true,
			"Stylus":           true,
			"EJS":              true,
			"Jupyter Notebook": true,
			"TeX":              true,
			"CMake":            true,
			"QMake":            true,
			"Dockerfile":       true,
			"Makefile":         true,
			"PowerShell":       true,
			"Go Template":      true,
		},
		MaxLanguages: 8,
	}
}

// LinkItem defines a flat typographic clickable link SVG.
type LinkItem struct {
	ID      string
	Prefix  string // Optional muted leading text (e.g. "Blog & notes at ")
	Label   string // Interactive link text in kscn.uk purple
	URL     string
	Trail   string // Optional trailing glyph such as "↗"
	Width   int
	LeadSep bool // Whether to render a muted "/" separator on the left
}

// DefaultLinks returns the blog link and direct contact links.
func DefaultLinks() (blogCallout LinkItem, links []LinkItem) {
	blogCallout = LinkItem{
		ID:     "link-blog-note",
		Prefix: "Notes and essays at ",
		Label:  "kscn.uk/blog",
		URL:    "https://kscn.uk/blog",
		Trail:  "↗",
		Width:  232,
	}
	links = []LinkItem{
		{ID: "link-home", Label: "kscn.uk", URL: "https://kscn.uk", Width: 48, LeadSep: false},
		{ID: "link-x", Label: "X", URL: "https://x.com/Kiseplatinyl", Width: 28, LeadSep: true},
		{ID: "link-telegram", Label: "Telegram", URL: "https://t.me/kiseplatinyl", Width: 72, LeadSep: true},
		{ID: "link-zhihu", Label: "Zhihu", URL: "https://www.zhihu.com/people/kisechan", Width: 50, LeadSep: true},
		{ID: "link-email", Label: "akarin@kscn.uk", URL: "mailto:akarin@kscn.uk", Width: 112, LeadSep: true},
	}
	return blogCallout, links
}
