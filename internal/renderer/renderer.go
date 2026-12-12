// Package renderer encapsulates document preview and export rendering behind a
// format-agnostic DocumentEngine interface. Markdown (Goldmark) is implemented first;
// full LaTeX (.tex via Tectonic) can be registered later without changing UI code.
package renderer

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
)

// ErrNotImplemented indicates a rendering capability scheduled for a later milestone.
var ErrNotImplemented = errors.New("renderer capability not implemented yet")

// DocumentEngine renders source text of a specific document format into preview HTML or PDF.
type DocumentEngine interface {
	// Format returns a human-readable identifier such as "markdown" or "latex".
	Format() string
	// ToPreviewHTML converts raw document source into sanitized preview HTML containing
	// data-line attributes on block elements for editor/preview scroll synchronization.
	ToPreviewHTML(ctx context.Context, source string) (string, error)
	// ToPDF renders the document to a PDF file at outputPath.
	ToPDF(ctx context.Context, source string, outputPath string) error
}

// Registry routes rendering requests to the matching DocumentEngine by file extension.
type Registry struct {
	engines       map[string]DocumentEngine
	defaultEngine DocumentEngine
}

// NewRegistry creates a Registry with fallback defaultEngine.
func NewRegistry(defaultEngine DocumentEngine) *Registry {
	return &Registry{
		engines:       make(map[string]DocumentEngine),
		defaultEngine: defaultEngine,
	}
}

// NewDefaultRegistry initializes a Registry preloaded with the Goldmark Markdown engine
// and a Chroma-backed CodeEngine for source/config files (BUG-11.3).
func NewDefaultRegistry() *Registry {
	md := NewMarkdownEngine()
	reg := NewRegistry(md)
	reg.Register(md, ".md", ".markdown", ".mdown", ".mkd", ".mdx")

	codeExts := map[string]string{
		".go":     "go",
		".ts":     "typescript",
		".tsx":    "tsx",
		".mts":    "typescript",
		".js":     "javascript",
		".jsx":    "jsx",
		".mjs":    "javascript",
		".cjs":    "javascript",
		".py":     "python",
		".rs":     "rust",
		".java":   "java",
		".c":      "c",
		".h":      "c",
		".cpp":    "cpp",
		".cc":     "cpp",
		".hpp":    "cpp",
		".cs":     "csharp",
		".sql":    "sql",
		".json":   "json",
		".yaml":   "yaml",
		".yml":    "yaml",
		".toml":   "toml",
		".xml":    "xml",
		".html":   "html",
		".htm":    "html",
		".css":    "css",
		".scss":   "scss",
		".sh":     "bash",
		".bash":   "bash",
		".zsh":    "bash",
		".ps1":    "powershell",
		".svelte": "html",
		".txt":    "text",
	}
	for ext, lang := range codeExts {
		reg.Register(NewCodeEngine(lang), ext)
	}
	return reg
}

// Register binds one or more file extensions (case-insensitive, with leading dot) to an engine.
func (r *Registry) Register(engine DocumentEngine, extensions ...string) {
	for _, ext := range extensions {
		normalized := normalizeExt(ext)
		if normalized != "" {
			r.engines[normalized] = engine
		}
	}
}

// EngineForPath selects the engine registered for filePath's extension, falling back to default.
func (r *Registry) EngineForPath(filePath string) DocumentEngine {
	ext := normalizeExt(filepath.Ext(filePath))
	if eng, ok := r.engines[ext]; ok {
		return eng
	}
	return r.defaultEngine
}

// RenderHTML renders preview HTML for the given document path and source text.
func (r *Registry) RenderHTML(ctx context.Context, filePath string, source string) (string, error) {
	return r.EngineForPath(filePath).ToPreviewHTML(ctx, source)
}

// ExportPDF exports the given document path and source text to a PDF file.
func (r *Registry) ExportPDF(ctx context.Context, filePath string, source string, outputPath string) error {
	return r.EngineForPath(filePath).ToPDF(ctx, source, outputPath)
}

func normalizeExt(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}
