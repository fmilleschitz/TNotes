package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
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
}

func TestAppWorkspaceFileOperations(t *testing.T) {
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

	if err := application.SaveFile("docs/intro.md", "# Hello TNotes\n"); err != nil {
		t.Fatalf("SaveFile failed: %v", err)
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
	application := NewApp()
	htmlOut, err := application.RenderMarkdown("# Heading\n\n$a^2 + b^2 = c^2$")
	if err != nil {
		t.Fatalf("RenderMarkdown failed: %v", err)
	}
	if htmlOut == "" {
		t.Fatal("expected non-empty HTML output")
	}
}
