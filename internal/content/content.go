package content

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
)

// Project is a repository entry stored in data/projects.json.
type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	URL         string   `json:"url"`
	Source      string   `json:"source"` // github | forgejo
	Language    string   `json:"language"`
	Tags        []string `json:"tags"`
	Stars       int      `json:"stars"`
	Status      string   `json:"status"` // active | archived | wip
	Featured    bool     `json:"featured"`
	UpdatedAt   string   `json:"updated_at"`
	Cover       []string `json:"cover"`
}

// PostSummary is post metadata returned by the list endpoint.
type PostSummary struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Date        string   `json:"date"`
	Tags        []string `json:"tags"`
	ReadingTime int      `json:"reading_time"`
}

// Post is a full blog article.
type Post struct {
	PostSummary
	Content string `json:"content"`
}

type projectsFile struct {
	Projects []Project `json:"projects"`
}

// Store holds immutable content loaded once at startup.
type Store struct {
	Projects    []Project
	Posts       []Post
	postsBySlug map[string]Post
}

// Load reads data/projects.json from dataFS and content/blog/*.md from contentFS.
func Load(dataFS, contentFS fs.FS) (*Store, error) {
	projectData, err := fs.ReadFile(dataFS, "projects.json")
	if err != nil {
		return nil, fmt.Errorf("read projects.json: %w", err)
	}
	var pf projectsFile
	if err := json.Unmarshal(projectData, &pf); err != nil {
		return nil, fmt.Errorf("parse projects.json: %w", err)
	}
	for i := range pf.Projects {
		if pf.Projects[i].Tags == nil {
			pf.Projects[i].Tags = []string{}
		}
		if pf.Projects[i].Cover == nil {
			pf.Projects[i].Cover = []string{"#4F46E5", "#6366F1"}
		}
	}

	posts, err := loadPosts(contentFS)
	if err != nil {
		return nil, err
	}

	store := &Store{
		Projects:    pf.Projects,
		Posts:       posts,
		postsBySlug: make(map[string]Post, len(posts)),
	}
	for _, p := range posts {
		store.postsBySlug[p.Slug] = p
	}
	return store, nil
}

func loadPosts(contentFS fs.FS) ([]Post, error) {
	entries, err := fs.ReadDir(contentFS, "blog")
	if err != nil {
		return nil, fmt.Errorf("read content/blog: %w", err)
	}
	posts := make([]Post, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		raw, err := fs.ReadFile(contentFS, path.Join("blog", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read post %s: %w", entry.Name(), err)
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		post, err := parsePost(slug, string(raw))
		if err != nil {
			return nil, fmt.Errorf("parse post %s: %w", entry.Name(), err)
		}
		posts = append(posts, post)
	}
	sort.SliceStable(posts, func(i, j int) bool {
		if posts[i].Date == posts[j].Date {
			return posts[i].Slug < posts[j].Slug
		}
		return posts[i].Date > posts[j].Date
	})
	return posts, nil
}

func parsePost(slug, raw string) (Post, error) {
	meta, body, err := parseFrontmatter(raw)
	if err != nil {
		return Post{}, err
	}
	title := meta["title"]
	if title == "" {
		title = slug
	}
	date := normalizeDate(meta["date"])
	tags := parseTags(meta["tags"])
	post := Post{
		PostSummary: PostSummary{
			Slug:        slug,
			Title:       title,
			Description: meta["description"],
			Date:        date,
			Tags:        tags,
			ReadingTime: readingTime(body),
		},
		Content: strings.TrimSpace(body),
	}
	return post, nil
}

func parseFrontmatter(raw string) (map[string]string, string, error) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.TrimPrefix(raw, "\ufeff")
	if !strings.HasPrefix(raw, "---\n") {
		return map[string]string{}, raw, nil
	}
	rest := raw[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	header := ""
	body := ""
	if end == -1 {
		if strings.HasSuffix(rest, "\n---") {
			header = strings.TrimSuffix(rest, "\n---")
		} else {
			return nil, "", fmt.Errorf("unterminated frontmatter")
		}
	} else {
		header = rest[:end]
		body = rest[end+len("\n---\n"):]
	}

	meta := make(map[string]string)
	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if value == "" {
			// Support block list syntax: tags:\n  - Go
			var items []string
			for i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if !strings.HasPrefix(next, "- ") {
					break
				}
				items = append(items, strings.TrimSpace(strings.TrimPrefix(next, "- ")))
				i++
			}
			value = "[" + strings.Join(items, ", ") + "]"
		}
		meta[key] = stripQuotes(value)
	}
	return meta, body, nil
}

func stripQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func parseTags(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))
	seen := make(map[string]bool)
	for _, part := range parts {
		tag := stripQuotes(strings.TrimSpace(part))
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags
}

func normalizeDate(raw string) string {
	raw = strings.TrimSpace(stripQuotes(raw))
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"2006-01-02 15:04:05",
		"02 Jan 2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return raw
}

func readingTime(body string) int {
	words := len(strings.Fields(body))
	if words == 0 {
		return 1
	}
	minutes := (words + 199) / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}

// Post returns a full post by slug.
func (s *Store) Post(slug string) (Post, bool) {
	p, ok := s.postsBySlug[slug]
	return p, ok
}

// FeaturedProjects returns up to limit featured projects (or first projects if none featured).
func (s *Store) FeaturedProjects(limit int) []Project {
	result := make([]Project, 0, limit)
	for _, p := range s.Projects {
		if p.Featured {
			result = append(result, p)
			if len(result) == limit {
				return result
			}
		}
	}
	for _, p := range s.Projects {
		if len(result) == limit {
			break
		}
		if !p.Featured {
			result = append(result, p)
		}
	}
	return result
}

// LatestPosts returns up to limit newest post summaries.
func (s *Store) LatestPosts(limit int) []PostSummary {
	if limit > len(s.Posts) {
		limit = len(s.Posts)
	}
	result := make([]PostSummary, 0, limit)
	for _, p := range s.Posts[:limit] {
		result = append(result, p.PostSummary)
	}
	return result
}

// Summaries returns all post summaries.
func (s *Store) Summaries() []PostSummary {
	result := make([]PostSummary, 0, len(s.Posts))
	for _, p := range s.Posts {
		result = append(result, p.PostSummary)
	}
	return result
}
