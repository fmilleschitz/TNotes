package export

import (
	"embed"
	"encoding/base64"
	"regexp"
	"strings"
	"sync"
)

//go:embed assets/katex/katex.min.css assets/katex/katex.min.js assets/katex/fonts/*.woff2
var katexFS embed.FS

var (
	katexCacheOnce sync.Once
	cachedKaTeXCSS string
	cachedKaTeXJS  string
)

var fontFaceSrcRe = regexp.MustCompile(`src:url\(fonts/([^)]+\.woff2)\) format\("woff2"\)(?:,url\(fonts/[^)]+\) format\("[^"]+"\))*`)

func loadKaTeXAssets() (css string, js string) {
	katexCacheOnce.Do(func() {
		rawCSS, err := katexFS.ReadFile("assets/katex/katex.min.css")
		if err == nil {
			cachedKaTeXCSS = inlineKaTeXWoff2(string(rawCSS))
		}
		rawJS, err := katexFS.ReadFile("assets/katex/katex.min.js")
		if err == nil {
			cachedKaTeXJS = string(rawJS)
		}
	})
	return cachedKaTeXCSS, cachedKaTeXJS
}

// inlineKaTeXWoff2 rewrites every @font-face src in katex.min.css to a single embedded
// base64 woff2 data URI, dropping redundant woff/ttf fallbacks for compact offline HTML.
func inlineKaTeXWoff2(rawCSS string) string {
	return fontFaceSrcRe.ReplaceAllStringFunc(rawCSS, func(match string) string {
		sub := fontFaceSrcRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		fontName := sub[1]
		data, err := katexFS.ReadFile("assets/katex/fonts/" + fontName)
		if err != nil {
			return match
		}
		encoded := base64.StdEncoding.EncodeToString(data)
		return `src:url("data:font/woff2;base64,` + encoded + `") format("woff2")`
	})
}

func htmlContainsMath(renderedHTML string) bool {
	return strings.Contains(renderedHTML, `class="math-block"`) ||
		strings.Contains(renderedHTML, `class="math-inline"`)
}
