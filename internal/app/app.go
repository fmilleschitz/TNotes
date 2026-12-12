package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fmilleschitz/TNotes/internal/export"
	"github.com/fmilleschitz/TNotes/internal/git"
	"github.com/fmilleschitz/TNotes/internal/license"
	"github.com/fmilleschitz/TNotes/internal/renderer"
	"github.com/fmilleschitz/TNotes/internal/snippets"
	"github.com/fmilleschitz/TNotes/internal/updater"
	"github.com/fmilleschitz/TNotes/internal/workspace"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	EventWorkspaceTreeChanged = "workspace:tree-changed"
	EventWorkspaceFileChanged = "workspace:file-changed"
)

// App exposes TNotes backend capabilities to the Svelte frontend via Wails bindings.
type App struct {
	ctx           context.Context
	registry      *renderer.Registry
	exporter      *export.Service
	snippetMgr    *snippets.SnippetManager
	noteStore     *snippets.NoteStore
	gitRunner     *git.Runner
	reviewClient  *git.ReviewClient
	tokenStore    *git.TokenStore
	licenseStore  *license.Store
	updaterClient *updater.Client
	appDataDir    string

	mu            sync.RWMutex
	workspaceRoot string
	watcher       *workspaceWatcher
}

// NewApp constructs a new App with the DocumentEngine registry, export pipeline,
// YAML/MD snippet manager, pure-Go SQLite FTS5 code-notes store, Git/Review clients,
// offline Ed25519 license store, and SHA-256 verified auto-updater.
func NewApp() *App {
	mdEngine := renderer.NewMarkdownEngine()
	expSvc := export.NewService(mdEngine)
	mdEngine.SetPDFExporter(func(ctx context.Context, source string, outputPath string) error {
		return expSvc.ExportPDF(ctx, source, outputPath, export.PDFOptions{
			IncludeTOC:  true,
			IncludeMath: true,
		})
	})

	reg := renderer.NewRegistry(mdEngine)
	reg.Register(mdEngine, ".md", ".markdown", ".mdown", ".mkd", ".mdx")

	dataDir := defaultAppDataDir()
	snipMgr, _ := snippets.NewSnippetManager(filepath.Join(dataDir, "snippets"))
	noteStore, _ := snippets.NewNoteStore(filepath.Join(dataDir, "notes.db"))
	tokenStore := git.NewTokenStore(filepath.Join(dataDir, "review-tokens.json"))
	verifier, _ := license.NewDefaultVerifier()
	licStore := license.NewStore(filepath.Join(dataDir, "license.tnotes-license"), verifier)

	return &App{
		registry:      reg,
		exporter:      expSvc,
		snippetMgr:    snipMgr,
		noteStore:     noteStore,
		gitRunner:     git.NewRunner(),
		reviewClient:  git.NewReviewClient(),
		tokenStore:    tokenStore,
		licenseStore:  licStore,
		updaterClient: updater.NewClient(),
		appDataDir:    dataDir,
	}
}

func defaultAppDataDir() string {
	if base, err := os.UserConfigDir(); err == nil && base != "" {
		return filepath.Join(base, "TNotes")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".tnotes")
	}
	return filepath.Join(os.TempDir(), "TNotes")
}

// Startup is called by Wails when the application starts.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	// Default to the current working directory so the user immediately sees files on launch.
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		_, _ = a.OpenWorkspace(cwd)
	}
}

// Shutdown is called by Wails when the application exits.
func (a *App) Shutdown(_ context.Context) {
	a.mu.Lock()
	watcher := a.watcher
	a.watcher = nil
	a.mu.Unlock()

	if watcher != nil {
		_ = watcher.Close()
	}
	if a.noteStore != nil {
		_ = a.noteStore.Close()
	}
}

// GetWorkspace returns the active workspace metadata and file tree.
func (a *App) GetWorkspace() (WorkspaceInfo, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	if root == "" {
		return WorkspaceInfo{Files: []FileNode{}}, nil
	}
	files, err := scanDirectory(root, root, 0)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	return WorkspaceInfo{
		Root:  root,
		Name:  filepath.Base(root),
		Files: files,
	}, nil
}

// OpenWorkspaceDialog opens a native OS directory picker and switches the active workspace.
func (a *App) OpenWorkspaceDialog() (WorkspaceInfo, error) {
	if a.ctx == nil {
		return WorkspaceInfo{}, errors.New("application context not initialized")
	}

	a.mu.RLock()
	defaultDir := a.workspaceRoot
	a.mu.RUnlock()

	selected, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Open Workspace Folder",
		DefaultDirectory: defaultDir,
	})
	if err != nil {
		return WorkspaceInfo{}, fmt.Errorf("open directory dialog: %w", err)
	}
	if strings.TrimSpace(selected) == "" {
		return a.GetWorkspace()
	}
	return a.OpenWorkspace(selected)
}

// OpenWorkspace sets dirPath as the active workspace root, scans its file tree,
// and attaches a recursive fsnotify watcher.
func (a *App) OpenWorkspace(dirPath string) (WorkspaceInfo, error) {
	absRoot, err := filepath.Abs(strings.TrimSpace(dirPath))
	if err != nil {
		return WorkspaceInfo{}, fmt.Errorf("resolve workspace path: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return WorkspaceInfo{}, fmt.Errorf("stat workspace %q: %w", absRoot, err)
	}
	if !info.IsDir() {
		return WorkspaceInfo{}, fmt.Errorf("workspace path %q is not a directory", absRoot)
	}

	files, err := scanDirectory(absRoot, absRoot, 0)
	if err != nil {
		return WorkspaceInfo{}, err
	}

	watcher, err := newWorkspaceWatcher(
		absRoot,
		func() {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, EventWorkspaceTreeChanged)
			}
		},
		func(evt FileChangeEvent) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, EventWorkspaceFileChanged, evt)
			}
		},
	)
	if err != nil {
		return WorkspaceInfo{}, fmt.Errorf("start file watcher: %w", err)
	}

	a.mu.Lock()
	oldWatcher := a.watcher
	a.workspaceRoot = absRoot
	a.watcher = watcher
	a.mu.Unlock()

	if a.snippetMgr != nil {
		a.snippetMgr.SetWorkspaceRoot(absRoot)
	}

	if oldWatcher != nil {
		_ = oldWatcher.Close()
	}

	return WorkspaceInfo{
		Root:  absRoot,
		Name:  filepath.Base(absRoot),
		Files: files,
	}, nil
}

// GetFileTree rescans and returns the file tree of the active workspace.
func (a *App) GetFileTree() ([]FileNode, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	if root == "" {
		return []FileNode{}, nil
	}
	return scanDirectory(root, root, 0)
}

// ReadFile reads a UTF-8 text file inside the active workspace.
func (a *App) ReadFile(relPath string) (FileContent, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return FileContent{}, err
	}

	stat, err := os.Stat(target)
	if err != nil {
		return FileContent{}, fmt.Errorf("stat %q: %w", relPath, err)
	}
	if stat.IsDir() {
		return FileContent{}, fmt.Errorf("%q is a directory", relPath)
	}

	data, err := os.ReadFile(target)
	if err != nil {
		return FileContent{}, fmt.Errorf("read %q: %w", relPath, err)
	}

	normalizedRel, _ := toSlashRel(root, target)
	return FileContent{
		Path:       normalizedRel,
		Name:       filepath.Base(target),
		Content:    string(data),
		ModifiedAt: stat.ModTime().UnixMilli(),
	}, nil
}

// SaveFile writes content to an existing or new file inside the active workspace.
// When `.doceditor/config.yaml` is initialized, team formatting rules are applied cleanly.
func (a *App) SaveFile(relPath string, content string) error {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return err
	}
	if cfg, err := workspace.LoadTeamConfig(root); err == nil && cfg.Initialized {
		content = workspace.ApplyFormattingRules(content, cfg.Formatting)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("ensure parent dir for %q: %w", relPath, err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %q: %w", relPath, err)
	}
	return nil
}

// CreateFile creates a new empty file (and missing parent directories) inside the active workspace.
func (a *App) CreateFile(relPath string) (FileNode, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return FileNode{}, err
	}
	if _, err := os.Stat(target); err == nil {
		return FileNode{}, fmt.Errorf("path %q already exists", relPath)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return FileNode{}, fmt.Errorf("create parent directories: %w", err)
	}
	if err := os.WriteFile(target, []byte(""), 0o644); err != nil {
		return FileNode{}, fmt.Errorf("create file %q: %w", relPath, err)
	}

	normalizedRel, _ := toSlashRel(root, target)
	return FileNode{
		Name:      filepath.Base(target),
		Path:      normalizedRel,
		IsDir:     false,
		Extension: strings.ToLower(filepath.Ext(target)),
	}, nil
}

// CreateDirectory creates a new directory inside the active workspace.
func (a *App) CreateDirectory(relPath string) (FileNode, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return FileNode{}, err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return FileNode{}, fmt.Errorf("create directory %q: %w", relPath, err)
	}

	normalizedRel, _ := toSlashRel(root, target)
	return FileNode{
		Name:     filepath.Base(target),
		Path:     normalizedRel,
		IsDir:    true,
		Children: []FileNode{},
	}, nil
}

// RenamePath renames or moves a file or directory within the active workspace.
func (a *App) RenamePath(oldRelPath string, newRelPath string) error {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	src, err := resolveWorkspacePath(root, oldRelPath)
	if err != nil {
		return err
	}
	dst, err := resolveWorkspacePath(root, newRelPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("prepare destination dir: %w", err)
	}
	if err := os.Rename(src, dst); err != nil {
		return fmt.Errorf("rename %q to %q: %w", oldRelPath, newRelPath, err)
	}
	return nil
}

// DeletePath removes a file or directory inside the active workspace.
func (a *App) DeletePath(relPath string) error {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("delete %q: %w", relPath, err)
	}
	return nil
}

// RenderMarkdown renders Markdown text into preview HTML with data-line attributes via Goldmark.
func (a *App) RenderMarkdown(text string) (string, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.registry.RenderHTML(ctx, "document.md", text)
}

// RenderDocument renders source text using the DocumentEngine registered for filePath's extension.
func (a *App) RenderDocument(filePath string, text string) (string, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.registry.RenderHTML(ctx, filePath, text)
}
