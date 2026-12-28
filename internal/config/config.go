package config

// Theme defines the kscn.uk-synced color tokens for a light or dark SVG render.
type Theme struct {
	Name       string
	Accent     string // Primary purple (--color-accent)
	SoftAccent string // Restrained purple for secondary bars
	Link       string // Interactive purple (--color-link)
	Heading    string // High-contrast title (--color-accent-2)
	Text       string // Body text (--color-global-text)
	Muted      string // Secondary metadata (--color-muted)
	Hairline   string // Subtle 1px editorial divider
	BarTrack   string // Subtle track behind bars
	Separator  string // Slash separator between links
}

var (
	LightTheme = Theme{
		Name:       "light",
		Accent:     "#5C3093",
		SoftAccent: "#8F74B8",
		Link:       "#6D43A6",
		Heading:    "#121212",
		Text:       "#22272A",
		Muted:      "#5D6370",
		Hairline:   "#E4DFEC",
		BarTrack:   "#EFEBF5",
		Separator:  "#C5BED2",
	}

	DarkTheme = Theme{
		Name:       "dark",
		Accent:     "#D8BFFF",
		SoftAccent: "#9C84C9",
		Link:       "#C5AAF8",
		Heading:    "#EDEDED",
		Text:       "#C9C9C9",
		Muted:      "#B7B3C2",
		Hairline:   "#302F3B",
		BarTrack:   "#262530",
		Separator:  "#545166",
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
		Width:  268,
	}
	links = []LinkItem{
		{ID: "link-home", Label: "kscn.uk", URL: "https://kscn.uk", Width: 56, LeadSep: false},
		{ID: "link-x", Label: "X", URL: "https://x.com/Kiseplatinyl", Width: 32, LeadSep: true},
		{ID: "link-zhihu", Label: "Zhihu", URL: "https://www.zhihu.com/people/kisechan", Width: 58, LeadSep: true},
		{ID: "link-email", Label: "akarin@kscn.uk", URL: "mailto:akarin@kscn.uk", Width: 128, LeadSep: true},
	}
	return blogCallout, links
}

// RepoItem defines a featured repository row in the profile ledger.
type RepoItem struct {
	Slug        string // Used for generated SVG filename (repo-<slug>-{light,dark}.svg)
	Owner       string
	Name        string
	DisplayName string // Label shown in the SVG (e.g. "Kisechan/db-engine" or "defectedrobot-preliminary")
	Summary     string // Concise single-line English description
	Group       string // "projects" or "contributions"
	FallbackLang  string
	FallbackColor string
}

// DefaultFeaturedRepos returns the curated PROJECTS and CONTRIBUTIONS lists.
func DefaultFeaturedRepos() (projects []RepoItem, contributions []RepoItem) {
	projects = []RepoItem{
		{
			Slug:          "kashi-emojilize",
			Owner:         "Kisechan",
			Name:          "kashi-emojilize",
			DisplayName:   "kashi-emojilize",
			Group:         "projects",
			FallbackLang:  "TypeScript",
			FallbackColor: "#3178c6",
		},
		{
			Slug:          "db-engine",
			Owner:         "Kisechan",
			Name:          "db-engine",
			DisplayName:   "db-engine",
			Group:         "projects",
			FallbackLang:  "Rust",
			FallbackColor: "#dea584",
		},
		{
			Slug:          "recall",
			Owner:         "wendaining",
			Name:          "recall",
			DisplayName:   "wendaining/recall",
			Group:         "projects",
			FallbackLang:  "Rust",
			FallbackColor: "#dea584",
		},
		{
			Slug:          "cf-r2-uploader",
			Owner:         "Kisechan",
			Name:          "cf-r2-uploader",
			DisplayName:   "cf-r2-uploader",
			Group:         "projects",
			FallbackLang:  "Swift",
			FallbackColor: "#F05138",
		},
	}

	contributions = []RepoItem{
		{
			Slug:          "github-chinese",
			Owner:         "maboloshi",
			Name:          "github-chinese",
			DisplayName:   "maboloshi/github-chinese",
			Group:         "contributions",
			FallbackLang:  "JavaScript",
			FallbackColor: "#f1e05a",
		},
		{
			Slug:          "open-jlu",
			Owner:         "userElaina",
			Name:          "Open-JLU",
			DisplayName:   "userElaina/Open-JLU",
			Group:         "contributions",
			FallbackLang:  "Markdown",
			FallbackColor: "#8B7AA8",
		},
	}
	return projects, contributions
}

