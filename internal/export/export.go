// Package export bundles standalone HTML documents (with embedded CSS, Chroma syntax
// highlighting, and offline KaTeX math) and renders print-styled PDFs via headless Edge/Chromium.
package export

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/fmilleschitz/TNotes/internal/renderer"
)

// HTMLOptions configures standalone HTML export.
type HTMLOptions struct {
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle,omitempty"`
	Author        string `json:"author,omitempty"`
	IncludeMath   bool   `json:"includeMath"`
	IncludeTOC    bool   `json:"includeToc"`
	Theme         string `json:"theme"` // "light" (default) or "dark"
	CustomCSS     string `json:"customCss,omitempty"`
	WorkspaceRoot string `json:"-"` // internal: bounds relative image inlining
	DocumentDir   string `json:"-"` // internal: base directory of the exported Markdown file
}

// PDFOptions configures headless Edge/Chromium PDF export.
type PDFOptions struct {
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle,omitempty"`
	Author          string `json:"author,omitempty"`
	Date            string `json:"date,omitempty"`
	IncludeTOC      bool   `json:"includeToc"`
	IncludeCover    bool   `json:"includeCover"`
	IncludeMath     bool   `json:"includeMath"`
	PageSize        string `json:"pageSize,omitempty"` // "A4" (default) or "Letter"
	BrowserOverride string `json:"browserOverride,omitempty"`
	CustomCSS       string `json:"customCss,omitempty"`
	WorkspaceRoot   string `json:"-"` // internal: bounds relative image inlining
	DocumentDir     string `json:"-"` // internal: base directory of the exported Markdown file
}

// Exporter converts rendered document content to portable HTML and PDF outputs.
type Exporter interface {
	ExportHTML(ctx context.Context, markdown string, outputPath string, opts HTMLOptions) error
	ExportPDF(ctx context.Context, markdown string, outputPath string, opts PDFOptions) error
}

// Service implements Exporter using Goldmark + embedded KaTeX assets + headless Edge/Chromium.
type Service struct {
	md *renderer.MarkdownEngine
}

// NewService constructs a new export Service sharing a Goldmark MarkdownEngine.
func NewService(md *renderer.MarkdownEngine) *Service {
	if md == nil {
		md = renderer.NewMarkdownEngine()
	}
	return &Service{md: md}
}

// DetectBrowser checks for an installed headless Edge/Chromium binary.
func (s *Service) DetectBrowser(override string) BrowserStatus {
	return DiscoverBrowser(override)
}

// BuildStandaloneHTML renders Markdown into a completely self-contained HTML5 document.
func (s *Service) BuildStandaloneHTML(ctx context.Context, markdown string, opts HTMLOptions) (string, error) {
	bodyHTML, err := s.md.ToPreviewHTML(ctx, markdown)
	if err != nil {
		return "", fmt.Errorf("render markdown for HTML export: %w", err)
	}

	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = firstHeadingTitle(bodyHTML)
	}
	if title == "" {
		title = "TNotes Document"
	}

	theme := strings.ToLower(strings.TrimSpace(opts.Theme))
	if theme != "dark" {
		theme = "light"
	}

	var tocHTML string
	if opts.IncludeTOC {
		tocHTML = buildTOCHTML(extractHeadings(bodyHTML))
	}

	embedKaTeX := opts.IncludeMath && htmlContainsMath(bodyHTML)
	var katexCSS, katexJS string
	if embedKaTeX {
		katexCSS, katexJS = loadKaTeXAssets()
	}

	if opts.WorkspaceRoot != "" {
		bodyHTML = inlineWorkspaceImages(bodyHTML, opts.WorkspaceRoot, opts.DocumentDir)
	}

	return executeDocumentTemplate(docTemplateData{
		Title:        title,
		Subtitle:     strings.TrimSpace(opts.Subtitle),
		Author:       strings.TrimSpace(opts.Author),
		Date:         time.Now().Format("2006-01-02"),
		Theme:        theme,
		PageSize:     "A4",
		IsPDF:        false,
		IncludeCover: false,
		TOCHTML:      template.HTML(tocHTML),
		BodyHTML:     template.HTML(bodyHTML),
		HasKaTeX:     embedKaTeX && katexCSS != "" && katexJS != "",
		KaTeXCSS:     template.CSS(katexCSS),
		KaTeXJS:      template.JS(katexJS),
		CustomCSS:    template.CSS(sanitizeCustomCSS(opts.CustomCSS)),
	})
}

// BuildPDFHTML renders Markdown into a print-optimized HTML document with cover page,
// Table of Contents, @page page numbering, and offline KaTeX support.
func (s *Service) BuildPDFHTML(ctx context.Context, markdown string, opts PDFOptions) (string, error) {
	bodyHTML, err := s.md.ToPreviewHTML(ctx, markdown)
	if err != nil {
		return "", fmt.Errorf("render markdown for PDF export: %w", err)
	}

	title := strings.TrimSpace(opts.Title)
	if title == "" {
		title = firstHeadingTitle(bodyHTML)
	}
	if title == "" {
		title = "Technical Documentation"
	}

	dateStr := strings.TrimSpace(opts.Date)
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	pageSize := strings.TrimSpace(opts.PageSize)
	if !strings.EqualFold(pageSize, "Letter") {
		pageSize = "A4"
	}

	var tocHTML string
	if opts.IncludeTOC {
		tocHTML = buildTOCHTML(extractHeadings(bodyHTML))
	}

	embedKaTeX := opts.IncludeMath && htmlContainsMath(bodyHTML)
	var katexCSS, katexJS string
	if embedKaTeX {
		katexCSS, katexJS = loadKaTeXAssets()
	}

	if opts.WorkspaceRoot != "" {
		bodyHTML = inlineWorkspaceImages(bodyHTML, opts.WorkspaceRoot, opts.DocumentDir)
	}

	return executeDocumentTemplate(docTemplateData{
		Title:        title,
		Subtitle:     strings.TrimSpace(opts.Subtitle),
		Author:       strings.TrimSpace(opts.Author),
		Date:         dateStr,
		Theme:        "light",
		PageSize:     pageSize,
		IsPDF:        true,
		IncludeCover: opts.IncludeCover,
		TOCHTML:      template.HTML(tocHTML),
		BodyHTML:     template.HTML(bodyHTML),
		HasKaTeX:     embedKaTeX && katexCSS != "" && katexJS != "",
		KaTeXCSS:     template.CSS(katexCSS),
		KaTeXJS:      template.JS(katexJS),
		CustomCSS:    template.CSS(sanitizeCustomCSS(opts.CustomCSS)),
	})
}

// ExportHTML writes a standalone HTML file to outputPath.
func (s *Service) ExportHTML(ctx context.Context, markdown string, outputPath string, opts HTMLOptions) error {
	if strings.TrimSpace(outputPath) == "" {
		return fmt.Errorf("HTML export output path is required")
	}
	htmlDoc, err := s.BuildStandaloneHTML(ctx, markdown, opts)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(outputPath, []byte(htmlDoc), 0o644); err != nil {
		return fmt.Errorf("write standalone HTML: %w", err)
	}
	return nil
}

// ExportPDF renders Markdown to HTML and prints it to PDF via headless Edge/Chromium.
func (s *Service) ExportPDF(ctx context.Context, markdown string, outputPath string, opts PDFOptions) error {
	if strings.TrimSpace(outputPath) == "" {
		return fmt.Errorf("PDF export output path is required")
	}
	browser := DiscoverBrowser(opts.BrowserOverride)
	if !browser.Found {
		return fmt.Errorf("no headless Microsoft Edge or Chromium executable found (configure a custom path or install Edge/Chrome)")
	}

	htmlDoc, err := s.BuildPDFHTML(ctx, markdown, opts)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create PDF output directory: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "tnotes-pdf-src-*")
	if err != nil {
		return fmt.Errorf("create temp dir for PDF HTML: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tmpHTML := filepath.Join(tmpDir, "document.html")
	if err := os.WriteFile(tmpHTML, []byte(htmlDoc), 0o644); err != nil {
		return fmt.Errorf("write temp PDF HTML: %w", err)
	}

	return renderHTMLFileToPDF(ctx, browser, tmpHTML, outputPath)
}

type docTemplateData struct {
	Title        string
	Subtitle     string
	Author       string
	Date         string
	Theme        string
	PageSize     string
	IsPDF        bool
	IncludeCover bool
	TOCHTML      template.HTML
	BodyHTML     template.HTML
	HasKaTeX     bool
	KaTeXCSS     template.CSS
	KaTeXJS      template.JS
	CustomCSS    template.CSS
}

var standaloneTemplate = template.Must(template.New("tnotes-export").Parse(`<!doctype html>
<html lang="en" data-theme="{{.Theme}}">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>{{.Title}}</title>
  {{- if .HasKaTeX }}
  <style>{{.KaTeXCSS}}</style>
  {{- end }}
  <style>
    :root {
      --bg: #ffffff;
      --surface: #f8fafc;
      --surface-header: #f1f5f9;
      --border: #e2e8f0;
      --text: #1e293b;
      --heading: #0f172a;
      --muted: #64748b;
      --accent: #0284c7;
      --accent-soft: #f0f9ff;
      --code-bg: #f8fafc;
      --inline-code-bg: #f1f5f9;
      --inline-code-text: #0f172a;
      --font-sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
      --font-mono: 'JetBrains Mono', 'Cascadia Code', 'Fira Code', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    }

    html[data-theme="dark"] {
      --bg: #0f1117;
      --surface: #151923;
      --surface-header: #1a202e;
      --border: #262e40;
      --text: #dbe3ef;
      --heading: #f8fafc;
      --muted: #94a3b8;
      --accent: #38bdf8;
      --accent-soft: rgba(56, 189, 248, 0.08);
      --code-bg: #0c0e14;
      --inline-code-bg: rgba(148, 163, 184, 0.14);
      --inline-code-text: #93c5fd;
    }

    * { box-sizing: border-box; }

    html, body {
      margin: 0;
      padding: 0;
      background: var(--bg);
      color: var(--text);
      font-family: var(--font-sans);
      font-size: 15px;
      line-height: 1.7;
      -webkit-font-smoothing: antialiased;
    }

    .doc-container {
      max-width: 860px;
      margin: 0 auto;
      padding: 40px 36px 72px 36px;
    }

    /* Cover Page */
    .doc-cover {
      min-height: 82vh;
      display: flex;
      flex-direction: column;
      justify-content: center;
      padding: 48px 0;
      border-bottom: 2px solid var(--border);
      margin-bottom: 40px;
      page-break-after: always;
      break-after: page;
    }

    .cover-kicker {
      font-family: var(--font-mono);
      font-size: 11px;
      text-transform: uppercase;
      letter-spacing: 0.12em;
      color: var(--accent);
      font-weight: 600;
      margin-bottom: 16px;
    }

    .cover-title {
      font-size: 2.8em;
      line-height: 1.15;
      letter-spacing: -0.025em;
      color: var(--heading);
      margin: 0 0 16px 0;
    }

    .cover-subtitle {
      font-size: 1.2em;
      color: var(--muted);
      margin: 0 0 36px 0;
      max-width: 640px;
    }

    .cover-rule {
      width: 72px;
      height: 4px;
      background: var(--accent);
      border: none;
      margin: 0 0 28px 0;
      border-radius: 2px;
    }

    .cover-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 24px;
      font-size: 13px;
      color: var(--muted);
    }

    .cover-meta strong {
      color: var(--heading);
      font-weight: 600;
    }

    /* Table of Contents */
    .doc-toc {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 20px 24px;
      margin: 0 0 32px 0;
    }

    .toc-title {
      margin: 0 0 12px 0;
      font-size: 13px;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--muted);
      border: none !important;
      padding: 0 !important;
    }

    .toc-list {
      list-style: none;
      margin: 0;
      padding: 0;
    }

    .toc-item {
      margin: 5px 0;
      line-height: 1.45;
    }

    .toc-level-1 { font-weight: 600; }
    .toc-level-2 { padding-left: 16px; }
    .toc-level-3 { padding-left: 32px; font-size: 0.94em; color: var(--muted); }

    .toc-item a {
      color: var(--text);
      text-decoration: none;
    }

    .toc-item a:hover {
      color: var(--accent);
      text-decoration: underline;
    }

    /* Markdown Typography */
    .doc-body h1,
    .doc-body h2,
    .doc-body h3,
    .doc-body h4,
    .doc-body h5,
    .doc-body h6 {
      color: var(--heading);
      font-weight: 650;
      line-height: 1.3;
      margin: 1.6em 0 0.65em 0;
      letter-spacing: -0.015em;
      break-after: avoid;
      page-break-after: avoid;
    }

    .doc-body > :first-child { margin-top: 0; }
    .doc-body h1 { font-size: 1.95em; padding-bottom: 0.3em; border-bottom: 1px solid var(--border); }
    .doc-body h2 { font-size: 1.45em; padding-bottom: 0.22em; border-bottom: 1px solid var(--border); }
    .doc-body h3 { font-size: 1.18em; }
    .doc-body p { margin: 0.85em 0; }
    .doc-body a { color: var(--accent); text-decoration: none; }
    .doc-body a:hover { text-decoration: underline; }
    .doc-body hr { border: none; border-top: 1px solid var(--border); margin: 2em 0; }

    .doc-body blockquote {
      margin: 1.1em 0;
      padding: 0.55em 1.15em;
      border-left: 3px solid var(--accent);
      background: var(--accent-soft);
      border-radius: 0 6px 6px 0;
      color: var(--text);
      break-inside: avoid;
    }

    .doc-body ul, .doc-body ol { padding-left: 1.65em; margin: 0.8em 0; }
    .doc-body li { margin: 0.3em 0; }

    .doc-body code:not(pre code) {
      font-family: var(--font-mono);
      font-size: 0.88em;
      padding: 0.14em 0.42em;
      border-radius: 4px;
      background: var(--inline-code-bg);
      color: var(--inline-code-text);
      border: 1px solid var(--border);
    }

    .doc-body table {
      width: 100%;
      border-collapse: collapse;
      margin: 1.25em 0;
      font-size: 0.92em;
      break-inside: avoid;
    }

    .doc-body th, .doc-body td {
      border: 1px solid var(--border);
      padding: 8px 12px;
      text-align: left;
    }

    .doc-body th {
      background: var(--surface-header);
      color: var(--heading);
      font-weight: 600;
    }

    .doc-body img { max-width: 100%; border-radius: 6px; }

    /* Code Blocks + Chroma Syntax Highlighting */
    .code-block {
      margin: 1.2em 0;
      border: 1px solid var(--border);
      border-radius: 8px;
      overflow: hidden;
      background: var(--code-bg);
      break-inside: avoid;
    }

    .code-block-header {
      padding: 5px 12px;
      background: var(--surface-header);
      border-bottom: 1px solid var(--border);
      font-family: var(--font-mono);
      font-size: 11px;
      color: var(--muted);
      text-transform: lowercase;
    }

    pre.chroma {
      margin: 0;
      padding: 13px 16px;
      overflow-x: auto;
      font-family: var(--font-mono);
      font-size: 12.8px;
      line-height: 1.55;
      color: var(--text);
      white-space: pre-wrap;
      word-break: break-word;
    }

    pre.chroma code {
      font-family: inherit;
      background: none;
      border: none;
      padding: 0;
      color: inherit;
    }

    /* Chroma Light Theme */
    html[data-theme="light"] .chroma .k,
    html[data-theme="light"] .chroma .kc,
    html[data-theme="light"] .chroma .kd,
    html[data-theme="light"] .chroma .kn,
    html[data-theme="light"] .chroma .kp,
    html[data-theme="light"] .chroma .kr { color: #7c3aed; font-weight: 500; }
    html[data-theme="light"] .chroma .kt { color: #db2777; }
    html[data-theme="light"] .chroma .s,
    html[data-theme="light"] .chroma .s1,
    html[data-theme="light"] .chroma .s2,
    html[data-theme="light"] .chroma .sa,
    html[data-theme="light"] .chroma .sb,
    html[data-theme="light"] .chroma .sc,
    html[data-theme="light"] .chroma .sd,
    html[data-theme="light"] .chroma .se { color: #059669; }
    html[data-theme="light"] .chroma .m,
    html[data-theme="light"] .chroma .mf,
    html[data-theme="light"] .chroma .mi,
    html[data-theme="light"] .chroma .mh { color: #d97706; }
    html[data-theme="light"] .chroma .nf,
    html[data-theme="light"] .chroma .fm { color: #2563eb; }
    html[data-theme="light"] .chroma .nc,
    html[data-theme="light"] .chroma .nn { color: #be185d; }
    html[data-theme="light"] .chroma .na,
    html[data-theme="light"] .chroma .nb { color: #0284c7; }
    html[data-theme="light"] .chroma .nt { color: #dc2626; }
    html[data-theme="light"] .chroma .c,
    html[data-theme="light"] .chroma .c1,
    html[data-theme="light"] .chroma .cm,
    html[data-theme="light"] .chroma .cp { color: #64748b; font-style: italic; }

    /* Chroma Dark Theme */
    html[data-theme="dark"] .chroma .k,
    html[data-theme="dark"] .chroma .kc,
    html[data-theme="dark"] .chroma .kd,
    html[data-theme="dark"] .chroma .kn,
    html[data-theme="dark"] .chroma .kp,
    html[data-theme="dark"] .chroma .kr { color: #c084fc; }
    html[data-theme="dark"] .chroma .kt { color: #f472b6; }
    html[data-theme="dark"] .chroma .s,
    html[data-theme="dark"] .chroma .s1,
    html[data-theme="dark"] .chroma .s2,
    html[data-theme="dark"] .chroma .sa,
    html[data-theme="dark"] .chroma .sb,
    html[data-theme="dark"] .chroma .sc,
    html[data-theme="dark"] .chroma .sd,
    html[data-theme="dark"] .chroma .se { color: #86efac; }
    html[data-theme="dark"] .chroma .m,
    html[data-theme="dark"] .chroma .mf,
    html[data-theme="dark"] .chroma .mi,
    html[data-theme="dark"] .chroma .mh { color: #fbbf24; }
    html[data-theme="dark"] .chroma .nf,
    html[data-theme="dark"] .chroma .fm { color: #60a5fa; }
    html[data-theme="dark"] .chroma .nc,
    html[data-theme="dark"] .chroma .nn { color: #f472b6; }
    html[data-theme="dark"] .chroma .na,
    html[data-theme="dark"] .chroma .nb { color: #38bdf8; }
    html[data-theme="dark"] .chroma .nt { color: #f87171; }
    html[data-theme="dark"] .chroma .c,
    html[data-theme="dark"] .chroma .c1,
    html[data-theme="dark"] .chroma .cm,
    html[data-theme="dark"] .chroma .cp { color: #64748b; font-style: italic; }

    /* Math Blocks */
    .math-block {
      margin: 1.2em 0;
      padding: 12px 16px;
      text-align: center;
      overflow-x: auto;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 6px;
      break-inside: avoid;
    }

    /* Print & @page CSS (PDF Export) */
    @page {
      size: {{.PageSize}};
      margin: 22mm 18mm 22mm 18mm;
      @top-left {
        content: "{{.Title}}";
        font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        font-size: 8.5pt;
        color: #64748b;
      }
      @bottom-left {
        content: "Generated with TNotes";
        font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        font-size: 8.5pt;
        color: #94a3b8;
      }
      @bottom-right {
        content: "Page " counter(page) " / " counter(pages);
        font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        font-size: 8.5pt;
        color: #64748b;
      }
    }

    {{- if .IncludeCover }}
    @page :first {
      @top-left { content: none; }
      @bottom-left { content: none; }
      @bottom-right { content: none; }
    }
    {{- end }}

    @media print {
      html, body {
        background: #ffffff !important;
        color: #1e293b !important;
        font-size: 10.5pt;
        -webkit-print-color-adjust: exact;
        print-color-adjust: exact;
      }

      .doc-container {
        max-width: none;
        padding: 0;
      }

      .doc-cover {
        min-height: 235mm;
        border-bottom: none;
        margin-bottom: 0;
      }

      {{- if and .IsPDF .TOCHTML }}
      .doc-toc {
        page-break-after: always;
        break-after: page;
      }
      {{- end }}

      a { color: #0284c7; }
    }
  </style>
  {{- if .CustomCSS }}
  <style>{{.CustomCSS}}</style>
  {{- end }}
</head>
<body>
  <main class="doc-container">
    {{- if .IncludeCover }}
    <header class="doc-cover">
      <div class="cover-kicker">Technical Documentation</div>
      <h1 class="cover-title">{{.Title}}</h1>
      {{- if .Subtitle }}
      <p class="cover-subtitle">{{.Subtitle}}</p>
      {{- end }}
      <hr class="cover-rule" />
      <div class="cover-meta">
        {{- if .Author }}
        <div><strong>Author:</strong> {{.Author}}</div>
        {{- end }}
        <div><strong>Date:</strong> {{.Date}}</div>
      </div>
    </header>
    {{- end }}

    {{- if .TOCHTML }}
    {{.TOCHTML}}
    {{- end }}

    <article class="doc-body">
      {{.BodyHTML}}
    </article>
  </main>

  {{- if .HasKaTeX }}
  <script>{{.KaTeXJS}}</script>
  <script>
    (function () {
      if (typeof katex === 'undefined') return;
      document.querySelectorAll('.math-block').forEach(function (el) {
        var tex = (el.textContent || '').trim();
        if (tex) katex.render(tex, el, { displayMode: true, throwOnError: false, strict: 'ignore', trust: false });
      });
      document.querySelectorAll('.math-inline').forEach(function (el) {
        var tex = (el.textContent || '').trim();
        var displayMode = el.getAttribute('data-display') === 'true';
        if (tex) katex.render(tex, el, { displayMode: displayMode, throwOnError: false, strict: 'ignore', trust: false });
      });
    })();
  </script>
  {{- end }}
</body>
</html>
`))

func executeDocumentTemplate(data docTemplateData) (string, error) {
	var buf bytes.Buffer
	if err := standaloneTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute export template: %w", err)
	}
	return buf.String(), nil
}

var (
	styleCloseRe = regexp.MustCompile(`(?i)<\s*/\s*style[^>]*>?`)
	scriptTagRe  = regexp.MustCompile(`(?i)<\s*/?\s*script[^>]*>?`)
	imgSrcAttrRe = regexp.MustCompile(`(<img\b[^>]*?\bsrc=")([^"]+)(")`)
)

// sanitizeCustomCSS prevents untrusted `.doceditor/templates/*.css` files from breaking out of
// `<style>` into `<script>` or injecting HTML comments.
func sanitizeCustomCSS(css string) string {
	if css == "" {
		return ""
	}
	cleaned := styleCloseRe.ReplaceAllString(css, `/* blocked */`)
	cleaned = scriptTagRe.ReplaceAllString(cleaned, `/* blocked */`)
	cleaned = strings.ReplaceAll(cleaned, "<!--", "/* blocked */")
	cleaned = strings.ReplaceAll(cleaned, "-->", "/* blocked */")
	return cleaned
}

var inlineImageMIME = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".svg":  "image/svg+xml",
}

const maxInlineImageBytes = 10 << 20 // 10 MB cap per embedded image

// inlineWorkspaceImages embeds workspace-contained relative `<img src="...">` files as base64 data URIs
// so standalone HTML and network-isolated headless PDF exports render local diagrams cleanly without
// needing `--allow-file-access-from-files`.
func inlineWorkspaceImages(renderedHTML string, workspaceRoot string, docDir string) string {
	realRoot, err := filepath.EvalSymlinks(workspaceRoot)
	if err != nil {
		return renderedHTML
	}
	baseDir := docDir
	if baseDir == "" {
		baseDir = realRoot
	}

	return imgSrcAttrRe.ReplaceAllStringFunc(renderedHTML, func(match string) string {
		parts := imgSrcAttrRe.FindStringSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		src := strings.TrimSpace(parts[2])
		lower := strings.ToLower(src)
		if src == "" || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "file:") || strings.HasPrefix(src, "//") {
			return match
		}
		// Strip optional query/fragment
		cleanSrc := src
		if idx := strings.IndexAny(cleanSrc, "?#"); idx != -1 {
			cleanSrc = cleanSrc[:idx]
		}
		mime, ok := inlineImageMIME[strings.ToLower(filepath.Ext(cleanSrc))]
		if !ok {
			return match
		}

		candidate := filepath.Join(baseDir, filepath.FromSlash(cleanSrc))
		realTarget, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			return match
		}
		rel, err := filepath.Rel(realRoot, realTarget)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return match
		}
		info, err := os.Stat(realTarget)
		if err != nil || info.IsDir() || info.Size() > maxInlineImageBytes {
			return match
		}
		raw, err := os.ReadFile(realTarget)
		if err != nil {
			return match
		}
		dataURI := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw)
		return parts[1] + dataURI + parts[3]
	})
}
