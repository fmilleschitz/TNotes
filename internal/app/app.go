package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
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
	ctx             context.Context
	registry        *renderer.Registry
	exporter        *export.Service
	snippetMgr      *snippets.SnippetManager
	noteStore       *snippets.NoteStore
	gitRunner       *git.Runner
	reviewClient    *git.ReviewClient
	tokenStore      *git.TokenStore
	licenseStore    *license.Store
	updaterClient   *updater.Client
	appDataDir      string
	startupWarnings []string

	mu              sync.RWMutex
	workspaceRoot   string
	watcher         *workspaceWatcher
	hasDirtyTabs    bool
	teamCfgCached   bool
	teamCfgRoot     string
	teamCfgSnapshot workspace.TeamConfig
	treeCached      bool
	treeRoot        string
	treeSnapshot    []FileNode
}

// NewApp constructs a new App with the DocumentEngine registry, export pipeline,
// YAML/MD snippet manager, pure-Go SQLite FTS5 code-notes store, Git/Review clients,
// offline Ed25519 license store, and SHA-256 verified auto-updater.
func NewApp() *App {
	reg := renderer.NewDefaultRegistry()
	mdEngine, ok := reg.EngineForPath("document.md").(*renderer.MarkdownEngine)
	if !ok {
		mdEngine = renderer.NewMarkdownEngine()
		reg.Register(mdEngine, ".md", ".markdown", ".mdown", ".mkd", ".mdx")
	}
	expSvc := export.NewService(mdEngine)
	mdEngine.SetPDFExporter(func(ctx context.Context, source string, outputPath string) error {
		return expSvc.ExportPDF(ctx, source, outputPath, export.PDFOptions{
			IncludeTOC:  true,
			IncludeMath: true,
		})
	})

	dataDir := defaultAppDataDir()
	var warnings []string

	snipMgr, err := snippets.NewSnippetManager(filepath.Join(dataDir, "snippets"))
	if err != nil {
		msg := fmt.Sprintf("snippet manager initialization failed: %v", err)
		log.Println("WARNING:", msg)
		warnings = append(warnings, msg)
	}
	noteStore, err := snippets.NewNoteStore(filepath.Join(dataDir, "notes.db"))
	if err != nil {
		msg := fmt.Sprintf("code notes SQLite store initialization failed: %v", err)
		log.Println("WARNING:", msg)
		warnings = append(warnings, msg)
	}
	tokenStore := git.NewTokenStore(filepath.Join(dataDir, "review-tokens.json"))
	verifier, err := license.NewDefaultVerifier()
	if err != nil {
		msg := fmt.Sprintf("license verifier initialization failed: %v", err)
		log.Println("WARNING:", msg)
		warnings = append(warnings, msg)
	}
	licStore := license.NewStore(filepath.Join(dataDir, "license.tnotes-license"), verifier)

	return &App{
		registry:        reg,
		exporter:        expSvc,
		snippetMgr:      snipMgr,
		noteStore:       noteStore,
		gitRunner:       git.NewRunner(),
		reviewClient:    git.NewReviewClient(),
		tokenStore:      tokenStore,
		licenseStore:    licStore,
		updaterClient:   updater.NewClient(),
		appDataDir:      dataDir,
		startupWarnings: warnings,
	}
}

// GetStartupWarnings returns any non-fatal subsystem initialization warnings recorded at startup (GAP-01.4).
func (a *App) GetStartupWarnings() []string {
	out := make([]string, len(a.startupWarnings))
	copy(out, a.startupWarnings)
	return out
}

// SetHasDirtyTabs informs the backend whether any editor tabs have unsaved edits
// so the native window close handler can prompt before exiting (BUG-09.1).
func (a *App) SetHasDirtyTabs(dirty bool) {
	a.mu.Lock()
	a.hasDirtyTabs = dirty
	a.mu.Unlock()
}

// BeforeClose is wired to Wails OnBeforeClose and prevents accidental data loss
// when closing the desktop window with unsaved tabs (returns true to cancel close).
func (a *App) BeforeClose(ctx context.Context) bool {
	a.mu.RLock()
	dirty := a.hasDirtyTabs
	a.mu.RUnlock()
	if !dirty {
		return false
	}
	choice, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         "Unsaved Changes",
		Message:       "You have unsaved changes in one or more open tabs. Exit TNotes and discard unsaved edits?",
		Buttons:       []string{"Discard & Quit", "Cancel"},
		DefaultButton: "Cancel",
		CancelButton:  "Cancel",
	})
	if err != nil {
		return false
	}
	return choice != "Discard & Quit"
}

// OpenExternalURL opens an http://, https://, or mailto: link in the system browser (BUG-11.2).
func (a *App) OpenExternalURL(rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" {
		return fmt.Errorf("invalid external URL %q", rawURL)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Host == "" {
			return fmt.Errorf("external URL %q missing host", rawURL)
		}
	case "mailto":
		if u.Opaque == "" && u.Path == "" {
			return fmt.Errorf("mailto URL %q missing address", rawURL)
		}
	default:
		return fmt.Errorf("blocked unsafe URL scheme %q", u.Scheme)
	}
	if a.ctx == nil {
		return errors.New("application context not initialized")
	}
	runtime.BrowserOpenURL(a.ctx, trimmed)
	return nil
}

// WorkspaceAssetHandler serves safe static image assets inside the active workspace
// under `/workspace-asset/<relPath>` for live Markdown preview rendering (BUG-11.1).
func (a *App) WorkspaceAssetHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "/workspace-asset/"
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		relPath := strings.TrimPrefix(r.URL.Path, prefix)
		ext := strings.ToLower(filepath.Ext(relPath))
		if !isAllowedPreviewAssetExt(ext) {
			http.Error(w, "unsupported asset type", http.StatusForbidden)
			return
		}

		a.mu.RLock()
		root := a.workspaceRoot
		a.mu.RUnlock()
		if root == "" {
			http.NotFound(w, r)
			return
		}
		target, err := resolveWorkspacePath(root, relPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		info, err := os.Stat(target)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		if ext == ".svg" {
			// Sandbox SVGs so embedded scripts cannot execute in the WebView.
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		}
		http.ServeFile(w, r, target)
	})
}

func isAllowedPreviewAssetExt(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".bmp", ".avif":
		return true
	default:
		return false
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

	// 1. Prefer the user's last opened workspace from settings.json (BUG-03).
	if cfg := a.loadSettings(); cfg.LastWorkspaceRoot != "" {
		if info, err := os.Stat(cfg.LastWorkspaceRoot); err == nil && info.IsDir() && !isUnsafeDefaultWorkspaceDir(cfg.LastWorkspaceRoot) {
			if _, err := a.OpenWorkspace(cfg.LastWorkspaceRoot); err == nil {
				return
			}
		}
	}

	// 2. Otherwise open cwd only if it is a safe user directory (never Program Files / install dir).
	if cwd, err := os.Getwd(); err == nil && cwd != "" && !isUnsafeDefaultWorkspaceDir(cwd) {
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

func (a *App) workspaceRootPath() string {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	return root
}

func (a *App) invalidateTreeCache() {
	a.mu.Lock()
	a.treeCached = false
	a.treeRoot = ""
	a.treeSnapshot = nil
	a.mu.Unlock()
}

// GetWorkspace returns the active workspace metadata and file tree (reusing the cached scan when fresh).
func (a *App) GetWorkspace() (WorkspaceInfo, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	if root != "" && a.treeCached && a.treeRoot == root {
		files := a.treeSnapshot
		a.mu.RUnlock()
		return WorkspaceInfo{Root: root, Name: filepath.Base(root), Files: files}, nil
	}
	a.mu.RUnlock()

	if root == "" {
		return WorkspaceInfo{Files: []FileNode{}}, nil
	}
	files, err := scanDirectory(root, root, 0)
	if err != nil {
		return WorkspaceInfo{}, err
	}
	a.mu.Lock()
	if a.workspaceRoot == root {
		a.treeSnapshot = files
		a.treeRoot = root
		a.treeCached = true
	}
	a.mu.Unlock()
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
			a.invalidateTreeCache()
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, EventWorkspaceTreeChanged)
			}
		},
		func(evt FileChangeEvent) {
			// Invalidate cached team config / snippets only when `.doceditor/` changes (OPT-04.2).
			if evt.Path == ".doceditor" || strings.HasPrefix(evt.Path, ".doceditor/") {
				a.invalidateTeamConfigCache()
				if strings.HasPrefix(evt.Path, ".doceditor/snippets/") && a.snippetMgr != nil {
					a.snippetMgr.Invalidate()
				}
			}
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
	a.teamCfgCached = false
	a.teamCfgRoot = ""
	a.treeSnapshot = files
	a.treeRoot = absRoot
	a.treeCached = true
	a.mu.Unlock()

	if a.snippetMgr != nil {
		a.snippetMgr.SetWorkspaceRoot(absRoot)
	}
	a.saveLastWorkspace(absRoot)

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
	root := a.workspaceRootPath()
	if root == "" {
		return []FileNode{}, nil
	}
	files, err := scanDirectory(root, root, 0)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	if a.workspaceRoot == root {
		a.treeSnapshot = files
		a.treeRoot = root
		a.treeCached = true
	}
	a.mu.Unlock()
	return files, nil
}

// ReadFile reads a UTF-8 text file inside the active workspace.
func (a *App) ReadFile(relPath string) (FileContent, error) {
	root := a.workspaceRootPath()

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

func (a *App) invalidateTeamConfigCache() {
	a.mu.Lock()
	a.teamCfgCached = false
	a.teamCfgRoot = ""
	a.mu.Unlock()
}

func (a *App) loadTeamConfigCached(root string) (workspace.TeamConfig, error) {
	if strings.TrimSpace(root) == "" {
		return workspace.DefaultTeamConfig(""), nil
	}
	a.mu.RLock()
	if a.teamCfgCached && a.teamCfgRoot == root {
		snap := a.teamCfgSnapshot
		a.mu.RUnlock()
		return snap, nil
	}
	a.mu.RUnlock()

	cfg, err := workspace.LoadTeamConfig(root)
	if err != nil {
		return cfg, err
	}
	a.mu.Lock()
	if a.workspaceRoot == root {
		a.teamCfgSnapshot = cfg
		a.teamCfgRoot = root
		a.teamCfgCached = true
	}
	a.mu.Unlock()
	return cfg, nil
}

// SaveFile writes content to an existing or new file inside the active workspace and returns
// the persisted FileContent (including applied team formatting) so callers avoid a second ReadFile RPC (OPT-04.2).
func (a *App) SaveFile(relPath string, content string) (FileContent, error) {
	root := a.workspaceRootPath()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return FileContent{}, err
	}
	if cfg, err := a.loadTeamConfigCached(root); err == nil && cfg.Initialized {
		content = workspace.ApplyFormattingRules(content, cfg.Formatting)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return FileContent{}, fmt.Errorf("ensure parent dir for %q: %w", relPath, err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		return FileContent{}, fmt.Errorf("write %q: %w", relPath, err)
	}

	normalizedRel, _ := toSlashRel(root, target)
	if normalizedRel == ".doceditor/config.yaml" || strings.HasPrefix(normalizedRel, ".doceditor/") {
		a.invalidateTeamConfigCache()
		if strings.HasPrefix(normalizedRel, ".doceditor/snippets/") && a.snippetMgr != nil {
			a.snippetMgr.Invalidate()
		}
	}

	var modAt int64
	if stat, sErr := os.Stat(target); sErr == nil {
		modAt = stat.ModTime().UnixMilli()
	}
	return FileContent{
		Path:       normalizedRel,
		Name:       filepath.Base(target),
		Content:    content,
		ModifiedAt: modAt,
	}, nil
}

// CreateFile creates a new empty file (and missing parent directories) inside the active workspace.
func (a *App) CreateFile(relPath string) (FileNode, error) {
	root := a.workspaceRootPath()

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
	a.invalidateTreeCache()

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
	root := a.workspaceRootPath()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return FileNode{}, err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return FileNode{}, fmt.Errorf("create directory %q: %w", relPath, err)
	}
	a.invalidateTreeCache()

	normalizedRel, _ := toSlashRel(root, target)
	return FileNode{
		Name:     filepath.Base(target),
		Path:     normalizedRel,
		IsDir:    true,
		Children: []FileNode{},
	}, nil
}

// RenamePath renames or moves a file or directory within the active workspace without clobbering existing targets (BUG-09.3).
func (a *App) RenamePath(oldRelPath string, newRelPath string) error {
	root := a.workspaceRootPath()

	src, err := resolveWorkspacePath(root, oldRelPath)
	if err != nil {
		return err
	}
	dst, err := resolveWorkspacePath(root, newRelPath)
	if err != nil {
		return err
	}
	srcInfo, err := os.Lstat(src)
	if err != nil {
		return fmt.Errorf("source %q not found: %w", oldRelPath, err)
	}
	if dstInfo, err := os.Lstat(dst); err == nil {
		// Allow case-only rename on case-insensitive filesystems, but refuse overwriting a distinct file.
		if !os.SameFile(srcInfo, dstInfo) {
			return fmt.Errorf("destination %q already exists", newRelPath)
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("prepare destination dir: %w", err)
	}
	if err := os.Rename(src, dst); err != nil {
		return fmt.Errorf("rename %q to %q: %w", oldRelPath, newRelPath, err)
	}
	a.invalidateTreeCache()
	return nil
}

// DeletePath removes a file or directory inside the active workspace.
func (a *App) DeletePath(relPath string) error {
	root := a.workspaceRootPath()

	target, err := resolveWorkspacePath(root, relPath)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("delete %q: %w", relPath, err)
	}
	a.invalidateTreeCache()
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
