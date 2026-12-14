package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fmilleschitz/TNotes/internal/license"
	"github.com/fmilleschitz/TNotes/internal/snippets"
)

func TestResolveWorkspacePath_Security(t *testing.T) {
	root := t.TempDir()

	valid := []string{"README.md", "docs/guide.md", "./notes/sub/a.md"}
	for _, p := range valid {
		if _, err := resolveWorkspacePath(root, p); err != nil {
			t.Errorf("expected %q to be valid, got error: %v", p, err)
		}
	}

	invalid := []string{"", ".", "..", "../secret.txt", "docs/../../outside.md", "/etc/passwd"}
	for _, p := range invalid {
		if _, err := resolveWorkspacePath(root, p); err == nil {
			t.Errorf("expected %q to be rejected, but succeeded", p)
		}
	}

	// SEC-04: Symlink pointing outside workspace must be rejected!
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlinkFile := filepath.Join(root, "escape-link.md")
	if err := os.Symlink(outsideFile, symlinkFile); err == nil {
		if _, err := resolveWorkspacePath(root, "escape-link.md"); err == nil {
			t.Errorf("expected file symlink escaping workspace to be rejected")
		}
	}
	symlinkDir := filepath.Join(root, "escape-dir")
	if err := os.Symlink(outsideDir, symlinkDir); err == nil {
		if _, err := resolveWorkspacePath(root, "escape-dir/new.md"); err == nil {
			t.Errorf("expected directory symlink escaping workspace to be rejected for new file")
		}
	}
}

func TestAppWorkspaceFileOperations(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	// Create an ignored directory (.git) and a visible config directory (.doceditor).
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".doceditor"), 0o755); err != nil {
		t.Fatal(err)
	}

	application := NewApp()
	defer application.Shutdown(context.Background())

	ws, err := application.OpenWorkspace(root)
	if err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}
	if ws.Root != root {
		t.Fatalf("expected root %q, got %q", root, ws.Root)
	}

	// Ensure .git is ignored while .doceditor is visible.
	for _, node := range ws.Files {
		if node.Name == ".git" {
			t.Fatalf(".git directory must be excluded from file tree")
		}
	}
	if len(ws.Files) != 1 || ws.Files[0].Name != ".doceditor" {
		t.Fatalf("expected only .doceditor in tree, got: %+v", ws.Files)
	}

	// Create, save, read, rename, delete lifecycle.
	created, err := application.CreateFile("docs/intro.md")
	if err != nil {
		t.Fatalf("CreateFile failed: %v", err)
	}
	if created.Path != "docs/intro.md" || created.Extension != ".md" {
		t.Fatalf("unexpected created FileNode: %+v", created)
	}

	savedFile, err := application.SaveFile("docs/intro.md", "# Hello TNotes\n")
	if err != nil {
		t.Fatalf("SaveFile failed: %v", err)
	}
	if savedFile.Content != "# Hello TNotes\n" || savedFile.Path != "docs/intro.md" {
		t.Fatalf("unexpected SaveFile return: %+v", savedFile)
	}

	content, err := application.ReadFile("docs/intro.md")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if content.Content != "# Hello TNotes\n" {
		t.Fatalf("unexpected content: %q", content.Content)
	}

	if err := application.RenamePath("docs/intro.md", "docs/overview.md"); err != nil {
		t.Fatalf("RenamePath failed: %v", err)
	}
	// BUG-09.3: Renaming onto an existing distinct file must fail instead of silently clobbering it.
	if _, err := application.CreateFile("docs/other.md"); err != nil {
		t.Fatalf("CreateFile other.md failed: %v", err)
	}
	if err := application.RenamePath("docs/other.md", "docs/overview.md"); err == nil {
		t.Fatalf("expected RenamePath to reject clobbering existing destination")
	}
	if err := application.DeletePath("docs/other.md"); err != nil {
		t.Fatalf("cleanup other.md failed: %v", err)
	}
	if _, err := application.ReadFile("docs/overview.md"); err != nil {
		t.Fatalf("ReadFile after rename failed: %v", err)
	}

	if err := application.DeletePath("docs/overview.md"); err != nil {
		t.Fatalf("DeletePath failed: %v", err)
	}
	if _, err := application.ReadFile("docs/overview.md"); err == nil {
		t.Fatalf("expected deleted file to fail ReadFile")
	}
}

func TestWorkspaceWatcher_DetectsChanges(t *testing.T) {
	root := t.TempDir()

	treeCh := make(chan struct{}, 4)
	fileCh := make(chan FileChangeEvent, 4)

	ww, err := newWorkspaceWatcher(
		root,
		func() {
			select {
			case treeCh <- struct{}{}:
			default:
			}
		},
		func(evt FileChangeEvent) {
			select {
			case fileCh <- evt:
			default:
			}
		},
	)
	if err != nil {
		t.Fatalf("newWorkspaceWatcher failed: %v", err)
	}
	defer func() { _ = ww.Close() }()

	testFile := filepath.Join(root, "note.md")
	if err := os.WriteFile(testFile, []byte("# Watch test\n"), 0o644); err != nil {
		t.Fatalf("write test file failed: %v", err)
	}

	select {
	case <-treeCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for workspace tree change notification")
	}

	select {
	case evt := <-fileCh:
		if evt.Path != "note.md" {
			t.Fatalf("expected file event for note.md, got %+v", evt)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for workspace file change notification")
	}
}

func TestAppRenderMarkdown(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	application := NewApp()
	defer application.Shutdown(context.Background())
	htmlOut, err := application.RenderMarkdown("# Heading\n\n$a^2 + b^2 = c^2$")
	if err != nil {
		t.Fatalf("RenderMarkdown failed: %v", err)
	}
	if htmlOut == "" {
		t.Fatal("expected non-empty HTML output")
	}
}

func TestAppMilestone2_SnippetsNotesAndHTMLExport(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()

	application := NewApp()
	defer application.Shutdown(context.Background())

	if _, err := application.OpenWorkspace(root); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}

	// Snippets
	saved, err := application.SaveSnippet(snippets.Snippet{
		Title:    "Go Err Check",
		Trigger:  "!err",
		Language: "go",
		Body:     "if err != nil {\n\treturn ${1:err}\n}",
		Scope:    snippets.ScopeWorkspace,
		Format:   snippets.FormatYAML,
	})
	if err != nil {
		t.Fatalf("SaveSnippet failed: %v", err)
	}
	allSnippets, err := application.ListSnippets()
	if err != nil || len(allSnippets) == 0 {
		t.Fatalf("ListSnippets failed: %v (len=%d)", err, len(allSnippets))
	}
	if err := application.DeleteSnippet(saved.ID); err != nil {
		t.Fatalf("DeleteSnippet failed: %v", err)
	}

	// Code Notes FTS5
	note, err := application.SaveCodeNote(snippets.CodeNote{
		Title:    "Wails Windows Pure Go Build",
		Language: "bash",
		Code:     "wails build -clean -platform windows/amd64",
		Tags:     []string{"wails", "windows"},
	})
	if err != nil {
		t.Fatalf("SaveCodeNote failed: %v", err)
	}
	hits, err := application.SearchCodeNotes("windows", "wails", "")
	if err != nil || len(hits) != 1 || hits[0].ID != note.ID {
		t.Fatalf("SearchCodeNotes failed: err=%v hits=%+v", err, hits)
	}

	// Standalone HTML Export
	outHTML := filepath.Join(root, "out.html")
	if err := application.exportHTMLToPath(outHTML, "# Doc\n\n$x^2$", HTMLExportOptions{
		IncludeMath: true,
		IncludeTOC:  true,
		Theme:       "light",
	}); err != nil {
		t.Fatalf("exportHTMLToPath failed: %v", err)
	}
	if _, err := os.Stat(outHTML); err != nil {
		t.Fatalf("expected exported HTML file at %q: %v", outHTML, err)
	}
}

func TestAppMilestone3_TeamWorkspaceAndFormattingOnSave(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()

	application := NewApp()
	defer application.Shutdown(context.Background())

	if _, err := application.OpenWorkspace(root); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}

	cfg, err := application.InitTeamWorkspace("Docs Team")
	if err != nil {
		t.Fatalf("InitTeamWorkspace failed: %v", err)
	}
	if !cfg.Initialized || cfg.Name != "Docs Team" {
		t.Fatalf("unexpected team config: %+v", cfg)
	}

	// SaveFile should apply TrimTrailingWhitespace & InsertFinalNewline when .doceditor is active.
	savedClean, err := application.SaveFile("clean.md", "# Hello   \nWorld\t")
	if err != nil {
		t.Fatalf("SaveFile failed: %v", err)
	}
	if savedClean.Content != "# Hello\nWorld\n" {
		t.Fatalf("expected formatted SaveFile content, got %q", savedClean.Content)
	}
	readBack, err := application.ReadFile("clean.md")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if readBack.Content != "# Hello\nWorld\n" {
		t.Fatalf("expected formatted file content, got %q", readBack.Content)
	}

	// ExportHTML should automatically embed `.doceditor/templates/team-print.css`.
	outHTML := filepath.Join(root, "team.html")
	if err := application.exportHTMLToPath(outHTML, "# Team Doc", HTMLExportOptions{Theme: "light"}); err != nil {
		t.Fatalf("exportHTMLToPath failed: %v", err)
	}
	htmlBytes, err := os.ReadFile(outHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(htmlBytes), "Shared TNotes Export & Print CSS") {
		t.Fatalf("expected team custom CSS to be embedded in HTML export")
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func TestAppMilestone4_OfflineLicenseAndVersion(t *testing.T) {
	pub, priv, err := license.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("TNOTES_LICENSE_PUBLIC_KEY", license.EncodePublicKey(pub))

	application := NewApp()
	defer application.Shutdown(context.Background())

	ver := application.GetAppVersion()
	if ver.Version == "" || ver.Platform == "" {
		t.Fatalf("unexpected app version info: %+v", ver)
	}

	if st := application.GetLicenseStatus(); st.Mode != license.ModeCommunity {
		t.Fatalf("expected community mode before license install, got %+v", st)
	}

	signed, err := license.Sign(priv, license.License{
		ID:           "lic-app-test",
		Organization: "Enterprise Test GmbH",
		SeatEmail:    "user@enterprise.test",
		Seats:        50,
		Features:     []string{license.FeatureTeamWorkspaces, license.FeatureReviewWorkflows},
		IssuedAt:     time.Now().UTC(),
		ExpiresAt:    time.Now().UTC().AddDate(1, 0, 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	installed, err := application.InstallLicenseText(string(signed))
	if err != nil || !installed.Valid || installed.Mode != license.ModeEnterprise {
		t.Fatalf("InstallLicenseText failed: err=%v status=%+v", err, installed)
	}

	if st := application.GetLicenseStatus(); !st.Valid || st.License.Organization != "Enterprise Test GmbH" {
		t.Fatalf("GetLicenseStatus mismatch after install: %+v", st)
	}

	removed, err := application.RemoveLicense()
	if err != nil || removed.Mode != license.ModeCommunity {
		t.Fatalf("RemoveLicense failed: err=%v status=%+v", err, removed)
	}
}

func TestAppAppearanceSettingsPersistence(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ws := t.TempDir()

	application := NewApp()
	defer application.Shutdown(context.Background())

	def := application.GetAppearanceSettings()
	if def.ThemeID != "midnight" || def.EditorFont != "jetbrains-mono" || def.EditorFontSize != 14 {
		t.Fatalf("unexpected default appearance: %+v", def)
	}

	if _, err := application.OpenWorkspace(ws); err != nil {
		t.Fatalf("OpenWorkspace failed: %v", err)
	}

	saved, err := application.SaveAppearanceSettings(AppearanceSettings{
		ThemeID:          "catppuccin-mocha",
		EditorFont:       "fira-code",
		PreviewFont:      "source-serif",
		EditorFontSize:   16,
		EditorLineHeight: 1.85,
		FontLigatures:    false,
	})
	if err != nil {
		t.Fatalf("SaveAppearanceSettings failed: %v", err)
	}
	if saved.ThemeID != "catppuccin-mocha" || saved.EditorFont != "fira-code" || saved.EditorLineHeight != 1.9 {
		t.Fatalf("unexpected saved appearance: %+v", saved)
	}

	// Re-read in a fresh App instance pointing to the same config dir.
	reloadedApp := NewApp()
	defer reloadedApp.Shutdown(context.Background())
	reloaded := reloadedApp.GetAppearanceSettings()
	if reloaded != saved {
		t.Fatalf("expected persisted appearance %+v, got %+v", saved, reloaded)
	}
}
