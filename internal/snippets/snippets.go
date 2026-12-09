// Package snippets manages reusable snippets stored as .yaml or .md files
// (user-global and workspace .doceditor/snippets/) and searchable code notes
// backed by pure-Go SQLite FTS5 (modernc.org/sqlite).
package snippets

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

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

	if s.ID == "" {
		s.ID = slugify(s.Trigger)
		if s.ID == "" {
			s.ID = slugify(s.Title)
		}
	}

	ext := ".yaml"
	if format == FormatMD {
		ext = ".md"
	}

	// If editing an existing snippet that lived at a different file path in an owned dir, remove the old file on rename/format change.
	oldPath := s.FilePath
	targetPath := filepath.Join(targetDir, s.ID+ext)

	var data []byte
	var err error
	if format == FormatMD {
		data, err = marshalMarkdownSnippet(s)
	} else {
		data, err = marshalYAMLSnippet(s)
	}
	if err != nil {
		return Snippet{}, err
	}

	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return Snippet{}, fmt.Errorf("write snippet file: %w", err)
	}

	if oldPath != "" && oldPath != targetPath && m.isOwnedSnippetFile(oldPath) {
		_ = os.Remove(oldPath)
	}

	s.FilePath = targetPath
	return s, nil
}

// Delete removes the backing file of a snippet identified by ID or FilePath.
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
			if err := os.Remove(s.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove snippet file: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("snippet %q not found", id)
}

func (m *SnippetManager) isOwnedSnippetFile(path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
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
		rel, err := filepath.Rel(absDir, absPath)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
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
		tag := strings.ToLower(strings.TrimSpace(raw))
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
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
