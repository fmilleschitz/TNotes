package export

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fmilleschitz/TNotes/internal/renderer"
)

func TestBuildStandaloneHTML_WithMathCodeAndTOC(t *testing.T) {
	svc := NewService(renderer.NewMarkdownEngine())
	md := strings.Join([]string{
		"# System Architecture",
		"",
		"## Overview",
		"",
		"Inline formula $E = mc^2$ and block:",
		"",
		"$$",
		"\\sum_{i=1}^{n} x_i",
		"$$",
		"",
		"```go",
		"func main() { println(\"ok\") }",
		"```",
	}, "\n")

	out, err := svc.BuildStandaloneHTML(context.Background(), md, HTMLOptions{
		IncludeMath: true,
		IncludeTOC:  true,
		Theme:       "light",
	})
	if err != nil {
		t.Fatalf("BuildStandaloneHTML failed: %v", err)
	}

	checks := []string{
		`<title>System Architecture</title>`,
		`data-theme="light"`,
		`<nav class="doc-toc"`,
		`href="#overview"`,
		`data:font/woff2;base64,`,
		`katex.render(`,
		`<div class="code-block"`,
		`class="chroma"`,
		`@page`,
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("expected standalone HTML to contain %q", want)
		}
	}
}

func TestBuildStandaloneHTML_SkipsKaTeXWhenNoMathPresent(t *testing.T) {
	svc := NewService(renderer.NewMarkdownEngine())
	out, err := svc.BuildStandaloneHTML(context.Background(), "# Plain Doc\n\nJust prose.", HTMLOptions{
		IncludeMath: true,
		Theme:       "dark",
	})
	if err != nil {
		t.Fatalf("BuildStandaloneHTML failed: %v", err)
	}
	if !strings.Contains(out, `data-theme="dark"`) {
		t.Errorf("expected dark theme attribute")
	}
	if strings.Contains(out, `data:font/woff2;base64,`) {
		t.Errorf("should not embed KaTeX fonts when document has no math expressions")
	}
}

func TestBuildPDFHTML_CoverTOCAndPageCSS(t *testing.T) {
	svc := NewService(renderer.NewMarkdownEngine())
	out, err := svc.BuildPDFHTML(context.Background(), "# API Spec\n\n## Auth\n\nTokens.\n\n### JWT\n\nDetails.", PDFOptions{
		Title:        "API Specification",
		Subtitle:     "Internal Architecture Reference",
		Author:       "Engineering Team",
		Date:         "2026-12-09",
		IncludeCover: true,
		IncludeTOC:   true,
		IncludeMath:  true,
		PageSize:     "A4",
	})
	if err != nil {
		t.Fatalf("BuildPDFHTML failed: %v", err)
	}

	checks := []string{
		`<header class="doc-cover">`,
		`API Specification`,
		`Internal Architecture Reference`,
		`Engineering Team`,
		`2026-12-09`,
		`<nav class="doc-toc"`,
		`toc-level-2`,
		`toc-level-3`,
		`counter(page)`,
		`counter(pages)`,
		`@page :first`,
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("expected PDF HTML template to contain %q", want)
		}
	}
}

func TestExportHTML_WritesFile(t *testing.T) {
	svc := NewService(renderer.NewMarkdownEngine())
	outPath := filepath.Join(t.TempDir(), "exports", "guide.html")

	if err := svc.ExportHTML(context.Background(), "# Export Test\n\nHello!", outPath, HTMLOptions{
		Title:       "Export Test",
		IncludeMath: false,
	}); err != nil {
		t.Fatalf("ExportHTML failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read exported HTML failed: %v", err)
	}
	if !strings.Contains(string(data), "<h1>") && !strings.Contains(string(data), "Export Test") {
		t.Fatalf("unexpected exported HTML content")
	}
}

func TestDiscoverBrowser_InvalidOverrideReturnsNotFound(t *testing.T) {
	status := DiscoverBrowser("/nonexistent/path/to/browser-bin")
	if status.Found {
		t.Fatalf("expected Found=false for nonexistent override, got %+v", status)
	}
}
