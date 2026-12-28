package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Kisechan/Kisechan/internal/config"
	"github.com/Kisechan/Kisechan/internal/github"
	"github.com/Kisechan/Kisechan/internal/render"
)

func main() {
	outDir := flag.String("out", "assets/generated", "output directory for generated SVGs")
	flag.Parse()

	token := os.Getenv("PROFILE_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, "error: PROFILE_TOKEN or GITHUB_TOKEN environment variable is required")
		os.Exit(1)
	}

	cfg := config.DefaultConfig()
	client := github.NewClient(token)

	// Display date in CST (UTC+8)
	cst := time.FixedZone("CST", 8*3600)
	now := time.Now().In(cst)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	metrics, err := client.FetchMetrics(ctx, cfg, now)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error fetching GitHub metrics: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "error creating output directory %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	themes := []config.Theme{config.LightTheme, config.DarkTheme}
	blogCallout, links := config.DefaultLinks()
	allLinks := append([]config.LinkItem{blogCallout}, links...)

	for _, theme := range themes {
		profilePath := filepath.Join(*outDir, fmt.Sprintf("profile-%s.svg", theme.Name))
		profileSVG := render.RenderProfileSVG(cfg, metrics, theme)
		if err := os.WriteFile(profilePath, []byte(profileSVG), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error writing %s: %v\n", profilePath, err)
			os.Exit(1)
		}

		for _, item := range allLinks {
			linkPath := filepath.Join(*outDir, fmt.Sprintf("%s-%s.svg", item.ID, theme.Name))
			linkSVG := render.RenderLinkSVG(item, theme)
			if err := os.WriteFile(linkPath, []byte(linkSVG), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "error writing %s: %v\n", linkPath, err)
				os.Exit(1)
			}
		}
	}

	fmt.Printf("Generated SVGs in %s (stars=%d, commits1y=%d, prs+reviews=%d, contributed=%d, langs=%d)\n",
		*outDir, metrics.TotalStars, metrics.Commits1Y, metrics.PRsAndReviews, metrics.ContributedTo, len(metrics.TopLanguages))
}
