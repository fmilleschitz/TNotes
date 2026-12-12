package renderer

import (
	"bytes"
	"html"
	"strconv"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// KindMathBlock is the AST NodeKind for display math blocks ($$...$$).
var KindMathBlock = ast.NewNodeKind("MathBlock")

// KindMathInline is the AST NodeKind for inline math spans ($...$).
var KindMathInline = ast.NewNodeKind("MathInline")

// MathBlock represents a $$...$$ display math block in the Goldmark AST.
type MathBlock struct {
	ast.BaseBlock
	StartOffset int
	Raw         []byte
}

// Kind implements ast.Node.
func (n *MathBlock) Kind() ast.NodeKind { return KindMathBlock }

// Dump implements ast.Node.
func (n *MathBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// MathInline represents an inline $...$ (or inline $$...$$) math expression.
type MathInline struct {
	ast.BaseInline
	Display bool
	Raw     []byte
}

// Kind implements ast.Node.
func (n *MathInline) Kind() ast.NodeKind { return KindMathInline }

// Dump implements ast.Node.
func (n *MathInline) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type mathBlockParser struct{}

func (b *mathBlockParser) Trigger() []byte {
	return []byte{'$'}
}

func (b *mathBlockParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	// Indented lines (>= 4 spaces) belong to CommonMark indented code blocks, not math blocks (BUG-04).
	if pc.BlockIndent() >= 4 {
		return nil, parser.NoChildren
	}
	line, segment := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || pos >= len(line) {
		return nil, parser.NoChildren
	}
	rest := line[pos:]
	if len(rest) < 2 || rest[0] != '$' || rest[1] != '$' {
		return nil, parser.NoChildren
	}

	node := &MathBlock{StartOffset: segment.Start + pos}
	afterOpen := rest[2:]
	trimmedAfter := bytes.TrimRight(afterOpen, " \t\r\n")

	// Single-line display math: $$ ... $$ (only when no intermediate $$ splits the line).
	if len(trimmedAfter) >= 2 && bytes.HasSuffix(trimmedAfter, []byte("$$")) {
		inner := trimmedAfter[:len(trimmedAfter)-2]
		if findClosingDoubleDollar(inner, 0) != -1 {
			// Multiple $$...$$ expressions on one line: delegate to mathInlineParser.
			return nil, parser.NoChildren
		}
		trimmedInner := bytes.TrimSpace(inner)
		if len(trimmedInner) == 0 {
			return nil, parser.NoChildren
		}
		node.Raw = append([]byte(nil), trimmedInner...)
		reader.AdvanceToEOL()
		node.SetAttributeString("_closed", true)
		return node, parser.NoChildren
	}

	// Only open a multi-line display math block when the opening line is solely `$$` (+ optional whitespace).
	// Lines like `$$x$$ followed by prose` must fall through to mathInlineParser instead of swallowing the document.
	if len(trimmedAfter) > 0 {
		return nil, parser.NoChildren
	}
	reader.AdvanceToEOL()
	return node, parser.NoChildren
}

func (b *mathBlockParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	mb, ok := node.(*MathBlock)
	if !ok {
		return parser.Close
	}
	if _, closed := mb.AttributeString("_closed"); closed {
		return parser.Close
	}

	line, _ := reader.PeekLine()
	trimmed := bytes.TrimSpace(line)
	if bytes.Equal(trimmed, []byte("$$")) {
		reader.AdvanceToEOL()
		return parser.Close
	}
	if bytes.HasSuffix(trimmed, []byte("$$")) {
		content := bytes.TrimRight(trimmed[:len(trimmed)-2], " \t")
		if len(content) > 0 {
			mb.Raw = append(mb.Raw, content...)
		}
		reader.AdvanceToEOL()
		return parser.Close
	}

	mb.Raw = append(mb.Raw, bytes.TrimRight(line, "\r\n")...)
	mb.Raw = append(mb.Raw, '\n')
	reader.AdvanceToEOL()
	return parser.Continue | parser.NoChildren
}

func (b *mathBlockParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	if mb, ok := node.(*MathBlock); ok {
		mb.Raw = bytes.TrimSpace(mb.Raw)
	}
}

func (b *mathBlockParser) CanInterruptParagraph() bool { return true }
func (b *mathBlockParser) CanAcceptIndentedLine() bool { return true }

type mathInlineParser struct{}

func (p *mathInlineParser) Trigger() []byte {
	return []byte{'$'}
}

func (p *mathInlineParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, seg := block.PeekLine()
	if len(line) < 2 || line[0] != '$' {
		return nil
	}

	// Do not trigger if preceded by an odd number of backslashes.
	source := block.Source()
	if seg.Start > 0 && isEscaped(source, seg.Start) {
		return nil
	}

	// Inline display math: $$...$$ inside a paragraph
	if len(line) >= 4 && line[1] == '$' {
		end := findClosingDoubleDollar(line, 2)
		if end > 2 {
			raw := bytes.TrimSpace(line[2:end])
			if len(raw) > 0 {
				block.Advance(end + 2)
				return &MathInline{
					Display: true,
					Raw:     append([]byte(nil), raw...),
				}
			}
		}
		return nil
	}

	// Single $ inline math (Pandoc / KaTeX rules to avoid matching "$5 and $10").
	if isSpaceByte(line[1]) || line[1] == '$' {
		return nil
	}

	end := findClosingSingleDollar(line, 1)
	if end <= 1 {
		return nil
	}
	if isSpaceByte(line[end-1]) {
		return nil
	}
	// Reject closing $ immediately followed by a digit (currency like "$5 and $10").
	if end+1 < len(line) && unicode.IsDigit(rune(line[end+1])) {
		return nil
	}

	raw := line[1:end]
	block.Advance(end + 1)
	return &MathInline{
		Display: false,
		Raw:     append([]byte(nil), raw...),
	}
}

func isEscaped(src []byte, pos int) bool {
	count := 0
	for i := pos - 1; i >= 0 && src[i] == '\\'; i-- {
		count++
	}
	return count%2 == 1
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

func findClosingDoubleDollar(line []byte, start int) int {
	for i := start; i+1 < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		// Never cross inline code span delimiters or newlines (BUG-04).
		if line[i] == '`' || line[i] == '\n' {
			return -1
		}
		if line[i] == '$' && line[i+1] == '$' {
			return i
		}
	}
	return -1
}

func findClosingSingleDollar(line []byte, start int) int {
	for i := start; i < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		// Never cross inline code span delimiters or newlines (BUG-04).
		if line[i] == '`' || line[i] == '\n' {
			return -1
		}
		if line[i] == '$' {
			return i
		}
	}
	return -1
}

type mathHTMLRenderer struct{}

func (r *mathHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindMathBlock, r.renderMathBlock)
	reg.Register(KindMathInline, r.renderMathInline)
}

func (r *mathHTMLRenderer) renderMathBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	mb := n.(*MathBlock)
	_, _ = w.WriteString(`<div class="math-block"`)
	if lineVal, ok := mb.AttributeString("data-line"); ok {
		if b, ok := lineVal.([]byte); ok {
			_, _ = w.WriteString(` data-line="`)
			_, _ = w.Write(b)
			_, _ = w.WriteString(`"`)
		} else if i, ok := lineVal.(int); ok {
			_, _ = w.WriteString(` data-line="`)
			_, _ = w.WriteString(strconv.Itoa(i))
			_, _ = w.WriteString(`"`)
		}
	}
	_, _ = w.WriteString(`>`)
	_, _ = w.WriteString(html.EscapeString(string(mb.Raw)))
	_, _ = w.WriteString("</div>\n")
	return ast.WalkSkipChildren, nil
}

func (r *mathHTMLRenderer) renderMathInline(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	mi := n.(*MathInline)
	if mi.Display {
		_, _ = w.WriteString(`<span class="math-inline" data-display="true">`)
	} else {
		_, _ = w.WriteString(`<span class="math-inline">`)
	}
	_, _ = w.WriteString(html.EscapeString(string(mi.Raw)))
	_, _ = w.WriteString(`</span>`)
	return ast.WalkSkipChildren, nil
}

// MathExtension registers LaTeX math block ($$...$$) and inline ($...$) parsing
// in Goldmark without mangling underscores, backslashes, or code spans.
var MathExtension goldmark.Extender = &mathExtender{}

type mathExtender struct{}

func (e *mathExtender) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithBlockParsers(
			util.Prioritized(&mathBlockParser{}, 700),
		),
		parser.WithInlineParsers(
			// Priority 150: after code spans (100), before links (200) and emphasis (500).
			util.Prioritized(&mathInlineParser{}, 150),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&mathHTMLRenderer{}, 100),
		),
	)
}
