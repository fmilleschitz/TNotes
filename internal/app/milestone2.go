package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/fmilleschitz/TNotes/internal/export"
	"github.com/fmilleschitz/TNotes/internal/snippets"
	"github.com/fmilleschitz/TNotes/internal/workspace"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// HTMLExportOptions mirrors export.HTMLOptions in package app so Wails generates
// valid TypeScript namespaces (avoiding the reserved JS keyword "export").
type HTMLExportOptions struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle,omitempty"`
	Author      string `json:"author,omitempty"`
	IncludeMath bool   `json:"includeMath"`
	IncludeTOC  bool   `json:"includeToc"`
	Theme       string `json:"theme"`
	SourcePath  string `json:"sourcePath,omitempty"`
}

// PDFExportOptions mirrors export.PDFOptions in package app for Wails TypeScript bindings.
type PDFExportOptions struct {
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle,omitempty"`
	Author          string `json:"author,omitempty"`
	Date            string `json:"date,omitempty"`
	IncludeTOC      bool   `json:"includeToc"`
	IncludeCover    bool   `json:"includeCover"`
	IncludeMath     bool   `json:"includeMath"`
	PageSize        string `json:"pageSize,omitempty"`
	BrowserOverride string `json:"browserOverride,omitempty"`
	SourcePath      string `json:"sourcePath,omitempty"`
}

// PDFBrowserStatus mirrors export.BrowserStatus in package app for Wails TypeScript bindings.
type PDFBrowserStatus struct {
	Found        bool   `json:"found"`
	Path         string `json:"path"`
	Name         string `json:"name"`
	IsWSLWindows bool   `json:"isWslWindows,omitempty"`
}

func (a *App) resolveExportAssetDirs(sourcePath string) (wsRoot, docDir string) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	if root == "" {
		return "", ""
	}
	wsRoot = root
	docDir = root
	if strings.TrimSpace(sourcePath) != "" {
		if resolved, err := resolveWorkspacePath(root, sourcePath); err == nil {
			docDir = filepath.Dir(resolved)
		}
	}
	return wsRoot, docDir
}

func (o HTMLExportOptions) toExport(customCSS, wsRoot, docDir string) export.HTMLOptions {
	return export.HTMLOptions{
		Title:         o.Title,
		Subtitle:      o.Subtitle,
		Author:        o.Author,
		IncludeMath:   o.IncludeMath,
		IncludeTOC:    o.IncludeTOC,
		Theme:         o.Theme,
		CustomCSS:     customCSS,
		WorkspaceRoot: wsRoot,
		DocumentDir:   docDir,
	}
}

func (o PDFExportOptions) toExport(customCSS, wsRoot, docDir string) export.PDFOptions {
	return export.PDFOptions{
		Title:           o.Title,
		Subtitle:        o.Subtitle,
		Author:          o.Author,
		Date:            o.Date,
		IncludeTOC:      o.IncludeTOC,
		IncludeCover:    o.IncludeCover,
		IncludeMath:     o.IncludeMath,
		PageSize:        o.PageSize,
		BrowserOverride: o.BrowserOverride,
		CustomCSS:       customCSS,
		WorkspaceRoot:   wsRoot,
		DocumentDir:     docDir,
	}
}

func (a *App) loadTeamExportCSS() string {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	if root == "" {
		return ""
	}
	cfg, err := a.loadTeamConfigCached(root)
	if err != nil || !cfg.Initialized || cfg.Export.CustomCSS == "" {
		return ""
	}
	css, err := workspace.LoadTemplateCSS(root, cfg.Export.CustomCSS)
	if err != nil {
		return ""
	}
	return css
}

func (a *App) activeContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

// --- Snippets (YAML / Markdown files) ---

// ListSnippets returns all user and workspace (.doceditor/snippets/) snippets.
func (a *App) ListSnippets() ([]snippets.Snippet, error) {
	if a.snippetMgr == nil {
		return []snippets.Snippet{}, nil
	}
	return a.snippetMgr.List()
}

// SaveSnippet saves a snippet to disk as a .yaml or .md file in the chosen scope.
func (a *App) SaveSnippet(snippet snippets.Snippet) (snippets.Snippet, error) {
	if a.snippetMgr == nil {
		return snippets.Snippet{}, errors.New("snippet manager is not initialized")
	}
	return a.snippetMgr.Save(snippet)
}

// DeleteSnippet removes the backing file of a snippet by ID or path.
func (a *App) DeleteSnippet(id string) error {
	if a.snippetMgr == nil {
		return errors.New("snippet manager is not initialized")
	}
	return a.snippetMgr.Delete(id)
}

// --- Code Notes (Pure-Go SQLite FTS5) ---

// SearchCodeNotes runs full-text FTS5 search with optional tag and language filters.
func (a *App) SearchCodeNotes(query string, tag string, language string) ([]snippets.CodeNote, error) {
	if a.noteStore == nil {
		return []snippets.CodeNote{}, nil
	}
	return a.noteStore.Search(a.activeContext(), query, tag, language)
}

// ListCodeNoteTags returns all unique tags across stored code notes with counts.
func (a *App) ListCodeNoteTags() ([]snippets.TagCount, error) {
	if a.noteStore == nil {
		return []snippets.TagCount{}, nil
	}
	return a.noteStore.ListTags(a.activeContext())
}

// SaveCodeNote creates or updates a code note in SQLite and syncs the FTS5 index.
func (a *App) SaveCodeNote(note snippets.CodeNote) (snippets.CodeNote, error) {
	if a.noteStore == nil {
		return snippets.CodeNote{}, errors.New("code note store is not initialized")
	}
	return a.noteStore.Upsert(a.activeContext(), note)
}

// DeleteCodeNote deletes a code note by ID.
func (a *App) DeleteCodeNote(id string) error {
	if a.noteStore == nil {
		return errors.New("code note store is not initialized")
	}
	return a.noteStore.Delete(a.activeContext(), id)
}

// TogglePinCodeNote toggles the pinned status of a code note.
func (a *App) TogglePinCodeNote(id string) (snippets.CodeNote, error) {
	if a.noteStore == nil {
		return snippets.CodeNote{}, errors.New("code note store is not initialized")
	}
	return a.noteStore.TogglePin(a.activeContext(), id)
}

// --- Standalone HTML & Headless PDF Export ---

// DetectPDFBrowser checks whether Microsoft Edge or Chromium is available for headless PDF export.
func (a *App) DetectPDFBrowser(override string) PDFBrowserStatus {
	st := a.exporter.DetectBrowser(override)
	return PDFBrowserStatus{
		Found:        st.Found,
		Path:         st.Path,
		Name:         st.Name,
		IsWSLWindows: st.IsWSLWindows,
	}
}

// ExportHTMLDialog opens a native Save dialog and exports a standalone HTML file.
// Returns the chosen file path, or an empty string if the user canceled.
func (a *App) ExportHTMLDialog(defaultName string, markdown string, opts HTMLExportOptions) (string, error) {
	if a.ctx == nil {
		return "", errors.New("application context not initialized")
	}
	a.mu.RLock()
	defaultDir := a.workspaceRoot
	a.mu.RUnlock()

	filename := ensureExt(sanitizeDefaultName(defaultName, "document"), ".html")
	target, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "Export Standalone HTML",
		DefaultDirectory: defaultDir,
		DefaultFilename:  filename,
		Filters: []runtime.FileFilter{
			{DisplayName: "HTML Document (*.html)", Pattern: "*.html;*.htm"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("open HTML save dialog: %w", err)
	}
	if strings.TrimSpace(target) == "" {
		return "", nil
	}
	target = ensureExt(target, ".html")
	wsRoot, docDir := a.resolveExportAssetDirs(opts.SourcePath)
	if err := a.exporter.ExportHTML(a.activeContext(), markdown, target, opts.toExport(a.loadTeamExportCSS(), wsRoot, docDir)); err != nil {
		return "", err
	}
	return target, nil
}

// ExportPDFDialog opens a native Save dialog and renders a print-styled PDF via headless Edge/Chromium.
// Returns the chosen file path, or an empty string if the user canceled.
func (a *App) ExportPDFDialog(defaultName string, markdown string, opts PDFExportOptions) (string, error) {
	if a.ctx == nil {
		return "", errors.New("application context not initialized")
	}
	a.mu.RLock()
	defaultDir := a.workspaceRoot
	a.mu.RUnlock()

	filename := ensureExt(sanitizeDefaultName(defaultName, "document"), ".pdf")
	target, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "Export PDF Document",
		DefaultDirectory: defaultDir,
		DefaultFilename:  filename,
		Filters: []runtime.FileFilter{
			{DisplayName: "PDF Document (*.pdf)", Pattern: "*.pdf"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("open PDF save dialog: %w", err)
	}
	if strings.TrimSpace(target) == "" {
		return "", nil
	}
	target = ensureExt(target, ".pdf")
	wsRoot, docDir := a.resolveExportAssetDirs(opts.SourcePath)
	if err := a.exporter.ExportPDF(a.activeContext(), markdown, target, opts.toExport(a.loadTeamExportCSS(), wsRoot, docDir)); err != nil {
		return "", err
	}
	return target, nil
}

// exportHTMLToPath is kept package-private (not exposed over Wails RPC) so WebView code
// cannot write arbitrary filesystem paths without an interactive native Save dialog (SEC-02).
func (a *App) exportHTMLToPath(outputPath string, markdown string, opts HTMLExportOptions) error {
	wsRoot, docDir := a.resolveExportAssetDirs(opts.SourcePath)
	return a.exporter.ExportHTML(a.activeContext(), markdown, outputPath, opts.toExport(a.loadTeamExportCSS(), wsRoot, docDir))
}

func sanitizeDefaultName(name string, fallback string) string {
	base := strings.TrimSpace(filepath.Base(name))
	if base == "" || base == "." || base == "/" {
		return fallback
	}
	ext := filepath.Ext(base)
	if ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	if base == "" {
		return fallback
	}
	return base
}

func ensureExt(path string, ext string) string {
	if strings.HasSuffix(strings.ToLower(path), strings.ToLower(ext)) {
		return path
	}
	return path + ext
}
