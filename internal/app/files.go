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
}

func isIgnoredDir(name string) bool {
	return ignoredDirNames[name]
}

// resolveWorkspacePath safely resolves a workspace-relative path and rejects
// any attempt to escape workspaceRoot via ".." or absolute paths.
func resolveWorkspacePath(workspaceRoot, relPath string) (string, error) {
	if workspaceRoot == "" {
		return "", errors.New("no workspace is open")
	}
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimSpace(relPath)))
	if cleaned == "." || cleaned == "" {
		return "", errors.New("empty relative path")
	}
	if filepath.IsAbs(cleaned) {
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
	return target, nil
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

		fullPath := filepath.Join(currentDir, name)
		relPath, err := toSlashRel(workspaceRoot, fullPath)
		if err != nil {
			continue
		}

		node := FileNode{
			Name:  name,
			Path:  relPath,
			IsDir: isDir,
		}
		if isDir {
			children, childErr := scanDirectory(workspaceRoot, fullPath, depth+1)
			if childErr == nil {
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
		return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name)
	})

	return nodes, nil
}
