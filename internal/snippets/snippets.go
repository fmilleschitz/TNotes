// Package snippets manages reusable snippets stored as .yaml or .md files
// (user-global and workspace .doceditor/snippets/) and searchable code notes
// backed by pure-Go SQLite FTS5 (modernc.org/sqlite).
package snippets

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ScopeUser      = "user"
	ScopeWorkspace = "workspace"

	FormatYAML = "yaml"
	FormatMD   = "md"
)

// Snippet represents a triggerable template wired to CodeMirror 6's native Tab-stop engine.
type Snippet struct {
	ID          string   `json:"id" yaml:"id,omitempty"`
	Title       string   `json:"title" yaml:"title"`
	Trigger     string   `json:"trigger" yaml:"trigger"`
	Language    string   `json:"language" yaml:"language"`
	Body        string   `json:"body" yaml:"body"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Tags        []string `json:"tags,omitempty" yaml:"tags,omitempty"`
	Scope       string   `json:"scope" yaml:"-"`
	FilePath    string   `json:"filePath,omitempty" yaml:"-"`
	Format      string   `json:"format,omitempty" yaml:"-"`
}

// SnippetManager loads, creates, updates, and deletes .yaml / .md snippets across
// user config and workspace (.doceditor/snippets) directories.
type SnippetManager struct {
	mu            sync.RWMutex
	userDir       string
	workspaceRoot string
	cacheValid    bool
	cached        []Snippet
}

// NewSnippetManager creates a SnippetManager using userDir for global snippets.
// On first creation when userDir does not yet exist, starter snippets are seeded.
func NewSnippetManager(userDir string) (*SnippetManager, error) {
	m := &SnippetManager{userDir: userDir}
	if userDir != "" {
		if _, err := os.Stat(userDir); errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(userDir, 0o755); err != nil {
				return nil, fmt.Errorf("create user snippets dir: %w", err)
			}
			_ = m.seedDefaultSnippets(userDir)
		}
	}
	return m, nil
}

// SetWorkspaceRoot configures the active workspace so .doceditor/snippets/ is included.
func (m *SnippetManager) SetWorkspaceRoot(root string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workspaceRoot = strings.TrimSpace(root)
	m.cacheValid = false
	m.cached = nil
}

// Invalidate clears the in-memory snippet cache so the next List() rescans disk.
func (m *SnippetManager) Invalidate() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cacheValid = false
	m.cached = nil
}

func cloneSnippets(src []Snippet) []Snippet {
	out := make([]Snippet, len(src))
	for i, s := range src {
		if len(s.Tags) > 0 {
			tags := make([]string, len(s.Tags))
			copy(tags, s.Tags)
			s.Tags = tags
		}
		out[i] = s
	}
	return out
}

func (m *SnippetManager) workspaceSnippetsDir() string {
	if m.workspaceRoot == "" {
		return ""
	}
	return filepath.Join(m.workspaceRoot, ".doceditor", "snippets")
}

// List returns all loaded snippets from user and workspace scopes.
// Workspace snippets override user snippets when triggers match (case-insensitively).
func (m *SnippetManager) List() ([]Snippet, error) {
	m.mu.RLock()
	if m.cacheValid {
		res := cloneSnippets(m.cached)
		m.mu.RUnlock()
		return res, nil
	}
	userDir := m.userDir
	wsDir := m.workspaceSnippetsDir()
	m.mu.RUnlock()

	byKey := make(map[string]Snippet)

	if userDir != "" {
		userSnippets, err := loadSnippetsFromDir(userDir, ScopeUser)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		for _, s := range userSnippets {
			byKey[snippetKey(s)] = s
		}
	}

	if wsDir != "" {
		wsSnippets, err := loadSnippetsFromDir(wsDir, ScopeWorkspace)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		for _, s := range wsSnippets {
			byKey[snippetKey(s)] = s
		}
	}

	result := make([]Snippet, 0, len(byKey))
	for _, s := range byKey {
		result = append(result, s)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Scope != result[j].Scope {
			return result[i].Scope == ScopeWorkspace
		}
		return strings.ToLower(result[i].Trigger) < strings.ToLower(result[j].Trigger)
	})

	m.mu.Lock()
	if m.userDir == userDir && m.workspaceSnippetsDir() == wsDir {
		m.cached = cloneSnippets(result)
		m.cacheValid = true
	}
	m.mu.Unlock()

	return result, nil
}

// Save writes a snippet as a .yaml or .md file in the requested scope (user or workspace).
func (m *SnippetManager) Save(s Snippet) (Snippet, error) {
	s.Title = strings.TrimSpace(s.Title)
	s.Trigger = strings.TrimSpace(s.Trigger)
	s.Language = strings.ToLower(strings.TrimSpace(s.Language))
	if s.Language == "" {
		s.Language = "any"
	}
	if s.Title == "" {
		return Snippet{}, errors.New("snippet title is required")
	}
	if s.Trigger == "" {
		return Snippet{}, errors.New("snippet trigger is required")
	}
	if strings.TrimSpace(s.Body) == "" {
		return Snippet{}, errors.New("snippet body is required")
	}
	s.Tags = normalizeTags(s.Tags)

	format := strings.ToLower(strings.TrimSpace(s.Format))
	if format != FormatMD {
		format = FormatYAML
	}
	s.Format = format

	m.mu.RLock()
	userDir := m.userDir
	wsDir := m.workspaceSnippetsDir()
	m.mu.RUnlock()

	scope := strings.ToLower(strings.TrimSpace(s.Scope))
	var targetDir string
	if scope == ScopeWorkspace {
		if wsDir == "" {
			return Snippet{}, errors.New("no workspace is open for workspace-scoped snippet")
		}
		targetDir = wsDir
		s.Scope = ScopeWorkspace
	} else {
		if userDir == "" {
			return Snippet{}, errors.New("user snippets directory is not configured")
		}
		targetDir = userDir
		s.Scope = ScopeUser
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return Snippet{}, fmt.Errorf("create snippets directory: %w", err)
	}

	// Always sanitize caller-provided IDs to prevent path traversal (SEC-03).
	rawOldID := strings.TrimSpace(s.ID)
	s.ID = slugify(s.ID)
	if s.ID == "" {
		s.ID = slugify(s.Trigger)
	}
	if s.ID == "" {
		s.ID = slugify(s.Title)
	}
	if s.ID == "" {
		s.ID = newSnippetID()
	}

	ext := ".yaml"
	if format == FormatMD {
		ext = ".md"
	}

	oldPath := strings.TrimSpace(s.FilePath)
	targetPath := filepath.Join(targetDir, s.ID+ext)
	if !m.isOwnedSnippetFile(targetPath) {
		return Snippet{}, errors.New("snippet target path escapes owned snippets directory")
	}

	// Handle editing a snippet that lives inside a multi-snippet YAML bundle without
	// destroying sibling snippets in the same file (BUG-02).
	if oldPath != "" && m.isOwnedSnippetFile(oldPath) && isYAMLPath(oldPath) {
		if existing, err := parseYAMLSnippetFile(oldPath, s.Scope); err == nil && len(existing) > 1 {
			sameDir := sameCleanPath(filepath.Dir(oldPath), targetDir)
			if sameDir && format == FormatYAML {
				updated := make([]Snippet, len(existing))
				replaced := false
				for i, item := range existing {
					if !replaced && matchesBundleEntry(item, rawOldID, s.ID) {
						updated[i] = s
						replaced = true
					} else {
						updated[i] = item
					}
				}
				if !replaced {
					updated = append(updated, s)
				}
				data, err := marshalYAMLBundle(updated)
				if err != nil {
					return Snippet{}, err
				}
				if err := os.WriteFile(oldPath, data, 0o644); err != nil {
					return Snippet{}, fmt.Errorf("write snippet bundle: %w", err)
				}
				s.FilePath = oldPath
				m.Invalidate()
				return s, nil
			}
			// Scope or format changed: write new single file, then prune only this snippet from bundle.
			if err := writeSingleSnippetFile(targetPath, s, format); err != nil {
				return Snippet{}, err
			}
			_ = removeFromYAMLBundle(oldPath, rawOldID, s.ID, existing)
			s.FilePath = targetPath
			m.Invalidate()
			return s, nil
		}
	}

	if err := writeSingleSnippetFile(targetPath, s, format); err != nil {
		return Snippet{}, err
	}

	if oldPath != "" && !sameCleanPath(oldPath, targetPath) && m.isOwnedSnippetFile(oldPath) {
		_ = os.Remove(oldPath)
	}

	s.FilePath = targetPath
	m.Invalidate()
	return s, nil
}

// Delete removes a snippet identified by ID (or FilePath for single-snippet files).
// For multi-snippet YAML bundles, only the targeted snippet is removed and siblings are preserved.
func (m *SnippetManager) Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("snippet id is required")
	}

	all, err := m.List()
	if err != nil {
		return err
	}
	for _, s := range all {
		if s.ID == id || s.FilePath == id {
			if s.FilePath == "" || !m.isOwnedSnippetFile(s.FilePath) {
				return fmt.Errorf("snippet %q has no removable file", id)
			}
			if isYAMLPath(s.FilePath) {
				if existing, pErr := parseYAMLSnippetFile(s.FilePath, s.Scope); pErr == nil && len(existing) > 1 {
					if err := removeFromYAMLBundle(s.FilePath, s.ID, id, existing); err != nil {
						return fmt.Errorf("update snippet bundle: %w", err)
					}
					m.Invalidate()
					return nil
				}
			}
			if err := os.Remove(s.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove snippet file: %w", err)
			}
			m.Invalidate()
			return nil
		}
	}
	return fmt.Errorf("snippet %q not found", id)
}

func writeSingleSnippetFile(targetPath string, s Snippet, format string) error {
	var data []byte
	var err error
	if format == FormatMD {
		data, err = marshalMarkdownSnippet(s)
	} else {
		data, err = marshalYAMLSnippet(s)
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return fmt.Errorf("write snippet file: %w", err)
	}
	return nil
}

func isYAMLPath(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yaml" || ext == ".yml"
}

func sameCleanPath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	ab, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return aa == ab
}

func matchesBundleEntry(item Snippet, rawID, sanitizedID string) bool {
	if rawID != "" && item.ID == rawID {
		return true
	}
	return sanitizedID != "" && item.ID == sanitizedID
}

func removeFromYAMLBundle(path, primaryID, fallbackID string, existing []Snippet) error {
	remaining := make([]Snippet, 0, len(existing))
	removed := false
	for _, item := range existing {
		if !removed && matchesBundleEntry(item, primaryID, fallbackID) {
			removed = true
			continue
		}
		remaining = append(remaining, item)
	}
	if len(remaining) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := marshalYAMLBundle(remaining)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func marshalYAMLBundle(items []Snippet) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(yamlSnippetBundle{Snippets: items}); err != nil {
		return nil, fmt.Errorf("encode yaml snippet bundle: %w", err)
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}

func newSnippetID() string {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("snippet-%d", time.Now().UnixNano())
	}
	return "snippet-" + hex.EncodeToString(buf[:])
}

func (m *SnippetManager) isOwnedSnippetFile(path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	// Resolve symlinks on the target or its parent directory to block symlink escapes.
	evalPath := absPath
	if resolved, err := filepath.EvalSymlinks(absPath); err == nil {
		evalPath = resolved
	} else if parentResolved, pErr := filepath.EvalSymlinks(filepath.Dir(absPath)); pErr == nil {
		evalPath = filepath.Join(parentResolved, filepath.Base(absPath))
	}

	m.mu.RLock()
	dirs := []string{m.userDir, m.workspaceSnippetsDir()}
	m.mu.RUnlock()

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		evalDir := absDir
		if resolved, err := filepath.EvalSymlinks(absDir); err == nil {
			evalDir = resolved
		}
		rel, err := filepath.Rel(evalDir, evalPath)
		if err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func snippetKey(s Snippet) string {
	return strings.ToLower(s.Language) + "::" + strings.ToLower(s.Trigger)
}

func loadSnippetsFromDir(dir string, scope string) ([]Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var out []Snippet
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		fullPath := filepath.Join(dir, name)

		switch ext {
		case ".yaml", ".yml":
			parsed, err := parseYAMLSnippetFile(fullPath, scope)
			if err == nil {
				out = append(out, parsed...)
			}
		case ".md", ".markdown":
			parsed, err := parseMarkdownSnippetFile(fullPath, scope)
			if err == nil {
				out = append(out, parsed)
			}
		}
	}
	return out, nil
}

type yamlSnippetBundle struct {
	Snippets []Snippet `yaml:"snippets"`
}

func parseYAMLSnippetFile(path string, scope string) ([]Snippet, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errors.New("empty yaml file")
	}

	baseID := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	// Case 1: top-level YAML sequence (- trigger: ...)
	if trimmed[0] == '-' {
		var list []Snippet
		if err := yaml.Unmarshal(trimmed, &list); err != nil {
			return nil, err
		}
		return finalizeLoadedSnippets(list, baseID, path, scope, FormatYAML), nil
	}

	// Case 2: wrapper object with `snippets: [...]`
	var bundle yamlSnippetBundle
	if err := yaml.Unmarshal(trimmed, &bundle); err == nil && len(bundle.Snippets) > 0 {
		return finalizeLoadedSnippets(bundle.Snippets, baseID, path, scope, FormatYAML), nil
	}

	// Case 3: single snippet object
	var single Snippet
	if err := yaml.Unmarshal(trimmed, &single); err != nil {
		return nil, err
	}
	if strings.TrimSpace(single.Trigger) == "" {
		return nil, errors.New("yaml snippet missing trigger")
	}
	return finalizeLoadedSnippets([]Snippet{single}, baseID, path, scope, FormatYAML), nil
}

func finalizeLoadedSnippets(list []Snippet, baseID, path, scope, format string) []Snippet {
	out := make([]Snippet, 0, len(list))
	for i, s := range list {
		if strings.TrimSpace(s.Trigger) == "" || strings.TrimSpace(s.Body) == "" {
			continue
		}
		if s.ID == "" {
			if len(list) == 1 {
				s.ID = baseID
			} else {
				s.ID = fmt.Sprintf("%s-%d", baseID, i+1)
			}
		}
		if s.Title == "" {
			s.Title = s.Trigger
		}
		if s.Language == "" {
			s.Language = "any"
		} else {
			s.Language = strings.ToLower(strings.TrimSpace(s.Language))
		}
		s.Tags = normalizeTags(s.Tags)
		s.Scope = scope
		s.FilePath = path
		s.Format = format
		out = append(out, s)
	}
	return out
}

type mdFrontmatter struct {
	ID          string   `yaml:"id,omitempty"`
	Title       string   `yaml:"title"`
	Trigger     string   `yaml:"trigger"`
	Language    string   `yaml:"language"`
	Description string   `yaml:"description,omitempty"`
	Tags        []string `yaml:"tags,omitempty"`
}

func parseMarkdownSnippetFile(path string, scope string) (Snippet, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Snippet{}, err
	}
	normalized := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return Snippet{}, errors.New("markdown snippet missing YAML frontmatter")
	}

	rest := normalized[len("---\n"):]
	endIdx := strings.Index(rest, "\n---\n")
	sepLen := len("\n---\n")
	if endIdx == -1 {
		if strings.HasSuffix(rest, "\n---") {
			endIdx = len(rest) - len("\n---")
			sepLen = len("\n---")
		} else {
			return Snippet{}, errors.New("unterminated YAML frontmatter")
		}
	}

	fmText := rest[:endIdx]
	body := strings.TrimRight(rest[endIdx+sepLen:], "\n")

	var fm mdFrontmatter
	if err := yaml.Unmarshal([]byte(fmText), &fm); err != nil {
		return Snippet{}, err
	}
	if strings.TrimSpace(fm.Trigger) == "" || strings.TrimSpace(body) == "" {
		return Snippet{}, errors.New("markdown snippet missing trigger or body")
	}

	baseID := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	id := strings.TrimSpace(fm.ID)
	if id == "" {
		id = baseID
	}
	title := strings.TrimSpace(fm.Title)
	if title == "" {
		title = fm.Trigger
	}
	lang := strings.ToLower(strings.TrimSpace(fm.Language))
	if lang == "" {
		lang = "markdown"
	}

	return Snippet{
		ID:          id,
		Title:       title,
		Trigger:     strings.TrimSpace(fm.Trigger),
		Language:    lang,
		Body:        body,
		Description: strings.TrimSpace(fm.Description),
		Tags:        normalizeTags(fm.Tags),
		Scope:       scope,
		FilePath:    path,
		Format:      FormatMD,
	}, nil
}

func marshalYAMLSnippet(s Snippet) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(s); err != nil {
		return nil, fmt.Errorf("encode yaml snippet: %w", err)
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}

func marshalMarkdownSnippet(s Snippet) ([]byte, error) {
	fm := mdFrontmatter{
		ID:          s.ID,
		Title:       s.Title,
		Trigger:     s.Trigger,
		Language:    s.Language,
		Description: s.Description,
		Tags:        s.Tags,
	}
	var fmBuf bytes.Buffer
	enc := yaml.NewEncoder(&fmBuf)
	enc.SetIndent(2)
	if err := enc.Encode(fm); err != nil {
		return nil, fmt.Errorf("encode markdown snippet frontmatter: %w", err)
	}
	_ = enc.Close()

	var out bytes.Buffer
	out.WriteString("---\n")
	out.Write(fmBuf.Bytes())
	out.WriteString("---\n")
	out.WriteString(strings.TrimRight(s.Body, "\n"))
	out.WriteString("\n")
	return out.Bytes(), nil
}

var nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		// Split comma-embedded strings so tags_csv remains unambiguous (BUG-05.3).
		for _, part := range strings.Split(raw, ",") {
			tag := strings.ToLower(strings.TrimSpace(part))
			if tag == "" || seen[tag] {
				continue
			}
			seen[tag] = true
			out = append(out, tag)
		}
	}
	sort.Strings(out)
	return out
}

func (m *SnippetManager) seedDefaultSnippets(dir string) error {
	defaults := []Snippet{
		{
			ID:          "http-handler",
			Title:       "Go HTTP Handler",
			Trigger:     "!http",
			Language:    "go",
			Description: "Standard net/http JSON handler with Tab-stops",
			Tags:        []string{"go", "http", "backend"},
			Format:      FormatYAML,
			Body: "func ${1:handleRequest}(w http.ResponseWriter, r *http.Request) {\n" +
				"\tw.Header().Set(\"Content-Type\", \"application/json\")\n" +
				"\t${2:// TODO: handle request}\n" +
				"\tw.WriteHeader(http.StatusOK)\n" +
				"}$0",
		},
		{
			ID:          "md-table",
			Title:       "Markdown Table",
			Trigger:     "!table",
			Language:    "markdown",
			Description: "Two-column GFM documentation table",
			Tags:        []string{"markdown", "table", "docs"},
			Format:      FormatYAML,
			Body: "| ${1:Column A} | ${2:Column B} |\n" +
				"| :--- | :--- |\n" +
				"| ${3:Value 1} | ${4:Value 2} |\n$0",
		},
		{
			ID:          "md-math-block",
			Title:       "LaTeX Math Block",
			Trigger:     "!math",
			Language:    "markdown",
			Description: "Display math block rendered with KaTeX",
			Tags:        []string{"latex", "math", "katex"},
			Format:      FormatYAML,
			Body:        "$$\n${1:E = mc^2}\n$$\n$0",
		},
		{
			ID:          "md-code-fence",
			Title:       "Fenced Code Block",
			Trigger:     "!code",
			Language:    "markdown",
			Description: "Syntax-highlighted fenced code block",
			Tags:        []string{"markdown", "code"},
			Format:      FormatYAML,
			Body:        "```${1:go}\n${2:// code}\n```\n$0",
		},
		{
			ID:          "md-callout-note",
			Title:       "Documentation Callout",
			Trigger:     "!note",
			Language:    "markdown",
			Description: "Highlighted technical documentation callout",
			Tags:        []string{"markdown", "callout", "docs"},
			Format:      FormatMD,
			Body:        "> **${1:Note}:** ${2:Important architectural detail.}\n$0",
		},
		{
			ID:          "adr-template",
			Title:       "Architecture Decision Record",
			Trigger:     "!adr",
			Language:    "markdown",
			Description: "Compact ADR template for technical documentation",
			Tags:        []string{"architecture", "adr", "docs"},
			Format:      FormatMD,
			Body: "## ADR-${1:001}: ${2:Title}\n\n" +
				"- **Status:** ${3:Proposed}\n" +
				"- **Context:** ${4:Why are we making this decision?}\n" +
				"- **Decision:** ${5:What did we decide?}\n" +
				"- **Consequences:** ${6:Trade-offs and follow-up actions.}\n$0",
		},
	}

	for _, s := range defaults {
		ext := ".yaml"
		var data []byte
		var err error
		if s.Format == FormatMD {
			ext = ".md"
			data, err = marshalMarkdownSnippet(s)
		} else {
			data, err = marshalYAMLSnippet(s)
		}
		if err != nil {
			continue
		}
		_ = os.WriteFile(filepath.Join(dir, s.ID+ext), data, 0o644)
	}
	return nil
}
