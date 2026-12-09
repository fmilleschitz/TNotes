package export

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// HeadingItem represents a heading extracted from rendered Markdown HTML for TOC generation.
type HeadingItem struct {
	Level int
	ID    string
	Text  string
}

var (
	headingTagRe = regexp.MustCompile(`(?is)<h([1-3])\b([^>]*)>(.*?)</h[1-3]>`)
	idAttrRe     = regexp.MustCompile(`(?i)\bid="([^"]+)"`)
	stripTagsRe  = regexp.MustCompile(`<[^>]+>`)
)

func extractHeadings(renderedHTML string) []HeadingItem {
	matches := headingTagRe.FindAllStringSubmatch(renderedHTML, -1)
	if len(matches) == 0 {
		return nil
	}

	items := make([]HeadingItem, 0, len(matches))
	for _, m := range matches {
		level := int(m[1][0] - '0')
		attrs := m[2]
		inner := m[3]

		var id string
		if idMatch := idAttrRe.FindStringSubmatch(attrs); len(idMatch) >= 2 {
			id = html.UnescapeString(idMatch[1])
		}
		plain := strings.TrimSpace(html.UnescapeString(stripTagsRe.ReplaceAllString(inner, "")))
		if plain == "" {
			continue
		}
		items = append(items, HeadingItem{
			Level: level,
			ID:    id,
			Text:  plain,
		})
	}
	return items
}

func firstHeadingTitle(renderedHTML string) string {
	for _, h := range extractHeadings(renderedHTML) {
		if h.Level == 1 && h.Text != "" {
			return h.Text
		}
	}
	headings := extractHeadings(renderedHTML)
	if len(headings) > 0 {
		return headings[0].Text
	}
	return ""
}

func buildTOCHTML(headings []HeadingItem) string {
	if len(headings) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(`<nav class="doc-toc" aria-label="Table of Contents">`)
	sb.WriteString(`<h2 class="toc-title">Table of Contents</h2><ul class="toc-list">`)
	for _, h := range headings {
		fmt.Fprintf(&sb, `<li class="toc-item toc-level-%d">`, h.Level)
		if h.ID != "" {
			fmt.Fprintf(&sb, `<a href="#%s">%s</a>`, html.EscapeString(h.ID), html.EscapeString(h.Text))
		} else {
			sb.WriteString(html.EscapeString(h.Text))
		}
		sb.WriteString(`</li>`)
	}
	sb.WriteString(`</ul></nav>`)
	return sb.String()
}
