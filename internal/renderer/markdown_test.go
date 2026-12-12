package renderer

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMarkdownEngine_DataLineAttributes(t *testing.T) {
	engine := NewMarkdownEngine()
	src := strings.Join([]string{
		"# Title",          // line 1
		"",                 // line 2
		"First paragraph.", // line 3
		"",                 // line 4
		"```go",            // line 5
		"fmt.Println(1)",   // line 6
		"```",              // line 7
		"",                 // line 8
		"- item one",       // line 9
		"- item two",       // line 10
		"",                 // line 11
		"$$",               // line 12
		"E = mc^2",         // line 13
		"$$",               // line 14
	}, "\n")

	htmlOut, err := engine.ToPreviewHTML(context.Background(), src)
	if err != nil {
		t.Fatalf("ToPreviewHTML failed: %v", err)
	}

	checks := []struct {
		desc   string
		substr string
	}{
		{"heading data-line 1", `data-line="1"`},
		{"paragraph data-line 3", `<p data-line="3">First paragraph.</p>`},
		{"fenced code data-line 5", `<div class="code-block" data-line="5" data-lang="go">`},
		{"list item data-line 9", `data-line="9"`},
		{"list item data-line 10", `data-line="10"`},
		{"math block data-line 12", `<div class="math-block" data-line="12">E = mc^2</div>`},
	}

	for _, c := range checks {
		if !strings.Contains(htmlOut, c.substr) {
			t.Errorf("%s: expected substring %q in output:\n%s", c.desc, c.substr, htmlOut)
		}
	}
}

func TestMarkdownEngine_MathHandling(t *testing.T) {
	engine := NewMarkdownEngine()

	tests := []struct {
		name        string
		input       string
		wantContain []string
		wantAbsent  []string
	}{
		{
			name:        "inline math preserves underscores and backslashes",
			input:       `Formula $x_1 + x_2 = \alpha_i$ end.`,
			wantContain: []string{`<span class="math-inline">x_1 + x_2 = \alpha_i</span>`},
			wantAbsent:  []string{`<em>`},
		},
		{
			name:        "currency amounts are not treated as math",
			input:       `It costs $5 and $10 today.`,
			wantContain: []string{`$5 and $10`},
			wantAbsent:  []string{`math-inline`},
		},
		{
			name:        "code span protects dollar signs",
			input:       "Use `$HOME` and `$PATH` in bash.",
			wantContain: []string{`<code>$HOME</code>`, `<code>$PATH</code>`},
			wantAbsent:  []string{`math-inline`},
		},
		{
			name:        "multiline display math preserves matrix double backslashes",
			input:       "$$\n\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}\n$$",
			wantContain: []string{`<div class="math-block" data-line="1">\begin{pmatrix} a &amp; b \\ c &amp; d \end{pmatrix}</div>`},
		},
		{
			name:        "single-line display math followed by paragraph",
			input:       "$$a^2 + b^2 = c^2$$\nNext line paragraph.",
			wantContain: []string{`<div class="math-block" data-line="1">a^2 + b^2 = c^2</div>`, `<p data-line="2">Next line paragraph.</p>`},
		},
		{
			name:       "escaped dollar sign does not open math",
			input:      `Price is \$100 and \$200.`,
			wantAbsent: []string{`math-inline`},
		},
		{
			name:        "inline double dollar followed by prose does not swallow document (BUG-04)",
			input:       "$$x^2$$ followed by prose\n\nSecond paragraph.",
			wantContain: []string{`<span class="math-inline" data-display="true">x^2</span>`, `followed by prose`, `<p data-line="3">Second paragraph.</p>`},
			wantAbsent:  []string{`<div class="math-block"`},
		},
		{
			name:        "two display math expressions on one line both render (BUG-04)",
			input:       "$$a$$ and $$b$$",
			wantContain: []string{`<span class="math-inline" data-display="true">a</span>`, `<span class="math-inline" data-display="true">b</span>`},
			wantAbsent:  []string{`<div class="math-block"`},
		},
		{
			name:        "4-space indented double dollar stays code block (BUG-04)",
			input:       "    $$not math$$",
			wantContain: []string{`<pre><code>$$not math$$`},
			wantAbsent:  []string{`math-block`, `math-inline`},
		},
		{
			name:        "unclosed dollar before code span does not swallow backticks (BUG-04)",
			input:       "Use $foo and `bar $baz` here.",
			wantContain: []string{`<code>bar $baz</code>`},
			wantAbsent:  []string{`math-inline`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := engine.ToPreviewHTML(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("ToPreviewHTML error: %v", err)
			}
			for _, want := range tc.wantContain {
				if !strings.Contains(out, want) {
					t.Errorf("expected %q in:\n%s", want, out)
				}
			}
			for _, absent := range tc.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("did not expect %q in:\n%s", absent, out)
				}
			}
		})
	}
}

func TestMarkdownEngine_XSSProtection(t *testing.T) {
	engine := NewMarkdownEngine()
	out, err := engine.ToPreviewHTML(context.Background(), `<script>alert("xss")</script>`)
	if err != nil {
		t.Fatalf("ToPreviewHTML failed: %v", err)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("raw script tag must not appear in rendered preview:\n%s", out)
	}
}

func TestMarkdownEngine_CRLFNormalization(t *testing.T) {
	engine := NewMarkdownEngine()
	out, err := engine.ToPreviewHTML(context.Background(), "# One\r\n\r\nParagraph on line 3\r\n")
	if err != nil {
		t.Fatalf("ToPreviewHTML failed: %v", err)
	}
	if !strings.Contains(out, `<p data-line="3">Paragraph on line 3</p>`) {
		t.Errorf("expected line 3 on CRLF input, got:\n%s", out)
	}
}

func TestRegistry_DispatchAndToPDFStub(t *testing.T) {
	reg := NewDefaultRegistry()
	if got := reg.EngineForPath("docs/guide.MD").Format(); got != "markdown" {
		t.Fatalf("expected markdown engine, got %q", got)
	}
	err := reg.ExportPDF(context.Background(), "docs/guide.md", "# Hi", "/tmp/out.pdf")
	if !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("expected ErrNotImplemented, got %v", err)
	}

	// BUG-11.3: Non-Markdown code files use CodeEngine with Chroma highlighting and data-line anchors.
	codeHTML, err := reg.RenderHTML(context.Background(), "main.go", "package main\n\nfunc main() {}\n")
	if err != nil {
		t.Fatalf("CodeEngine RenderHTML failed: %v", err)
	}
	if !strings.Contains(codeHTML, `data-lang="go"`) || !strings.Contains(codeHTML, `data-line="1"`) {
		t.Fatalf("expected highlighted Go code with data-line attributes, got:\n%s", codeHTML)
	}
}
