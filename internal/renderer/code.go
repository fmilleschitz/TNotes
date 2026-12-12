package renderer

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"
)

// CodeEngine renders non-Markdown source code and configuration files as syntax-highlighted
// HTML using Chroma with per-line data-line attributes for preview scroll sync (BUG-11.3).
type CodeEngine struct {
	language string
	hl       *codeBlockRenderer
	pdfFunc  func(ctx context.Context, source string, outputPath string) error
}

// NewCodeEngine creates a DocumentEngine that renders source files of the given language.
func NewCodeEngine(language string) *CodeEngine {
	return &CodeEngine{
		language: strings.ToLower(strings.TrimSpace(language)),
		hl:       newCodeBlockRenderer(),
	}
}

// Format implements DocumentEngine.
func (e *CodeEngine) Format() string {
	if e.language == "" {
		return "code"
	}
	return e.language
}

// SetPDFExporter attaches a PDF export callback.
func (e *CodeEngine) SetPDFExporter(fn func(ctx context.Context, source string, outputPath string) error) {
	e.pdfFunc = fn
}

// ToPreviewHTML implements DocumentEngine.
func (e *CodeEngine) ToPreviewHTML(ctx context.Context, source string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	normalized := strings.ReplaceAll(source, "\r\n", "\n")

	var out bytes.Buffer
	out.WriteString(`<div class="code-block code-document" data-line="1"`)
	if e.language != "" {
		out.WriteString(` data-lang="`)
		out.WriteString(html.EscapeString(e.language))
		out.WriteString(`"`)
	}
	out.WriteString(`>`)
	if e.language != "" {
		out.WriteString(`<div class="code-block-header"><span class="code-lang">`)
		out.WriteString(html.EscapeString(e.language))
		out.WriteString(`</span></div>`)
	}
	out.WriteString(`<pre class="chroma"><code`)
	if e.language != "" {
		out.WriteString(` class="language-`)
		out.WriteString(html.EscapeString(e.language))
		out.WriteString(`"`)
	}
	out.WriteString(`>`)

	if e.language != "" && e.language != "text" {
		if highlighted, ok := e.hl.highlight(e.language, normalized); ok {
			out.WriteString(annotateChromaLines(highlighted))
			out.WriteString("</code></pre></div>\n")
			return out.String(), nil
		}
	}

	// Plain-text fallback with per-line data-line anchors.
	lines := strings.Split(normalized, "\n")
	for i, line := range lines {
		out.WriteString(`<span class="line" data-line="`)
		out.WriteString(strconv.Itoa(i + 1))
		out.WriteString(`">`)
		out.WriteString(html.EscapeString(line))
		if i < len(lines)-1 {
			out.WriteByte('\n')
		}
		out.WriteString(`</span>`)
	}
	out.WriteString("</code></pre></div>\n")
	return out.String(), nil
}

// ToPDF implements DocumentEngine.
func (e *CodeEngine) ToPDF(ctx context.Context, source string, outputPath string) error {
	if e.pdfFunc != nil {
		return e.pdfFunc(ctx, source, outputPath)
	}
	return fmt.Errorf("code PDF export: %w", ErrNotImplemented)
}

// annotateChromaLines injects sequential 1-based data-line attributes onto Chroma's
// `<span class="line">` elements so preview scroll sync stays aligned with the editor.
func annotateChromaLines(highlighted string) string {
	const needle = `<span class="line">`
	if !strings.Contains(highlighted, needle) {
		return highlighted
	}
	var b strings.Builder
	b.Grow(len(highlighted) + 256)
	rest := highlighted
	lineNum := 1
	for {
		idx := strings.Index(rest, needle)
		if idx == -1 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:idx])
		b.WriteString(`<span class="line" data-line="`)
		b.WriteString(strconv.Itoa(lineNum))
		b.WriteString(`">`)
		lineNum++
		rest = rest[idx+len(needle):]
	}
	return b.String()
}
