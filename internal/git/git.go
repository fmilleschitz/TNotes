// Package git wraps the local git CLI via os/exec (no CGO / libgit2).
// Full status, staging, commit, diff, and branch workflows are implemented in Milestone 3.
package git

import (
	"context"
	"os/exec"
)

// FileStatus represents the working-tree status of a single tracked or untracked path.
type FileStatus struct {
	Path    string `json:"path"`
	Index   string `json:"index"`
	WorkDir string `json:"workDir"`
}

// Client executes git operations against a local repository using the system git binary.
type Client interface {
	Status(ctx context.Context, repoDir string) ([]FileStatus, error)
	CurrentBranch(ctx context.Context, repoDir string) (string, error)
}

// Available reports whether a system git binary is reachable on PATH.
func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
