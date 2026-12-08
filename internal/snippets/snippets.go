// Package snippets manages reusable code snippets (YAML/Markdown) and code notes
// indexed via pure-Go SQLite FTS5 (modernc.org/sqlite). Implemented in Milestone 2.
package snippets

import "context"

// Snippet represents a triggerable code or documentation template for CodeMirror Tab-stops.
type Snippet struct {
	ID          string   `json:"id" yaml:"id"`
	Title       string   `json:"title" yaml:"title"`
	Trigger     string   `json:"trigger" yaml:"trigger"`
	Language    string   `json:"language" yaml:"language"`
	Body        string   `json:"body" yaml:"body"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Tags        []string `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// Store persists and searches snippets and code notes.
type Store interface {
	Search(ctx context.Context, query string) ([]Snippet, error)
	Upsert(ctx context.Context, snippet Snippet) error
	Delete(ctx context.Context, id string) error
}
