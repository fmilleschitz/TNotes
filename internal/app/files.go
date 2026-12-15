package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxTreeDepth = 16

// FileNode represents a file or directory inside the open workspace.
type FileNode struct {
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	IsDir     bool       `json:"isDir"`
	Extension string     `json:"extension,omitempty"`
	Children  []FileNode `json:"children,omitempty"`
}

// FileContent holds the text content and metadata of an open file.
type FileContent struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	ModifiedAt int64  `json:"modifiedAt"`
}

// WorkspaceInfo describes the currently open workspace root and its file tree.
type WorkspaceInfo struct {
	Root  string     `json:"root"`
	Name  string     `json:"name"`
	Files []FileNode `json:"files"`
}

var ignoredDirNames = map[string]bool{
	".git":         true,
	"node_modules": true,
	"dist":         true,
	".svelte-kit":  true,
	".next":        true,
	"target":       true,
	"build":        true,
	"vendor":       true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	".cache":       true,
	"out":          true,
	"coverage":     true,
	".gradle":      true,
	"bin":          true,
	"obj":          true,
	".idea":        true,
	".vs":          true,
}

func isIgnoredDir(name string) bool {
	return ignoredDirNames[name]
}

// resolveWorkspacePath safely resolves a workspace-relative path and rejects
// any attempt to escape workspaceRoot via "..", absolute paths, or symlinks (SEC-04).
func resolveWorkspacePath(workspaceRoot, relPath string) (string, error) {
	if workspaceRoot == "" {
		return "", errors.New("no workspace is open")
	}
	raw := strings.TrimSpace(relPath)
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", errors.New("empty relative path")
	}
	cleaned := filepath.Clean(filepath.FromSlash(raw))
	if cleaned == "." || cleaned == "" {
		return "", errors.New("empty relative path")
	}
	if filepath.IsAbs(cleaned) || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) || (len(raw) >= 2 && raw[1] == ':') {
		return "", fmt.Errorf("path %q must be relative to workspace", relPath)
	}

	absRoot, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	target := filepath.Join(absRoot, cleaned)
	rel, err := filepath.Rel(absRoot, target)
	if err != nil {
		return "", fmt.Errorf("compute relative path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes workspace root", relPath)
	}

	// Enforce symlink containment against the realpath of workspaceRoot (SEC-04).
	evalRoot := absRoot
	if resolved, rErr := filepath.EvalSymlinks(absRoot); rErr == nil {
		evalRoot = resolved
	}
	if err := ensureSymlinkContainment(absRoot, evalRoot, target, relPath); err != nil {
		return "", err
	}

	return target, nil
}

// ensureSymlinkContainment verifies that neither target nor any existing ancestor along its
// path inside absRoot resolves via symlink to a location outside evalRoot.
func ensureSymlinkContainment(absRoot, evalRoot, target, displayPath string) error {
	// First check if target itself exists (including dangling symlinks via Lstat).
	if info, err := os.Lstat(target); err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			resolved, rErr := filepath.EvalSymlinks(target)
			if rErr != nil {
				// Dangling symlink: reject to prevent writing/reading outside workspace via link target.
				return fmt.Errorf("path %q is a broken symlink", displayPath)
			}
			if !isWithinDir(evalRoot, resolved) {
				return fmt.Errorf("symlink %q escapes workspace root", displayPath)
			}
			return nil
		}
		resolved, rErr := filepath.EvalSymlinks(target)
		if rErr != nil {
			return fmt.Errorf("resolve path %q: %w", displayPath, rErr)
		}
		if !isWithinDir(evalRoot, resolved) {
			return fmt.Errorf("path %q resolves outside workspace root", displayPath)
		}
		return nil
	}

	// Target does not exist yet (e.g., CreateFile / SaveFile / CreateDirectory):
	// walk up to the deepest existing ancestor inside absRoot and verify it stays in evalRoot.
	for cur := filepath.Dir(target); cur != absRoot && cur != filepath.Dir(cur); cur = filepath.Dir(cur) {
		if _, err := os.Lstat(cur); err == nil {
			resolved, rErr := filepath.EvalSymlinks(cur)
			if rErr != nil {
				return fmt.Errorf("ancestor of %q is an unresolvable symlink", displayPath)
			}
			if !isWithinDir(evalRoot, resolved) {
				return fmt.Errorf("ancestor symlink of %q escapes workspace root", displayPath)
			}
			return nil
		}
	}
	return nil
}

func isWithinDir(base, candidate string) bool {
	rel, err := filepath.Rel(base, candidate)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func toSlashRel(workspaceRoot, absPath string) (string, error) {
	absRoot, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func scanDirectory(workspaceRoot, currentDir string, depth int) ([]FileNode, error) {
	return scanDirectoryRel(currentDir, "", depth)
}

func scanDirectoryRel(currentDir, relPrefix string, depth int) ([]FileNode, error) {
	if depth > maxTreeDepth {
		return nil, nil
	}
	entries, err := os.ReadDir(currentDir)
	if err != nil {
		return nil, fmt.Errorf("read directory %q: %w", currentDir, err)
	}

	nodes := make([]FileNode, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		isDir := entry.IsDir()

		// Skip noisy build/VCS directories, but keep ".doceditor" visible for team workspaces.
		if isDir && isIgnoredDir(name) {
			continue
		}
		// Skip symlinks pointing outside or causing loops.
		if entry.Type()&fs.ModeSymlink != 0 {
			continue
		}

		relPath := name
		if relPrefix != "" {
			relPath = relPrefix + "/" + name
		}

		node := FileNode{
			Name:  name,
			Path:  relPath,
			IsDir: isDir,
		}
		if isDir {
			if children, childErr := scanDirectoryRel(filepath.Join(currentDir, name), relPath, depth+1); childErr == nil {
				node.Children = children
			}
		} else {
			node.Extension = strings.ToLower(filepath.Ext(name))
		}
		nodes = append(nodes, node)
	}

	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].IsDir != nodes[j].IsDir {
			return nodes[i].IsDir
		}
		return compareFoldASCII(nodes[i].Name, nodes[j].Name)
	})

	return nodes, nil
}

// compareFoldASCII orders filenames case-insensitively without allocating lowercased copies.
func compareFoldASCII(a, b string) bool {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return ca < cb
		}
	}
	return len(a) < len(b)
}
