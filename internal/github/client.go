package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Kisechan/Kisechan/internal/config"
)

const graphqlEndpoint = "https://api.github.com/graphql"

// LanguageStat holds aggregated byte count and share for one programming language.
type LanguageStat struct {
	Name    string
	Color   string
	Bytes   int64
	Percent float64
}

// FeaturedRepoStat holds live GitHub metadata for one curated repository row.
type FeaturedRepoStat struct {
	Item     config.RepoItem
	Stars    int
	Language string
	Color    string
	URL      string
}

// Metrics holds the cleaned GitHub profile statistics used for SVG rendering.
type Metrics struct {
	TotalStars    int
	Commits1Y     int
	PRsAndReviews int
	ContributedTo int
	TopLanguages  []LanguageStat
	Projects      []FeaturedRepoStat
	Contributions []FeaturedRepoStat
	UpdatedAt     time.Time
}

// Client queries the GitHub GraphQL v4 API.
type Client struct {
	Token      string
	HTTPClient *http.Client
	Endpoint   string
}

// NewClient creates a new GitHub GraphQL client.
func NewClient(token string) *Client {
	return &Client{
		Token: token,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		Endpoint: graphqlEndpoint,
	}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type summaryResponse struct {
	Data struct {
		User struct {
			ContributionsCollection struct {
				TotalCommitContributions            int `json:"totalCommitContributions"`
				RestrictedContributionsCount        int `json:"restrictedContributionsCount"`
				TotalPullRequestContributions       int `json:"totalPullRequestContributions"`
				TotalPullRequestReviewContributions int `json:"totalPullRequestReviewContributions"`
			} `json:"contributionsCollection"`
			RepositoriesContributedTo struct {
				TotalCount int `json:"totalCount"`
			} `json:"repositoriesContributedTo"`
		} `json:"user"`
	} `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type reposResponse struct {
	Data struct {
		User struct {
			Repositories struct {
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []repoNode `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	} `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type repoNode struct {
	NameWithOwner  string `json:"nameWithOwner"`
	IsPrivate      bool   `json:"isPrivate"`
	StargazerCount int    `json:"stargazerCount"`
	Languages      struct {
		Edges []struct {
			Size int64 `json:"size"`
			Node struct {
				Name  string `json:"name"`
				Color string `json:"color"`
			} `json:"node"`
		} `json:"edges"`
	} `json:"languages"`
}

const summaryQuery = `
query($login: String!, $from: DateTime!, $to: DateTime!) {
  user(login: $login) {
    contributionsCollection(from: $from, to: $to) {
      totalCommitContributions
      restrictedContributionsCount
      totalPullRequestContributions
      totalPullRequestReviewContributions
    }
    repositoriesContributedTo(contributionTypes: [COMMIT, PULL_REQUEST], includeUserRepositories: false) {
      totalCount
    }
  }
}
`

const reposQuery = `
query($login: String!, $cursor: String) {
  user(login: $login) {
    repositories(
      first: 100
      after: $cursor
      ownerAffiliations: [OWNER, COLLABORATOR, ORGANIZATION_MEMBER]
      isFork: false
      orderBy: {field: UPDATED_AT, direction: DESC}
    ) {
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        nameWithOwner
        isPrivate
        stargazerCount
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges {
            size
            node {
              name
              color
            }
          }
        }
      }
    }
  }
}
`

func (c *Client) doGraphQL(ctx context.Context, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(graphQLRequest{
		Query:     query,
		Variables: vars,
	})
	if err != nil {
		return fmt.Errorf("marshal graphql request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create graphql request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Kisechan-Profile-Generator/1.0")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute graphql request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read graphql response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("graphql http %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("decode graphql response: %w", err)
	}
	return nil
}

// FetchMetrics fetches contributions, stars, and filtered language statistics for the configured user.
func (c *Client) FetchMetrics(ctx context.Context, cfg config.ProfileConfig, now time.Time) (Metrics, error) {
	to := now.UTC()
	from := to.AddDate(-1, 0, 0)

	var summary summaryResponse
	if err := c.doGraphQL(ctx, summaryQuery, map[string]any{
		"login": cfg.Username,
		"from":  from.Format(time.RFC3339),
		"to":    to.Format(time.RFC3339),
	}, &summary); err != nil {
		return Metrics{}, fmt.Errorf("fetch summary: %w", err)
	}
	if len(summary.Errors) > 0 {
		return Metrics{}, fmt.Errorf("summary graphql error: %s", summary.Errors[0].Message)
	}

	var allRepos []repoNode
	var cursor any = nil
	for {
		var page reposResponse
		if err := c.doGraphQL(ctx, reposQuery, map[string]any{
			"login":  cfg.Username,
			"cursor": cursor,
		}, &page); err != nil {
			return Metrics{}, fmt.Errorf("fetch repos: %w", err)
		}
		if len(page.Errors) > 0 {
			return Metrics{}, fmt.Errorf("repos graphql error: %s", page.Errors[0].Message)
		}
		allRepos = append(allRepos, page.Data.User.Repositories.Nodes...)
		if !page.Data.User.Repositories.PageInfo.HasNextPage || page.Data.User.Repositories.PageInfo.EndCursor == "" {
			break
		}
		cursor = page.Data.User.Repositories.PageInfo.EndCursor
	}

	stars, topLangs := AggregateRepos(allRepos, cfg)
	cc := summary.Data.User.ContributionsCollection

	projectItems, contribItems := config.DefaultFeaturedRepos()
	allFeatured := append(append([]config.RepoItem{}, projectItems...), contribItems...)
	featuredStats, err := c.fetchFeaturedRepos(ctx, allFeatured)
	if err != nil {
		return Metrics{}, fmt.Errorf("fetch featured repos: %w", err)
	}

	var projects, contributions []FeaturedRepoStat
	for _, st := range featuredStats {
		if st.Item.Group == "contributions" {
			contributions = append(contributions, st)
		} else {
			projects = append(projects, st)
		}
	}
	sortByStarsDesc := func(list []FeaturedRepoStat) {
		sort.Slice(list, func(i, j int) bool {
			if list[i].Stars != list[j].Stars {
				return list[i].Stars > list[j].Stars
			}
			return list[i].Item.DisplayName < list[j].Item.DisplayName
		})
	}
	sortByStarsDesc(projects)
	sortByStarsDesc(contributions)

	return Metrics{
		TotalStars:    stars,
		Commits1Y:     cc.TotalCommitContributions + cc.RestrictedContributionsCount,
		PRsAndReviews: cc.TotalPullRequestContributions + cc.TotalPullRequestReviewContributions,
		ContributedTo: summary.Data.User.RepositoriesContributedTo.TotalCount,
		TopLanguages:  topLangs,
		Projects:      projects,
		Contributions: contributions,
		UpdatedAt:     now,
	}, nil
}

type featuredRepoNode struct {
	URL             string `json:"url"`
	StargazerCount  int    `json:"stargazerCount"`
	PrimaryLanguage *struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"primaryLanguage"`
}

func (c *Client) fetchFeaturedRepos(ctx context.Context, items []config.RepoItem) ([]FeaturedRepoStat, error) {
	if len(items) == 0 {
		return nil, nil
	}

	var q strings.Builder
	q.WriteString("query {\n")
	for i, item := range items {
		fmt.Fprintf(&q, "  r%d: repository(owner: %q, name: %q) {\n    url\n    stargazerCount\n    primaryLanguage { name color }\n  }\n",
			i, item.Owner, item.Name)
	}
	q.WriteString("}\n")

	var resp struct {
		Data   map[string]*featuredRepoNode `json:"data"`
		Errors []graphQLError               `json:"errors"`
	}
	if err := c.doGraphQL(ctx, q.String(), nil, &resp); err != nil {
		return nil, err
	}
	if len(resp.Errors) > 0 && len(resp.Data) == 0 {
		return nil, fmt.Errorf("featured repos graphql error: %s", resp.Errors[0].Message)
	}

	out := make([]FeaturedRepoStat, 0, len(items))
	for i, item := range items {
		key := fmt.Sprintf("r%d", i)
		node := resp.Data[key]
		stat := FeaturedRepoStat{
			Item:     item,
			Language: item.FallbackLang,
			Color:    item.FallbackColor,
			URL:      fmt.Sprintf("https://github.com/%s/%s", item.Owner, item.Name),
		}
		if node != nil {
			stat.Stars = node.StargazerCount
			if node.URL != "" {
				stat.URL = node.URL
			}
			if node.PrimaryLanguage != nil && node.PrimaryLanguage.Name != "" {
				stat.Language = node.PrimaryLanguage.Name
				if node.PrimaryLanguage.Color != "" {
					stat.Color = node.PrimaryLanguage.Color
				}
			}
		}
		if stat.Color == "" {
			stat.Color = "#8B7AA8"
		}
		out = append(out, stat)
	}
	return out, nil
}

// AggregateRepos computes owned-repo star totals and filtered language shares across owned & org repos.
func AggregateRepos(repos []repoNode, cfg config.ProfileConfig) (int, []LanguageStat) {
	ownerPrefix := strings.ToLower(cfg.Username) + "/"
	totalStars := 0

	langBytes := make(map[string]int64)
	langColors := make(map[string]string)

	for _, r := range repos {
		if strings.HasPrefix(strings.ToLower(r.NameWithOwner), ownerPrefix) {
			totalStars += r.StargazerCount
		}
		if cfg.ExcludedRepos[r.NameWithOwner] {
			continue
		}
		for _, edge := range r.Languages.Edges {
			name := edge.Node.Name
			if name == "" || cfg.HiddenLanguages[name] || edge.Size <= 0 {
				continue
			}
			langBytes[name] += edge.Size
			if edge.Node.Color != "" && langColors[name] == "" {
				langColors[name] = edge.Node.Color
			}
		}
	}

	var totalBytes int64
	stats := make([]LanguageStat, 0, len(langBytes))
	for name, sz := range langBytes {
		totalBytes += sz
		color := langColors[name]
		if color == "" {
			color = "#8B7AA8"
		}
		stats = append(stats, LanguageStat{
			Name:  name,
			Color: color,
			Bytes: sz,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Bytes != stats[j].Bytes {
			return stats[i].Bytes > stats[j].Bytes
		}
		return stats[i].Name < stats[j].Name
	})

	if cfg.MaxLanguages > 0 && len(stats) > cfg.MaxLanguages {
		stats = stats[:cfg.MaxLanguages]
	}

	if totalBytes > 0 {
		for i := range stats {
			stats[i].Percent = float64(stats[i].Bytes) * 100.0 / float64(totalBytes)
		}
	}

	return totalStars, stats
}
