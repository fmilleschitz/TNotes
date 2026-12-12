package git

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	ProviderGitHub = "github"
	ProviderGitLab = "gitlab"

	maxReviewPages = 3
)

// RemoteInfo describes the parsed GitHub or GitLab hosting target for a Git remote URL.
type RemoteInfo struct {
	Provider          string `json:"provider"` // "github" or "gitlab"
	Host              string `json:"host"`
	APIHost           string `json:"apiHost"` // actual host of APIBaseURL used for token scoping
	APIBaseURL        string `json:"apiBaseUrl"`
	Owner             string `json:"owner"`
	Repo              string `json:"repo"`
	ProjectPath       string `json:"projectPath"` // e.g. "owner/repo" or "group/sub/repo"
	WebURL            string `json:"webUrl"`
	HasToken          bool   `json:"hasToken"`
	CrossHostOverride bool   `json:"crossHostOverride,omitempty"`
}

// PullRequest represents a GitHub Pull Request or GitLab Merge Request.
type PullRequest struct {
	Number       int    `json:"number"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	State        string `json:"state"`
	Author       string `json:"author"`
	SourceBranch string `json:"sourceBranch"`
	TargetBranch string `json:"targetBranch"`
	URL          string `json:"url"`
	Draft        bool   `json:"draft"`
	UpdatedAt    string `json:"updatedAt"`
	HeadSHA      string `json:"headSha,omitempty"`
}

// CreatePRRequest specifies parameters for opening a Pull Request or Merge Request.
type CreatePRRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	SourceBranch string `json:"sourceBranch"`
	TargetBranch string `json:"targetBranch"`
	Draft        bool   `json:"draft"`
}

// ReviewComment represents an inline code-review comment anchored to a file and line.
type ReviewComment struct {
	ID           string `json:"id"`
	Path         string `json:"path"`
	Line         int    `json:"line"`
	Side         string `json:"side"` // "RIGHT" or "LEFT"
	Author       string `json:"author"`
	Body         string `json:"body"`
	CreatedAt    string `json:"createdAt"`
	Resolved     bool   `json:"resolved"`
	DiscussionID string `json:"discussionId,omitempty"`
	URL          string `json:"url,omitempty"`
}

// TokenStore persists personal access tokens per host in the user's private app config dir (0600).
// Tokens are never written inside the Git workspace or `.doceditor/`.
type TokenStore struct {
	mu       sync.RWMutex
	filePath string
	tokens   map[string]string
}

// NewTokenStore loads (or initializes) a local per-host token store at filePath.
func NewTokenStore(filePath string) *TokenStore {
	ts := &TokenStore{
		filePath: filePath,
		tokens:   make(map[string]string),
	}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &ts.tokens)
		}
	}
	return ts
}

// Get returns a saved token strictly scoped to targetHost (the actual API destination host).
// Environment variable fallbacks (GITHUB_TOKEN / GH_TOKEN / GITLAB_TOKEN) are strictly
// restricted to official github.com / api.github.com and gitlab.com hosts to prevent exfiltration.
func (s *TokenStore) Get(targetHost string, provider string) string {
	targetHost = strings.ToLower(strings.TrimSpace(targetHost))
	if targetHost == "" {
		return ""
	}
	s.mu.RLock()
	tok := s.tokens[targetHost]
	// For official GitHub API, allow lookup under "github.com" as well as "api.github.com".
	if tok == "" && targetHost == "api.github.com" {
		tok = s.tokens["github.com"]
	}
	s.mu.RUnlock()
	if tok != "" {
		return tok
	}

	switch provider {
	case ProviderGitHub:
		if targetHost == "github.com" || targetHost == "api.github.com" {
			if v := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); v != "" {
				return v
			}
			if v := strings.TrimSpace(os.Getenv("GH_TOKEN")); v != "" {
				return v
			}
		}
	case ProviderGitLab:
		if targetHost == "gitlab.com" {
			if v := strings.TrimSpace(os.Getenv("GITLAB_TOKEN")); v != "" {
				return v
			}
		}
	}
	return ""
}

// Set stores or clears (when token is empty) a token for host with 0600 file permissions.
func (s *TokenStore) Set(host string, token string) error {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return errors.New("host is required")
	}
	token = strings.TrimSpace(token)

	s.mu.Lock()
	if token == "" {
		delete(s.tokens, host)
	} else {
		s.tokens[host] = token
	}
	data, err := json.MarshalIndent(s.tokens, "", "  ")
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if s.filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
		return fmt.Errorf("create token store dir: %w", err)
	}
	return os.WriteFile(s.filePath, data, 0o600)
}

// ParseRemoteURL parses HTTPS or SSH Git remote URLs into a structured GitHub or GitLab RemoteInfo.
// Optional providerOverride ("github"|"gitlab") and apiBaseOverride support self-hosted instances.
// apiBaseOverride must use https:// (except loopback for local tests); APIHost records the actual
// destination host so tokens stored for one host are never exfiltrated to another host.
func ParseRemoteURL(rawURL string, providerOverride string, apiBaseOverride string) (RemoteInfo, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return RemoteInfo{}, errors.New("empty git remote URL")
	}

	var host, pathPart string

	// SCP-like SSH format: git@github.com:owner/repo.git
	if !strings.Contains(rawURL, "://") && strings.Contains(rawURL, ":") {
		atIdx := strings.IndexByte(rawURL, '@')
		colonIdx := strings.IndexByte(rawURL, ':')
		if colonIdx > 0 && (atIdx == -1 || colonIdx > atIdx) {
			host = rawURL[atIdx+1 : colonIdx]
			pathPart = rawURL[colonIdx+1:]
		}
	} else {
		u, err := url.Parse(rawURL)
		if err != nil {
			return RemoteInfo{}, fmt.Errorf("parse remote URL: %w", err)
		}
		host = u.Hostname()
		pathPart = strings.TrimPrefix(u.Path, "/")
	}

	host = strings.ToLower(strings.TrimSpace(host))
	pathPart = strings.TrimSuffix(strings.Trim(pathPart, "/"), ".git")
	if host == "" || !strings.Contains(pathPart, "/") {
		return RemoteInfo{}, fmt.Errorf("unsupported git remote URL %q", rawURL)
	}

	segments := strings.Split(pathPart, "/")
	repo := segments[len(segments)-1]
	owner := strings.Join(segments[:len(segments)-1], "/")

	provider := strings.ToLower(strings.TrimSpace(providerOverride))
	if provider != ProviderGitHub && provider != ProviderGitLab {
		switch {
		case strings.Contains(host, "gitlab"):
			provider = ProviderGitLab
		case strings.Contains(host, "github"):
			provider = ProviderGitHub
		default:
			provider = ProviderGitHub
		}
	}

	apiBase := strings.TrimRight(strings.TrimSpace(apiBaseOverride), "/")
	if apiBase == "" {
		switch provider {
		case ProviderGitHub:
			if host == "github.com" {
				apiBase = "https://api.github.com"
			} else {
				apiBase = "https://" + host + "/api/v3"
			}
		case ProviderGitLab:
			apiBase = "https://" + host + "/api/v4"
		}
	}

	parsedAPI, err := url.Parse(apiBase)
	if err != nil || parsedAPI.Hostname() == "" {
		return RemoteInfo{}, fmt.Errorf("invalid review API base URL %q", apiBase)
	}
	apiHost := strings.ToLower(parsedAPI.Hostname())
	isLoopback := apiHost == "127.0.0.1" || apiHost == "localhost" || apiHost == "::1"
	if parsedAPI.Scheme != "https" && (parsedAPI.Scheme != "http" || !isLoopback) {
		return RemoteInfo{}, fmt.Errorf("review API base URL must use https:// (got %q)", apiBase)
	}

	sameOrigin := apiHost == host || (host == "github.com" && apiHost == "api.github.com")

	return RemoteInfo{
		Provider:          provider,
		Host:              host,
		APIHost:           apiHost,
		APIBaseURL:        apiBase,
		Owner:             owner,
		Repo:              repo,
		ProjectPath:       pathPart,
		WebURL:            fmt.Sprintf("https://%s/%s", host, pathPart),
		CrossHostOverride: !sameOrigin,
	}, nil
}

// ReviewClient talks to GitHub REST API v3 and GitLab REST API v4 using Go stdlib net/http.
type ReviewClient struct {
	httpClient *http.Client
}

// NewReviewClient creates a ReviewClient with a sensible HTTP timeout.
func NewReviewClient() *ReviewClient {
	return &ReviewClient{
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

// ListPullRequests lists Pull Requests (GitHub) or Merge Requests (GitLab).
func (c *ReviewClient) ListPullRequests(ctx context.Context, remote RemoteInfo, token string, state string) ([]PullRequest, error) {
	state = strings.ToLower(strings.TrimSpace(state))
	if state == "" {
		state = "open"
	}
	switch remote.Provider {
	case ProviderGitHub:
		return c.listGitHubPRs(ctx, remote, token, state)
	case ProviderGitLab:
		return c.listGitLabMRs(ctx, remote, token, state)
	default:
		return nil, fmt.Errorf("unsupported review provider %q", remote.Provider)
	}
}

// CreatePullRequest opens a new Pull Request (GitHub) or Merge Request (GitLab).
func (c *ReviewClient) CreatePullRequest(ctx context.Context, remote RemoteInfo, token string, req CreatePRRequest) (PullRequest, error) {
	if strings.TrimSpace(token) == "" {
		return PullRequest{}, fmt.Errorf("an API token is required to create a PR/MR on %s", remote.APIHost)
	}
	if strings.TrimSpace(req.Title) == "" {
		return PullRequest{}, errors.New("pull/merge request title is required")
	}
	if strings.TrimSpace(req.SourceBranch) == "" || strings.TrimSpace(req.TargetBranch) == "" {
		return PullRequest{}, errors.New("source and target branches are required")
	}
	switch remote.Provider {
	case ProviderGitHub:
		return c.createGitHubPR(ctx, remote, token, req)
	case ProviderGitLab:
		return c.createGitLabMR(ctx, remote, token, req)
	default:
		return PullRequest{}, fmt.Errorf("unsupported review provider %q", remote.Provider)
	}
}

// ListReviewComments returns all inline file/line review comments for a PR or MR (paginated).
func (c *ReviewClient) ListReviewComments(ctx context.Context, remote RemoteInfo, token string, prNumber int) ([]ReviewComment, error) {
	if prNumber <= 0 {
		return nil, errors.New("valid PR/MR number is required")
	}
	switch remote.Provider {
	case ProviderGitHub:
		return c.listGitHubComments(ctx, remote, token, prNumber)
	case ProviderGitLab:
		return c.listGitLabComments(ctx, remote, token, prNumber)
	default:
		return nil, fmt.Errorf("unsupported review provider %q", remote.Provider)
	}
}

// AddReviewComment posts a new inline review comment anchored to filePath and 1-based line.
func (c *ReviewClient) AddReviewComment(
	ctx context.Context,
	remote RemoteInfo,
	token string,
	prNumber int,
	filePath string,
	line int,
	body string,
) (ReviewComment, error) {
	if strings.TrimSpace(token) == "" {
		return ReviewComment{}, fmt.Errorf("an API token is required to post review comments on %s", remote.APIHost)
	}
	filePath = filepath.ToSlash(strings.TrimSpace(filePath))
	body = strings.TrimSpace(body)
	if prNumber <= 0 || filePath == "" || line <= 0 || body == "" {
		return ReviewComment{}, errors.New("PR number, file path, line (>0), and comment body are required")
	}
	switch remote.Provider {
	case ProviderGitHub:
		return c.addGitHubComment(ctx, remote, token, prNumber, filePath, line, body)
	case ProviderGitLab:
		return c.addGitLabComment(ctx, remote, token, prNumber, filePath, line, body)
	default:
		return ReviewComment{}, fmt.Errorf("unsupported review provider %q", remote.Provider)
	}
}

// --- GitHub API v3 implementation ---

type ghPR struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	State     string `json:"state"`
	Draft     bool   `json:"draft"`
	HTMLURL   string `json:"html_url"`
	UpdatedAt string `json:"updated_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

func (g ghPR) toModel() PullRequest {
	return PullRequest{
		Number:       g.Number,
		Title:        g.Title,
		Description:  g.Body,
		State:        g.State,
		Author:       g.User.Login,
		SourceBranch: g.Head.Ref,
		TargetBranch: g.Base.Ref,
		URL:          g.HTMLURL,
		Draft:        g.Draft,
		UpdatedAt:    g.UpdatedAt,
		HeadSHA:      g.Head.SHA,
	}
}

type ghReviewComment struct {
	ID           int64  `json:"id"`
	Path         string `json:"path"`
	Line         *int   `json:"line"`
	OriginalLine *int   `json:"original_line"`
	Side         string `json:"side"`
	Body         string `json:"body"`
	CreatedAt    string `json:"created_at"`
	HTMLURL      string `json:"html_url"`
	User         struct {
		Login string `json:"login"`
	} `json:"user"`
}

func (c *ReviewClient) listGitHubPRs(ctx context.Context, remote RemoteInfo, token string, state string) ([]PullRequest, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/pulls?state=%s&per_page=50", remote.APIBaseURL, remote.Owner, remote.Repo, url.QueryEscape(state))
	var raw []ghPR
	if _, err := c.doJSON(ctx, http.MethodGet, endpoint, ProviderGitHub, token, nil, &raw); err != nil {
		return nil, err
	}
	out := make([]PullRequest, 0, len(raw))
	for _, p := range raw {
		out = append(out, p.toModel())
	}
	return out, nil
}

func (c *ReviewClient) createGitHubPR(ctx context.Context, remote RemoteInfo, token string, req CreatePRRequest) (PullRequest, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/pulls", remote.APIBaseURL, remote.Owner, remote.Repo)
	payload := map[string]any{
		"title": req.Title,
		"body":  req.Description,
		"head":  req.SourceBranch,
		"base":  req.TargetBranch,
		"draft": req.Draft,
	}
	var created ghPR
	if _, err := c.doJSON(ctx, http.MethodPost, endpoint, ProviderGitHub, token, payload, &created); err != nil {
		return PullRequest{}, err
	}
	return created.toModel(), nil
}

func (c *ReviewClient) listGitHubComments(ctx context.Context, remote RemoteInfo, token string, prNumber int) ([]ReviewComment, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/comments?per_page=100", remote.APIBaseURL, remote.Owner, remote.Repo, prNumber)
	out := make([]ReviewComment, 0)

	for page := 0; page < maxReviewPages && endpoint != ""; page++ {
		var raw []ghReviewComment
		hdr, err := c.doJSON(ctx, http.MethodGet, endpoint, ProviderGitHub, token, nil, &raw)
		if err != nil {
			return nil, err
		}
		for _, item := range raw {
			line := 0
			if item.Line != nil && *item.Line > 0 {
				line = *item.Line
			} else if item.OriginalLine != nil && *item.OriginalLine > 0 {
				line = *item.OriginalLine
			}
			if line <= 0 || item.Path == "" {
				continue
			}
			side := item.Side
			if side == "" {
				side = "RIGHT"
			}
			out = append(out, ReviewComment{
				ID:        fmt.Sprintf("%d", item.ID),
				Path:      filepath.ToSlash(item.Path),
				Line:      line,
				Side:      side,
				Author:    item.User.Login,
				Body:      item.Body,
				CreatedAt: item.CreatedAt,
				URL:       item.HTMLURL,
			})
		}
		nextURL := parseNextLink(hdr.Get("Link"))
		if nextURL != "" && !sameHost(nextURL, remote.APIBaseURL) {
			break
		}
		endpoint = nextURL
	}
	sortComments(out)
	return out, nil
}

func (c *ReviewClient) addGitHubComment(
	ctx context.Context,
	remote RemoteInfo,
	token string,
	prNumber int,
	filePath string,
	line int,
	body string,
) (ReviewComment, error) {
	prEndpoint := fmt.Sprintf("%s/repos/%s/%s/pulls/%d", remote.APIBaseURL, remote.Owner, remote.Repo, prNumber)
	var pr ghPR
	if _, err := c.doJSON(ctx, http.MethodGet, prEndpoint, ProviderGitHub, token, nil, &pr); err != nil {
		return ReviewComment{}, err
	}

	endpoint := fmt.Sprintf("%s/repos/%s/%s/pulls/%d/comments", remote.APIBaseURL, remote.Owner, remote.Repo, prNumber)
	payload := map[string]any{
		"body":      body,
		"commit_id": pr.Head.SHA,
		"path":      filePath,
		"line":      line,
		"side":      "RIGHT",
	}
	var created ghReviewComment
	if _, err := c.doJSON(ctx, http.MethodPost, endpoint, ProviderGitHub, token, payload, &created); err != nil {
		return ReviewComment{}, err
	}
	return ReviewComment{
		ID:        fmt.Sprintf("%d", created.ID),
		Path:      filepath.ToSlash(created.Path),
		Line:      line,
		Side:      "RIGHT",
		Author:    created.User.Login,
		Body:      created.Body,
		CreatedAt: created.CreatedAt,
		URL:       created.HTMLURL,
	}, nil
}

// --- GitLab API v4 implementation ---

type glMR struct {
	IID          int    `json:"iid"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	WebURL       string `json:"web_url"`
	UpdatedAt    string `json:"updated_at"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	Author       struct {
		Username string `json:"username"`
	} `json:"author"`
	DiffRefs struct {
		BaseSHA  string `json:"base_sha"`
		StartSHA string `json:"start_sha"`
		HeadSHA  string `json:"head_sha"`
	} `json:"diff_refs"`
}

func (m glMR) toModel() PullRequest {
	state := m.State
	if state == "opened" {
		state = "open"
	}
	return PullRequest{
		Number:       m.IID,
		Title:        m.Title,
		Description:  m.Description,
		State:        state,
		Author:       m.Author.Username,
		SourceBranch: m.SourceBranch,
		TargetBranch: m.TargetBranch,
		URL:          m.WebURL,
		Draft:        m.Draft,
		UpdatedAt:    m.UpdatedAt,
		HeadSHA:      m.DiffRefs.HeadSHA,
	}
}

type glDiscussion struct {
	ID    string `json:"id"`
	Notes []struct {
		ID        int64  `json:"id"`
		Body      string `json:"body"`
		System    bool   `json:"system"`
		Resolved  bool   `json:"resolved"`
		CreatedAt string `json:"created_at"`
		Author    struct {
			Username string `json:"username"`
		} `json:"author"`
		Position *struct {
			NewPath string `json:"new_path"`
			OldPath string `json:"old_path"`
			NewLine *int   `json:"new_line"`
			OldLine *int   `json:"old_line"`
		} `json:"position"`
	} `json:"notes"`
}

func (c *ReviewClient) listGitLabMRs(ctx context.Context, remote RemoteInfo, token string, state string) ([]PullRequest, error) {
	glState := state
	if glState == "open" {
		glState = "opened"
	}
	project := url.PathEscape(remote.ProjectPath)
	endpoint := fmt.Sprintf("%s/projects/%s/merge_requests?state=%s&per_page=50", remote.APIBaseURL, project, url.QueryEscape(glState))
	var raw []glMR
	if _, err := c.doJSON(ctx, http.MethodGet, endpoint, ProviderGitLab, token, nil, &raw); err != nil {
		return nil, err
	}
	out := make([]PullRequest, 0, len(raw))
	for _, m := range raw {
		out = append(out, m.toModel())
	}
	return out, nil
}

func (c *ReviewClient) createGitLabMR(ctx context.Context, remote RemoteInfo, token string, req CreatePRRequest) (PullRequest, error) {
	project := url.PathEscape(remote.ProjectPath)
	endpoint := fmt.Sprintf("%s/projects/%s/merge_requests", remote.APIBaseURL, project)
	title := req.Title
	if req.Draft && !strings.HasPrefix(strings.ToLower(title), "draft:") {
		title = "Draft: " + title
	}
	payload := map[string]any{
		"title":         title,
		"description":   req.Description,
		"source_branch": req.SourceBranch,
		"target_branch": req.TargetBranch,
	}
	var created glMR
	if _, err := c.doJSON(ctx, http.MethodPost, endpoint, ProviderGitLab, token, payload, &created); err != nil {
		return PullRequest{}, err
	}
	return created.toModel(), nil
}

func (c *ReviewClient) listGitLabComments(ctx context.Context, remote RemoteInfo, token string, mrIID int) ([]ReviewComment, error) {
	project := url.PathEscape(remote.ProjectPath)
	out := make([]ReviewComment, 0)

	for page := 1; page <= maxReviewPages; page++ {
		endpoint := fmt.Sprintf("%s/projects/%s/merge_requests/%d/discussions?per_page=100&page=%d", remote.APIBaseURL, project, mrIID, page)
		var discussions []glDiscussion
		hdr, err := c.doJSON(ctx, http.MethodGet, endpoint, ProviderGitLab, token, nil, &discussions)
		if err != nil {
			return nil, err
		}
		for _, disc := range discussions {
			for _, note := range disc.Notes {
				if note.System || note.Position == nil {
					continue
				}
				path := note.Position.NewPath
				side := "RIGHT"
				line := 0
				if note.Position.NewLine != nil && *note.Position.NewLine > 0 {
					line = *note.Position.NewLine
				} else if note.Position.OldLine != nil && *note.Position.OldLine > 0 {
					line = *note.Position.OldLine
					side = "LEFT"
					if path == "" {
						path = note.Position.OldPath
					}
				}
				if path == "" || line <= 0 {
					continue
				}
				out = append(out, ReviewComment{
					ID:           fmt.Sprintf("%d", note.ID),
					Path:         filepath.ToSlash(path),
					Line:         line,
					Side:         side,
					Author:       note.Author.Username,
					Body:         note.Body,
					CreatedAt:    note.CreatedAt,
					Resolved:     note.Resolved,
					DiscussionID: disc.ID,
				})
			}
		}
		if strings.TrimSpace(hdr.Get("X-Next-Page")) == "" {
			break
		}
	}
	sortComments(out)
	return out, nil
}

func (c *ReviewClient) addGitLabComment(
	ctx context.Context,
	remote RemoteInfo,
	token string,
	mrIID int,
	filePath string,
	line int,
	body string,
) (ReviewComment, error) {
	project := url.PathEscape(remote.ProjectPath)
	mrEndpoint := fmt.Sprintf("%s/projects/%s/merge_requests/%d", remote.APIBaseURL, project, mrIID)
	var mr glMR
	if _, err := c.doJSON(ctx, http.MethodGet, mrEndpoint, ProviderGitLab, token, nil, &mr); err != nil {
		return ReviewComment{}, err
	}
	if mr.DiffRefs.BaseSHA == "" || mr.DiffRefs.HeadSHA == "" {
		return ReviewComment{}, errors.New("GitLab merge request diff refs are not yet populated; retry after commits are indexed")
	}

	endpoint := fmt.Sprintf("%s/projects/%s/merge_requests/%d/discussions", remote.APIBaseURL, project, mrIID)
	postWithPosition := func(includeOldLine bool) (glDiscussion, error) {
		pos := map[string]any{
			"position_type": "text",
			"base_sha":      mr.DiffRefs.BaseSHA,
			"start_sha":     mr.DiffRefs.StartSHA,
			"head_sha":      mr.DiffRefs.HeadSHA,
			"new_path":      filePath,
			"old_path":      filePath,
			"new_line":      line,
		}
		if includeOldLine {
			pos["old_line"] = line
		}
		var created glDiscussion
		_, err := c.doJSON(ctx, http.MethodPost, endpoint, ProviderGitLab, token, map[string]any{
			"body":     body,
			"position": pos,
		}, &created)
		return created, err
	}

	// First try as an added line (new_line only); if GitLab rejects a context line with 400, retry with old_line too.
	created, err := postWithPosition(false)
	if err != nil && strings.Contains(err.Error(), "(400)") {
		created, err = postWithPosition(true)
	}
	if err != nil {
		return ReviewComment{}, err
	}

	comment := ReviewComment{
		ID:           created.ID,
		Path:         filePath,
		Line:         line,
		Side:         "RIGHT",
		Body:         body,
		DiscussionID: created.ID,
	}
	if len(created.Notes) > 0 {
		comment.ID = fmt.Sprintf("%d", created.Notes[0].ID)
		comment.Author = created.Notes[0].Author.Username
		comment.CreatedAt = created.Notes[0].CreatedAt
	}
	return comment, nil
}

func (c *ReviewClient) doJSON(
	ctx context.Context,
	method string,
	endpoint string,
	provider string,
	token string,
	payload any,
	out any,
) (http.Header, error) {
	var bodyReader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create http request: %w", err)
	}
	req.Header.Set("User-Agent", "TNotes-Desktop")
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		if provider == ProviderGitLab {
			req.Header.Set("PRIVATE-TOKEN", token)
		} else {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read API response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.Header, fmt.Errorf("%s API error (%d): %s", provider, resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return resp.Header, fmt.Errorf("decode API response: %w", err)
		}
	}
	return resp.Header, nil
}

var nextLinkRe = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func parseNextLink(linkHeader string) string {
	m := nextLinkRe.FindStringSubmatch(linkHeader)
	if len(m) >= 2 {
		return m[1]
	}
	return ""
}

func sameHost(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	return errA == nil && errB == nil && strings.EqualFold(ua.Hostname(), ub.Hostname())
}

func sortComments(comments []ReviewComment) {
	sort.Slice(comments, func(i, j int) bool {
		if comments[i].Path != comments[j].Path {
			return comments[i].Path < comments[j].Path
		}
		if comments[i].Line != comments[j].Line {
			return comments[i].Line < comments[j].Line
		}
		return comments[i].CreatedAt < comments[j].CreatedAt
	})
}
