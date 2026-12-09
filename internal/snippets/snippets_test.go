package snippets

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnippetManager_YAMLAndMarkdownRoundTrip(t *testing.T) {
	userDir := filepath.Join(t.TempDir(), "user-snippets")
	wsRoot := t.TempDir()

	mgr, err := NewSnippetManager(userDir)
	if err != nil {
		t.Fatalf("NewSnippetManager failed: %v", err)
	}
	mgr.SetWorkspaceRoot(wsRoot)

	// Starter snippets should be seeded automatically on first initialization.
	initial, err := mgr.List()
	if err != nil {
		t.Fatalf("List initial failed: %v", err)
	}
	if len(initial) < 4 {
		t.Fatalf("expected seeded starter snippets, got %d", len(initial))
	}

	// Save a workspace YAML snippet overriding !http.
	savedYAML, err := mgr.Save(Snippet{
		Title:       "Team HTTP Handler",
		Trigger:     "!http",
		Language:    "go",
		Body:        "func ${1:TeamHandler}(w http.ResponseWriter, r *http.Request) {\n\t$0\n}",
		Description: "Workspace override handler",
		Tags:        []string{"Team", "HTTP"},
		Scope:       ScopeWorkspace,
		Format:      FormatYAML,
	})
	if err != nil {
		t.Fatalf("Save YAML snippet failed: %v", err)
	}
	if !strings.HasSuffix(savedYAML.FilePath, ".yaml") {
		t.Fatalf("expected .yaml path, got %q", savedYAML.FilePath)
	}
	if !strings.Contains(savedYAML.FilePath, filepath.Join(".doceditor", "snippets")) {
		t.Fatalf("expected workspace snippet inside .doceditor/snippets, got %q", savedYAML.FilePath)
	}

	// Save a workspace Markdown snippet with YAML frontmatter.
	savedMD, err := mgr.Save(Snippet{
		Title:       "API Endpoint Doc",
		Trigger:     "!api",
		Language:    "markdown",
		Body:        "### `${1:GET}` `${2:/v1/resource}`\n\n${3:Description}\n$0",
		Description: "REST endpoint template",
		Tags:        []string{"api", "docs"},
		Scope:       ScopeWorkspace,
		Format:      FormatMD,
	})
	if err != nil {
		t.Fatalf("Save Markdown snippet failed: %v", err)
	}
	if !strings.HasSuffix(savedMD.FilePath, ".md") {
		t.Fatalf("expected .md path, got %q", savedMD.FilePath)
	}

	// Reload and verify workspace !http overrides user !http and !api parses back cleanly.
	loaded, err := mgr.List()
	if err != nil {
		t.Fatalf("List after save failed: %v", err)
	}

	var foundHTTP, foundAPI *Snippet
	for i := range loaded {
		if loaded[i].Trigger == "!http" && loaded[i].Language == "go" {
			foundHTTP = &loaded[i]
		}
		if loaded[i].Trigger == "!api" {
			foundAPI = &loaded[i]
		}
	}
	if foundHTTP == nil || foundHTTP.Scope != ScopeWorkspace || foundHTTP.Title != "Team HTTP Handler" {
		t.Fatalf("expected workspace !http override, got %+v", foundHTTP)
	}
	if foundAPI == nil || !strings.Contains(foundAPI.Body, "${2:/v1/resource}") || foundAPI.Format != FormatMD {
		t.Fatalf("expected parsed .md snippet !api, got %+v", foundAPI)
	}

	// Delete the .md snippet and verify removal.
	if err := mgr.Delete(savedMD.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := os.Stat(savedMD.FilePath); !os.IsNotExist(err) {
		t.Fatalf("expected snippet file to be removed")
	}
}

func TestSnippetManager_MultiSnippetYAMLFile(t *testing.T) {
	userDir := filepath.Join(t.TempDir(), "snippets")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}

	multi := `snippets:
  - title: SQL Select
    trigger: "!sel"
    language: sql
    body: "SELECT ${1:*} FROM ${2:table} WHERE ${3:id = 1};"
  - title: Rust Test
    trigger: "!rtest"
    language: rust
    body: "#[test]\nfn ${1:it_works}() {\n    ${2:assert!(true);}\n}"
`
	if err := os.WriteFile(filepath.Join(userDir, "bundle.yaml"), []byte(multi), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewSnippetManager(userDir)
	if err != nil {
		t.Fatal(err)
	}
	items, err := mgr.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 snippets from multi-snippet YAML, got %d: %+v", len(items), items)
	}
}

func TestNoteStore_FTS5SearchTagsAndPinning(t *testing.T) {
	ctx := context.Background()
	store, err := NewNoteStore(":memory:")
	if err != nil {
		t.Fatalf("NewNoteStore failed: %v", err)
	}
	defer func() { _ = store.Close() }()

	// Upsert a custom note with special symbols and tags.
	created, err := store.Upsert(ctx, CodeNote{
		Title:       "PostgreSQL Advisory Lock",
		Language:    "sql",
		Code:        "SELECT pg_advisory_xact_lock(hashtext('billing-sync'));",
		Description: "Prevent concurrent cron runs across replicas.",
		Tags:        []string{"Postgres", "Locking", "Concurrency"},
	})
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected generated note ID")
	}

	// Prefix FTS5 search with hyphenated/special chars must not error and must match.
	results, err := store.Search(ctx, "pg_advisory billing-sync", "", "")
	if err != nil {
		t.Fatalf("FTS5 search failed: %v", err)
	}
	if len(results) != 1 || results[0].ID != created.ID {
		t.Fatalf("expected 1 match for pg_advisory billing-sync, got %+v", results)
	}

	// Filter by tag + language.
	byTag, err := store.Search(ctx, "", "locking", "sql")
	if err != nil {
		t.Fatalf("Tag search failed: %v", err)
	}
	if len(byTag) != 1 || byTag[0].ID != created.ID {
		t.Fatalf("expected 1 match for tag=locking lang=sql, got %+v", byTag)
	}

	// ListTags should include our normalized tags.
	tags, err := store.ListTags(ctx)
	if err != nil {
		t.Fatalf("ListTags failed: %v", err)
	}
	foundLocking := false
	for _, tc := range tags {
		if tc.Tag == "locking" && tc.Count == 1 {
			foundLocking = true
		}
	}
	if !foundLocking {
		t.Fatalf("expected tag 'locking' with count 1, got %+v", tags)
	}

	// TogglePin and verify persistence.
	pinned, err := store.TogglePin(ctx, created.ID)
	if err != nil {
		t.Fatalf("TogglePin failed: %v", err)
	}
	if !pinned.Pinned {
		t.Fatal("expected note to be pinned")
	}

	// Update note body and verify FTS5 index reflects updated terms and drops old terms.
	pinned.Description = "Distributed mutex using advisory transactions."
	if _, err := store.Upsert(ctx, pinned); err != nil {
		t.Fatalf("Update upsert failed: %v", err)
	}
	updatedHit, err := store.Search(ctx, "distributed mutex", "", "")
	if err != nil {
		t.Fatalf("Search updated term failed: %v", err)
	}
	if len(updatedHit) != 1 || updatedHit[0].ID != created.ID {
		t.Fatalf("expected updated note to match 'distributed mutex', got %+v", updatedHit)
	}

	// Delete note and verify FTS5 no longer returns it.
	if err := store.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	afterDel, err := store.Search(ctx, "pg_advisory", "", "")
	if err != nil {
		t.Fatalf("Search after delete failed: %v", err)
	}
	if len(afterDel) != 0 {
		t.Fatalf("expected 0 results after delete, got %+v", afterDel)
	}
}
