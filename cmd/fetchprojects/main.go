package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/DenisHikk/habr-articlies-to-md/internal/content"
)

const projectsPath = "data/projects.json"

var coverPalettes = [][2]string{
	{"#4F46E5", "#0EA5E9"},
	{"#0F766E", "#14B8A6"},
	{"#7C3AED", "#A855F7"},
	{"#B45309", "#F59E0B"},
	{"#BE123C", "#FB7185"},
	{"#1D4ED8", "#38BDF8"},
	{"#334155", "#64748B"},
}

type projectsFile struct {
	Projects []content.Project `json:"projects"`
}

type fetchedRepo struct {
	Name        string
	Description string
	URL         string
	Source      string
	Language    string
	Tags        []string
	Stars       int
	UpdatedAt   string
}

func main() {
	offline := flag.Bool("offline", os.Getenv("OFFLINE") == "1", "skip network requests and keep current data")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	existing, err := readExisting(projectsPath)
	if err != nil {
		logger.Warn("existing projects.json not found or invalid, starting fresh", "err", err)
	}

	bySource := map[string][]content.Project{"github": {}, "forgejo": {}}
	for _, p := range existing {
		if _, ok := bySource[p.Source]; ok {
			bySource[p.Source] = append(bySource[p.Source], p)
		}
	}

	if !*offline {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if repos, err := fetchGitHub(ctx); err != nil {
			logger.Warn("github fetch failed, keeping existing github projects", "err", err)
		} else {
			logger.Info("github projects fetched", "count", len(repos))
			bySource["github"] = merge(bySource["github"], repos)
		}

		if repos, err := fetchForgejo(ctx); err != nil {
			logger.Warn("forgejo fetch failed, keeping existing forgejo projects", "err", err)
		} else {
			logger.Info("forgejo projects fetched", "count", len(repos))
			bySource["forgejo"] = merge(bySource["forgejo"], repos)
		}
	} else {
		logger.Info("offline mode: keeping existing projects.json")
	}

	projects := append(bySource["github"], bySource["forgejo"]...)
	if len(projects) == 0 {
		logger.Error("no projects available, refusing to write empty projects.json")
		os.Exit(1)
	}
	ensureFeatured(projects)

	// Stable ordering: featured first, then by stars desc, then name.
	sort.SliceStable(projects, func(i, j int) bool {
		if projects[i].Featured != projects[j].Featured {
			return projects[i].Featured
		}
		if projects[i].Stars != projects[j].Stars {
			return projects[i].Stars > projects[j].Stars
		}
		return projects[i].Name < projects[j].Name
	})

	out, err := json.MarshalIndent(projectsFile{Projects: projects}, "", "  ")
	if err != nil {
		logger.Error("marshal projects", "err", err)
		os.Exit(1)
	}
	out = append(out, '\n')
	if err := os.WriteFile(projectsPath, out, 0o644); err != nil {
		logger.Error("write projects.json", "err", err)
		os.Exit(1)
	}
	logger.Info("projects.json updated", "count", len(projects))
}

func readExisting(path string) ([]content.Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pf projectsFile
	if err := json.Unmarshal(raw, &pf); err != nil {
		return nil, err
	}
	return pf.Projects, nil
}

func merge(existing []content.Project, fetched []fetchedRepo) []content.Project {
	// Preserve curated metadata (status, featured, cover, tags) from existing entries.
	curated := make(map[string]content.Project, len(existing))
	for _, p := range existing {
		curated[p.Source+"/"+p.Name] = p
	}

	merged := make([]content.Project, 0, len(existing)+len(fetched))
	seen := make(map[string]bool)
	for _, repo := range fetched {
		key := repo.Source + "/" + repo.Name
		project := content.Project{
			Name:        repo.Name,
			Description: repo.Description,
			URL:         repo.URL,
			Source:      repo.Source,
			Language:    repo.Language,
			Tags:        repo.Tags,
			Stars:       repo.Stars,
			Status:      "active",
			UpdatedAt:   repo.UpdatedAt,
			Cover:       coverFor(repo.Name),
		}
		if prev, ok := curated[key]; ok {
			if prev.Description != "" && (project.Description == "" || strings.HasPrefix(prev.Description, "Personal")) {
				project.Description = prev.Description
			}
			if prev.Status != "" {
				project.Status = prev.Status
			}
			project.Featured = prev.Featured
			if len(prev.Cover) == 2 {
				project.Cover = prev.Cover
			}
			if len(prev.Tags) > 0 {
				project.Tags = prev.Tags
			}
		}
		merged = append(merged, project)
		seen[key] = true
	}
	// Keep existing entries that were not returned (private repos, curated examples, network issues).
	for _, prev := range existing {
		if !seen[prev.Source+"/"+prev.Name] {
			merged = append(merged, prev)
		}
	}
	return merged
}

func ensureFeatured(projects []content.Project) {
	for _, p := range projects {
		if p.Featured {
			return
		}
	}
	sort.SliceStable(projects, func(i, j int) bool {
		if projects[i].Stars != projects[j].Stars {
			return projects[i].Stars > projects[j].Stars
		}
		return projects[i].Name < projects[j].Name
	})
	for i := 0; i < len(projects) && i < 3; i++ {
		projects[i].Featured = true
	}
}

func coverFor(name string) []string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	p := coverPalettes[int(h.Sum32())%len(coverPalettes)]
	return []string{p[0], p[1]}
}

func fetchGitHub(ctx context.Context) ([]fetchedRepo, error) {
	user := envOr("GITHUB_USER", "DenisHikk")
	url := fmt.Sprintf("https://api.github.com/users/%s/repos?per_page=100&sort=updated", user)
	headers := map[string]string{
		"Accept":     "application/vnd.github+json",
		"User-Agent": "denlab-build",
	}
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	var raw []struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		HTMLURL     string   `json:"html_url"`
		Language    string   `json:"language"`
		Stars       int      `json:"stargazers_count"`
		UpdatedAt   string   `json:"updated_at"`
		Topics      []string `json:"topics"`
		Fork        bool     `json:"fork"`
	}
	if err := getJSON(ctx, url, headers, &raw); err != nil {
		return nil, err
	}
	repos := make([]fetchedRepo, 0, len(raw))
	for _, r := range raw {
		if r.Fork {
			continue
		}
		lang := r.Language
		if lang == "" {
			lang = "Other"
		}
		tags := r.Topics
		if len(tags) == 0 {
			tags = []string{lang}
		}
		if len(tags) > 4 {
			tags = tags[:4]
		}
		repos = append(repos, fetchedRepo{
			Name:        r.Name,
			Description: r.Description,
			URL:         r.HTMLURL,
			Source:      "github",
			Language:    lang,
			Tags:        normalizeTags(tags),
			Stars:       r.Stars,
			UpdatedAt:   datePart(r.UpdatedAt),
		})
	}
	return repos, nil
}

func fetchForgejo(ctx context.Context) ([]fetchedRepo, error) {
	base := strings.TrimRight(os.Getenv("FORGEJO_URL"), "/")
	if base == "" {
		return nil, errors.New("FORGEJO_URL is not configured")
	}
	user := envOr("FORGEJO_USER", "denis")
	url := fmt.Sprintf("%s/api/v1/users/%s/repos?limit=50", base, user)
	headers := map[string]string{"User-Agent": "denlab-build"}
	if token := os.Getenv("FORGEJO_TOKEN"); token != "" {
		headers["Authorization"] = "token " + token
	}
	var raw []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		HTMLURL     string `json:"html_url"`
		Language    string `json:"language"`
		Stars       int    `json:"stars_count"`
		UpdatedAt   string `json:"updated_at"`
		Fork        bool   `json:"fork"`
	}
	if err := getJSON(ctx, url, headers, &raw); err != nil {
		return nil, err
	}
	repos := make([]fetchedRepo, 0, len(raw))
	for _, r := range raw {
		if r.Fork {
			continue
		}
		lang := r.Language
		if lang == "" {
			lang = "Other"
		}
		repos = append(repos, fetchedRepo{
			Name:        r.Name,
			Description: r.Description,
			URL:         r.HTMLURL,
			Source:      "forgejo",
			Language:    lang,
			Tags:        []string{lang},
			Stars:       r.Stars,
			UpdatedAt:   datePart(r.UpdatedAt),
		})
	}
	return repos, nil
}

func getJSON(ctx context.Context, url string, headers map[string]string, dst any) error {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, 10<<20))
	return dec.Decode(dst)
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || seen[strings.ToLower(t)] {
			continue
		}
		seen[strings.ToLower(t)] = true
		out = append(out, t)
	}
	return out
}

func datePart(raw string) string {
	if len(raw) >= 10 {
		return raw[:10]
	}
	return raw
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
