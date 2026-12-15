package renderer

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"
	"sync"

	chroma "github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MarkdownEngine implements DocumentEngine using Goldmark + Chroma syntax highlighting
// + LaTeX math passthrough (for KaTeX in the WebView) + data-line injection.
type MarkdownEngine struct {
	md      goldmark.Markdown
	pdfFunc func(ctx context.Context, source string, outputPath string) error
}

// NewMarkdownEngine creates a configured Goldmark renderer.
// Raw HTML is intentionally NOT marked unsafe to protect the preview WebView against XSS.
func NewMarkdownEngine() *MarkdownEngine {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.DefinitionList,
			extension.Typographer,
			MathExtension,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(
				util.Prioritized(&lineNumberTransformer{}, 100),
			),
		),
		goldmark.WithRendererOptions(
			gmhtml.WithHardWraps(),
			gmhtml.WithXHTML(),
			renderer.WithNodeRenderers(
				util.Prioritized(newCodeBlockRenderer(), 100),
			),
		),
	)
	return &MarkdownEngine{md: md}
}

// Format implements DocumentEngine.
func (e *MarkdownEngine) Format() string {
	return "markdown"
}

// ToPreviewHTML implements DocumentEngine.
func (e *MarkdownEngine) ToPreviewHTML(ctx context.Context, source string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// Normalize CRLF -> LF so byte offsets and 1-based line numbers match CodeMirror on Windows.
	normalized := strings.ReplaceAll(source, "\r\n", "\n")
	var buf bytes.Buffer
	if err := e.md.Convert([]byte(normalized), &buf); err != nil {
		return "", fmt.Errorf("goldmark convert: %w", err)
	}
	return buf.String(), nil
}

// SetPDFExporter attaches a PDF rendering pipeline (wired by app startup using internal/export).
func (e *MarkdownEngine) SetPDFExporter(fn func(ctx context.Context, source string, outputPath string) error) {
	e.pdfFunc = fn
}

// ToPDF implements DocumentEngine using the configured headless Edge/Chromium export pipeline.
func (e *MarkdownEngine) ToPDF(ctx context.Context, source string, outputPath string) error {
	if e.pdfFunc != nil {
		return e.pdfFunc(ctx, source, outputPath)
	}
	return fmt.Errorf("markdown PDF export: %w", ErrNotImplemented)
}

// lineNumberTransformer attaches 1-based `data-line` attributes to block-level AST nodes
// so the frontend preview pane can synchronize scrolling accurately with CodeMirror 6.
type lineNumberTransformer struct{}

func (t *lineNumberTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	lineStarts := computeLineStarts(source)

	// Pass 1: annotate every block node that directly owns source segments (or MathBlock offset).
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || n.Type() != ast.TypeBlock || n.Kind() == ast.KindDocument {
			return ast.WalkContinue, nil
		}

		if mb, ok := n.(*MathBlock); ok {
			line := offsetToLine(lineStarts, mb.StartOffset)
			n.SetAttributeString("data-line", []byte(strconv.Itoa(line)))
			return ast.WalkContinue, nil
		}

		if lines := n.Lines(); lines != nil && lines.Len() > 0 {
			offset := lines.At(0).Start
			line := offsetToLine(lineStarts, offset)
			// Fenced code blocks store body lines; point data-line to the opening fence line.
			if n.Kind() == ast.KindFencedCodeBlock && line > 1 {
				line--
			}
			n.SetAttributeString("data-line", []byte(strconv.Itoa(line)))
		}
		return ast.WalkContinue, nil
	})

	// Pass 2 (post-order): propagate first child's data-line up to container blocks
	// (e.g., Blockquote, List, ListItem, Table) that don't own direct Lines segments.
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering || n.Type() != ast.TypeBlock || n.Kind() == ast.KindDocument {
			return ast.WalkContinue, nil
		}
		if _, exists := n.AttributeString("data-line"); exists {
			return ast.WalkContinue, nil
		}
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			if val, ok := child.AttributeString("data-line"); ok {
				n.SetAttributeString("data-line", val)
				break
			}
		}
		return ast.WalkContinue, nil
	})

	// Pass 3 (pre-order): annotate remaining line-less block nodes (e.g. ThematicBreak <hr>,
	// empty headings, empty fenced code blocks) monotonically from the preceding block's line (BUG-12.6).
	lastLine := 1
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || n.Type() != ast.TypeBlock || n.Kind() == ast.KindDocument {
			return ast.WalkContinue, nil
		}
		if val, exists := n.AttributeString("data-line"); exists {
			if b, ok := val.([]byte); ok {
				if parsed, err := strconv.Atoi(string(b)); err == nil && parsed > 0 {
					lastLine = parsed
				}
			}
			return ast.WalkContinue, nil
		}
		inferred := lastLine
		if inferred < len(lineStarts) && n.PreviousSibling() != nil {
			inferred++
		}
		n.SetAttributeString("data-line", []byte(strconv.Itoa(inferred)))
		lastLine = inferred
		return ast.WalkContinue, nil
	})
}

func computeLineStarts(src []byte) []int {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func offsetToLine(lineStarts []int, offset int) int {
	if offset <= 0 || len(lineStarts) == 0 {
		return 1
	}
	// Find the greatest index i with lineStarts[i] <= offset.
	idx := sort.Search(len(lineStarts), func(i int) bool {
		return lineStarts[i] > offset
	})
	if idx <= 0 {
		return 1
	}
	return idx
}

const maxHighlightCacheEntries = 256

// codeBlockRenderer renders FencedCodeBlock nodes with Chroma CSS classes and data-line attributes.
// Coalesced lexers and highlighted HTML blocks are cached in-memory so unchanged code blocks
// skip Chroma tokenization during live typing.
type codeBlockRenderer struct {
	formatter *chromahtml.Formatter
	style     *chroma.Style

	mu        sync.RWMutex
	lexers    map[string]chroma.Lexer
	hlCache   map[string]string
	hlOrder   []string
}

func newCodeBlockRenderer() *codeBlockRenderer {
	return &codeBlockRenderer{
		formatter: chromahtml.New(
			chromahtml.WithClasses(true),
			chromahtml.PreventSurroundingPre(true),
		),
		style:   styles.Fallback,
		lexers:  make(map[string]chroma.Lexer, 16),
		hlCache: make(map[string]string, 64),
	}
}

func (r *codeBlockRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *codeBlockRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	n := node.(*ast.FencedCodeBlock)

	var codeBuf bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		codeBuf.Write(seg.Value(source))
	}
	rawCode := codeBuf.String()
	lang := strings.TrimSpace(string(n.Language(source)))

	_, _ = w.WriteString(`<div class="code-block"`)
	if val, ok := n.AttributeString("data-line"); ok {
		if b, ok := val.([]byte); ok {
			_, _ = w.WriteString(` data-line="`)
			_, _ = w.Write(b)
			_, _ = w.WriteString(`"`)
		}
	}
	if lang != "" {
		_, _ = w.WriteString(` data-lang="`)
		_, _ = w.WriteString(html.EscapeString(lang))
		_, _ = w.WriteString(`"`)
	}
	_, _ = w.WriteString(`>`)

	if lang != "" {
		_, _ = w.WriteString(`<div class="code-block-header"><span class="code-lang">`)
		_, _ = w.WriteString(html.EscapeString(lang))
		_, _ = w.WriteString(`</span></div>`)
	}

	_, _ = w.WriteString(`<pre class="chroma"><code`)
	if lang != "" {
		_, _ = w.WriteString(` class="language-`)
		_, _ = w.WriteString(html.EscapeString(lang))
		_, _ = w.WriteString(`"`)
	}
	_, _ = w.WriteString(`>`)

	if highlighted, ok := r.highlight(lang, rawCode); ok {
		_, _ = w.WriteString(highlighted)
	} else {
		_, _ = w.WriteString(html.EscapeString(rawCode))
	}

	_, _ = w.WriteString("</code></pre></div>\n")
	return ast.WalkSkipChildren, nil
}

func (r *codeBlockRenderer) getLexer(lang string) chroma.Lexer {
	key := strings.ToLower(lang)
	r.mu.RLock()
	if lex, ok := r.lexers[key]; ok {
		r.mu.RUnlock()
		return lex
	}
	r.mu.RUnlock()

	lex := lexers.Get(lang)
	if lex != nil {
		lex = chroma.Coalesce(lex)
	}
	r.mu.Lock()
	if len(r.lexers) < 64 {
		r.lexers[key] = lex
	}
	r.mu.Unlock()
	return lex
}

func (r *codeBlockRenderer) highlight(lang, code string) (string, bool) {
	if lang == "" {
		return "", false
	}

	cacheKey := lang + "\x00" + code
	if len(code) <= 32*1024 {
		r.mu.RLock()
		if cached, ok := r.hlCache[cacheKey]; ok {
			r.mu.RUnlock()
			return cached, true
		}
		r.mu.RUnlock()
	}

	lexer := r.getLexer(lang)
	if lexer == nil {
		return "", false
	}
	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return "", false
	}
	var out bytes.Buffer
	out.Grow(len(code) * 2)
	if err := r.formatter.Format(&out, r.style, iterator); err != nil {
		return "", false
	}
	highlighted := out.String()

	if len(code) <= 32*1024 {
		r.mu.Lock()
		if _, exists := r.hlCache[cacheKey]; !exists {
			if len(r.hlOrder) >= maxHighlightCacheEntries {
				evict := r.hlOrder[0]
				r.hlOrder = r.hlOrder[1:]
				delete(r.hlCache, evict)
			}
			r.hlCache[cacheKey] = highlighted
			r.hlOrder = append(r.hlOrder, cacheKey)
		}
		r.mu.Unlock()
	}
	return highlighted, true
}
