// Package workspace manages shared Git-backed team workspace configuration stored
// under `<workspace>/.doceditor/` (team snippets, export templates, formatting rules,
// and review provider defaults) without requiring a dedicated sync server.
package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ConfigDirName   = ".doceditor"
	ConfigFileName  = "config.yaml"
	SnippetsDirName = "snippets"
	TemplatesDir    = "templates"
)

// FormattingRules defines shared editor & save formatting rules committed with the team repository.
type FormattingRules struct {
	TabSize                int  `json:"tabSize" yaml:"tabSize"`
	InsertSpaces           bool `json:"insertSpaces" yaml:"insertSpaces"`
	LineWrapping           bool `json:"lineWrapping" yaml:"lineWrapping"`
	TrimTrailingWhitespace bool `json:"trimTrailingWhitespace" yaml:"trimTrailingWhitespace"`
	InsertFinalNewline     bool `json:"insertFinalNewline" yaml:"insertFinalNewline"`
	MaxLineLength          int  `json:"maxLineLength,omitempty" yaml:"maxLineLength,omitempty"`
}

// ExportDefaults configures shared HTML/PDF export defaults and optional custom CSS template.
type ExportDefaults struct {
	Theme        string `json:"theme" yaml:"theme"`
	PageSize     string `json:"pageSize" yaml:"pageSize"`
	Author       string `json:"author,omitempty" yaml:"author,omitempty"`
	IncludeCover bool   `json:"includeCover" yaml:"includeCover"`
	IncludeTOC   bool   `json:"includeToc" yaml:"includeToc"`
	IncludeMath  bool   `json:"includeMath" yaml:"includeMath"`
	CustomCSS    string `json:"customCss,omitempty" yaml:"customCss,omitempty"`
}

// ReviewSettings configures optional self-hosted GitHub/GitLab provider overrides (never stores tokens).
type ReviewSettings struct {
	Provider      string `json:"provider,omitempty" yaml:"provider,omitempty"`
	BaseURL       string `json:"baseUrl,omitempty" yaml:"baseUrl,omitempty"`
	DefaultTarget string `json:"defaultTarget,omitempty" yaml:"defaultTarget,omitempty"`
}

// TeamConfig represents `<workspace>/.doceditor/config.yaml` and discovered team resources.
type TeamConfig struct {
	Initialized      bool            `json:"initialized" yaml:"-"`
	ConfigPath       string          `json:"configPath,omitempty" yaml:"-"`
	Name             string          `json:"name,omitempty" yaml:"name,omitempty"`
	Formatting       FormattingRules `json:"formatting" yaml:"formatting"`
	Export           ExportDefaults  `json:"export" yaml:"export"`
	Review           ReviewSettings  `json:"review" yaml:"review"`
	Templates        []string        `json:"templates" yaml:"-"`
	TeamSnippetCount int             `json:"teamSnippetCount" yaml:"-"`
}

// DefaultTeamConfig returns sensible baseline settings when `.doceditor/config.yaml` does not exist.
func DefaultTeamConfig(workspaceName string) TeamConfig {
	return TeamConfig{
		Initialized: false,
		Name:        workspaceName,
		Formatting: FormattingRules{
			TabSize:                2,
			InsertSpaces:           true,
			LineWrapping:           true,
			TrimTrailingWhitespace: true,
			InsertFinalNewline:     true,
		},
		Export: ExportDefaults{
			Theme:        "light",
			PageSize:     "A4",
			IncludeCover: true,
			IncludeTOC:   true,
			IncludeMath:  true,
		},
		Review: ReviewSettings{
			DefaultTarget: "main",
		},
		Templates: []string{},
	}
}

// LoadTeamConfig reads `<workspace>/.doceditor/config.yaml` and discovers shared templates & snippets.
func LoadTeamConfig(workspaceRoot string) (TeamConfig, error) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return DefaultTeamConfig(""), nil
	}

	cfg := DefaultTeamConfig(filepath.Base(workspaceRoot))
	dotDir := filepath.Join(workspaceRoot, ConfigDirName)
	cfgPath := filepath.Join(dotDir, ConfigFileName)

	if raw, err := os.ReadFile(cfgPath); err == nil {
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return cfg, fmt.Errorf("parse %s: %w", cfgPath, err)
		}
		cfg.Initialized = true
		cfg.ConfigPath = filepath.ToSlash(filepath.Join(ConfigDirName, ConfigFileName))
	} else if !errors.Is(err, os.ErrNotExist) {
		return cfg, fmt.Errorf("read %s: %w", cfgPath, err)
	}

	if cfg.Formatting.TabSize <= 0 {
		cfg.Formatting.TabSize = 2
	}
	if cfg.Export.Theme != "dark" {
		cfg.Export.Theme = "light"
	}
	if !strings.EqualFold(cfg.Export.PageSize, "Letter") {
		cfg.Export.PageSize = "A4"
	}
	if strings.TrimSpace(cfg.Review.DefaultTarget) == "" {
		cfg.Review.DefaultTarget = "main"
	}

	// Discover shared templates under `.doceditor/templates/`
	cfg.Templates = listFilesByExt(filepath.Join(dotDir, TemplatesDir), ".css", ".html")
	// Count shared team snippets under `.doceditor/snippets/`
	cfg.TeamSnippetCount = len(listFilesByExt(filepath.Join(dotDir, SnippetsDirName), ".yaml", ".yml", ".md", ".markdown"))

	return cfg, nil
}

// InitTeamWorkspace scaffolds `.doceditor/` (config.yaml, snippets/, templates/team-print.css).
func InitTeamWorkspace(workspaceRoot string, teamName string) (TeamConfig, error) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return TeamConfig{}, errors.New("no workspace is open")
	}
	dotDir := filepath.Join(workspaceRoot, ConfigDirName)
	snippetsDir := filepath.Join(dotDir, SnippetsDirName)
	templatesDir := filepath.Join(dotDir, TemplatesDir)

	for _, dir := range []string{dotDir, snippetsDir, templatesDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return TeamConfig{}, fmt.Errorf("create %s: %w", dir, err)
		}
	}

	// Create starter print/export CSS template if absent.
	starterCSSPath := filepath.Join(templatesDir, "team-print.css")
	if _, err := os.Stat(starterCSSPath); errors.Is(err, os.ErrNotExist) {
		starterCSS := `/* Shared TNotes Export & Print CSS (.doceditor/templates/team-print.css)
 * Customize accent colors, headers, or typography for your team's HTML & PDF exports.
 */
:root {
  --accent: #0284c7;
}

.cover-kicker {
  letter-spacing: 0.14em;
}
`
		if err := os.WriteFile(starterCSSPath, []byte(starterCSS), 0o644); err != nil {
			return TeamConfig{}, fmt.Errorf("write starter template: %w", err)
		}
	}

	// Only write config.yaml if it does not exist yet.
	cfgPath := filepath.Join(dotDir, ConfigFileName)
	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		name := strings.TrimSpace(teamName)
		if name == "" {
			name = filepath.Base(workspaceRoot)
		}
		cfg := DefaultTeamConfig(name)
		cfg.Export.CustomCSS = "team-print.css"
		if _, err := SaveTeamConfig(workspaceRoot, cfg); err != nil {
			return TeamConfig{}, err
		}
	}

	return LoadTeamConfig(workspaceRoot)
}

// SaveTeamConfig writes `.doceditor/config.yaml` cleanly into the workspace repository.
func SaveTeamConfig(workspaceRoot string, cfg TeamConfig) (TeamConfig, error) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return TeamConfig{}, errors.New("no workspace is open")
	}
	if cfg.Formatting.TabSize < 1 || cfg.Formatting.TabSize > 8 {
		cfg.Formatting.TabSize = 2
	}
	if cfg.Export.Theme != "dark" {
		cfg.Export.Theme = "light"
	}
	if !strings.EqualFold(cfg.Export.PageSize, "Letter") {
		cfg.Export.PageSize = "A4"
	}
	cfg.Export.CustomCSS = strings.TrimSpace(cfg.Export.CustomCSS)

	dotDir := filepath.Join(workspaceRoot, ConfigDirName)
	if err := os.MkdirAll(dotDir, 0o755); err != nil {
		return TeamConfig{}, fmt.Errorf("create .doceditor directory: %w", err)
	}

	var buf bytes.Buffer
	buf.WriteString("# Shared TNotes Team Workspace Configuration (commit this file to Git)\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return TeamConfig{}, fmt.Errorf("encode team config: %w", err)
	}
	_ = enc.Close()

	cfgPath := filepath.Join(dotDir, ConfigFileName)
	if err := os.WriteFile(cfgPath, buf.Bytes(), 0o644); err != nil {
		return TeamConfig{}, fmt.Errorf("write %s: %w", cfgPath, err)
	}
	return LoadTeamConfig(workspaceRoot)
}

// LoadTemplateCSS reads a CSS file stored under `<workspace>/.doceditor/templates/`.
func LoadTemplateCSS(workspaceRoot string, templateFile string) (string, error) {
	templateFile = strings.TrimSpace(templateFile)
	if workspaceRoot == "" || templateFile == "" {
		return "", nil
	}
	baseDir := filepath.Join(workspaceRoot, ConfigDirName, TemplatesDir)
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	evalBase := absBase
	if resolved, rErr := filepath.EvalSymlinks(absBase); rErr == nil {
		evalBase = resolved
	}

	target := filepath.Join(absBase, filepath.Clean(filepath.FromSlash(templateFile)))
	rel, err := filepath.Rel(absBase, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("template %q escapes .doceditor/templates", templateFile)
	}
	resolvedTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("resolve template %q: %w", templateFile, err)
	}
	evalRel, err := filepath.Rel(evalBase, resolvedTarget)
	if err != nil || evalRel == ".." || strings.HasPrefix(evalRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("template symlink %q escapes .doceditor/templates", templateFile)
	}
	raw, err := os.ReadFile(resolvedTarget)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("read template %q: %w", templateFile, err)
	}
	return string(raw), nil
}

// ApplyFormattingRules formats text according to the team's save formatting rules.
func ApplyFormattingRules(content string, rules FormattingRules) string {
	if !rules.TrimTrailingWhitespace && !rules.InsertFinalNewline {
		return content
	}

	lineEnding := "\n"
	if strings.Contains(content, "\r\n") {
		lineEnding = "\r\n"
	}

	out := content
	if rules.TrimTrailingWhitespace {
		lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " \t")
		}
		out = strings.Join(lines, lineEnding)
	}

	if rules.InsertFinalNewline && len(out) > 0 && !strings.HasSuffix(out, "\n") {
		out += lineEnding
	}

	return out
}

func listFilesByExt(dir string, exts ...string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	allowed := make(map[string]bool, len(exts))
	for _, e := range exts {
		allowed[strings.ToLower(e)] = true
	}

	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if allowed[strings.ToLower(filepath.Ext(entry.Name()))] {
			out = append(out, entry.Name())
		}
	}
	sort.Strings(out)
	return out
}
