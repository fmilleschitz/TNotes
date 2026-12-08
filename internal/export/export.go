// Package export bundles standalone HTML documents and renders print-styled PDFs
// via headless Edge/Chromium (--print-to-pdf). Implemented in Milestone 2.
package export

import "context"

// HTMLOptions configures standalone HTML export.
type HTMLOptions struct {
	Title       string `json:"title"`
	IncludeMath bool   `json:"includeMath"`
	Theme       string `json:"theme"`
}

// PDFOptions configures headless browser PDF export.
type PDFOptions struct {
	Title           string `json:"title"`
	IncludeTOC      bool   `json:"includeToc"`
	IncludeCover    bool   `json:"includeCover"`
	BrowserOverride string `json:"browserOverride,omitempty"`
}

// Exporter converts rendered document content to portable output formats.
type Exporter interface {
	ExportHTML(ctx context.Context, markdown string, outputPath string, opts HTMLOptions) error
	ExportPDF(ctx context.Context, markdown string, outputPath string, opts PDFOptions) error
}
