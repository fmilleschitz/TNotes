package app

import (
	"errors"

	"github.com/fmilleschitz/TNotes/internal/git"
	"github.com/fmilleschitz/TNotes/internal/workspace"
)

func (a *App) currentWorkspaceRoot() (string, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	if root == "" {
		return "", errors.New("no workspace is open")
	}
	return root, nil
}

// --- Milestone 3: Git Core Workflows ---

// GitSummary returns Git repository status, branch, ahead/behind counts, remote URL, and changed files.
func (a *App) GitSummary() (git.RepoSummary, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	if root == "" {
		return git.RepoSummary{GitAvailable: git.Available(), Files: []git.FileStatus{}}, nil
	}
	return a.gitRunner.Summary(a.activeContext(), root)
}

// GitBranches lists all local branches in the active repository.
func (a *App) GitBranches() ([]git.BranchInfo, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return []git.BranchInfo{}, err
	}
	return a.gitRunner.Branches(a.activeContext(), root)
}

// GitCreateBranch creates a new Git branch and optionally checks it out.
func (a *App) GitCreateBranch(name string, checkout bool) error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.CreateBranch(a.activeContext(), root, name, checkout)
}

// GitCheckoutBranch switches the repository to an existing local branch.
func (a *App) GitCheckoutBranch(name string) error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.CheckoutBranch(a.activeContext(), root, name)
}

// GitStageFile stages a single file.
func (a *App) GitStageFile(relPath string) error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.StageFile(a.activeContext(), root, relPath)
}

// GitStageAll stages all changed and untracked files.
func (a *App) GitStageAll() error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.StageAll(a.activeContext(), root)
}

// GitUnstageFile removes a single file from the staging index.
func (a *App) GitUnstageFile(relPath string) error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.UnstageFile(a.activeContext(), root, relPath)
}

// GitUnstageAll removes all staged files from the index.
func (a *App) GitUnstageAll() error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.UnstageAll(a.activeContext(), root)
}

// GitDiscardFile reverts unstaged edits for a tracked file.
func (a *App) GitDiscardFile(relPath string) error {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return err
	}
	return a.gitRunner.DiscardFile(a.activeContext(), root, relPath)
}

// GitCommit commits staged changes with the given message.
func (a *App) GitCommit(message string) (git.CommitInfo, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return git.CommitInfo{}, err
	}
	return a.gitRunner.Commit(a.activeContext(), root, message)
}

// GitPull pulls upstream changes for the current branch.
func (a *App) GitPull() (string, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return "", err
	}
	return a.gitRunner.Pull(a.activeContext(), root)
}

// GitPush pushes local commits to the remote repository.
func (a *App) GitPush(setUpstream bool) (string, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return "", err
	}
	return a.gitRunner.Push(a.activeContext(), root, setUpstream)
}

// GitRecentCommits returns recent commits from HEAD.
func (a *App) GitRecentCommits(limit int) ([]git.CommitInfo, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return []git.CommitInfo{}, err
	}
	return a.gitRunner.RecentCommits(a.activeContext(), root, limit)
}

// GitFileDiff returns Original and Modified text versions for the side-by-side @codemirror/merge diff viewer.
func (a *App) GitFileDiff(relPath string, staged bool) (git.FileDiff, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return git.FileDiff{}, err
	}
	return a.gitRunner.FileDiffContents(a.activeContext(), root, relPath, staged)
}

// --- Milestone 3: Shared Team Workspaces (.doceditor/) ---

// GetTeamConfig loads `.doceditor/config.yaml` and discovered templates/snippets.
func (a *App) GetTeamConfig() (workspace.TeamConfig, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	return workspace.LoadTeamConfig(root)
}

// InitTeamWorkspace scaffolds `.doceditor/` (config.yaml, snippets/, templates/team-print.css).
func (a *App) InitTeamWorkspace(teamName string) (workspace.TeamConfig, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return workspace.TeamConfig{}, err
	}
	return workspace.InitTeamWorkspace(root, teamName)
}

// SaveTeamConfig updates `.doceditor/config.yaml` in the active workspace.
func (a *App) SaveTeamConfig(cfg workspace.TeamConfig) (workspace.TeamConfig, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return workspace.TeamConfig{}, err
	}
	return workspace.SaveTeamConfig(root, cfg)
}

// --- Milestone 3: GitHub & GitLab Review Workflows ---

func (a *App) resolveReviewRemote() (git.RemoteInfo, string, error) {
	sum, err := a.GitSummary()
	if err != nil {
		return git.RemoteInfo{}, "", err
	}
	if !sum.IsRepo || sum.RemoteURL == "" {
		return git.RemoteInfo{}, "", errors.New("workspace has no configured Git remote URL")
	}

	var providerOverride, baseOverride string
	if root, rErr := a.currentWorkspaceRoot(); rErr == nil {
		if cfg, cErr := workspace.LoadTeamConfig(root); cErr == nil && cfg.Initialized {
			providerOverride = cfg.Review.Provider
			baseOverride = cfg.Review.BaseURL
		}
	}

	remote, err := git.ParseRemoteURL(sum.RemoteURL, providerOverride, baseOverride)
	if err != nil {
		return git.RemoteInfo{}, "", err
	}

	token := ""
	if a.tokenStore != nil {
		token = a.tokenStore.Get(remote.Host, remote.Provider)
	}
	remote.HasToken = token != ""
	return remote, token, nil
}

// GetReviewRemote returns parsed GitHub/GitLab remote metadata and whether an API token is configured.
func (a *App) GetReviewRemote() (git.RemoteInfo, error) {
	remote, _, err := a.resolveReviewRemote()
	if err != nil {
		return git.RemoteInfo{}, err
	}
	return remote, nil
}

// SaveReviewToken stores (or clears when empty) a personal access token for host in user config (0600).
func (a *App) SaveReviewToken(host string, token string) error {
	if a.tokenStore == nil {
		return errors.New("token store is not initialized")
	}
	return a.tokenStore.Set(host, token)
}

// ListPullRequests fetches Pull Requests (GitHub) or Merge Requests (GitLab) for the active repository.
func (a *App) ListPullRequests(state string) ([]git.PullRequest, error) {
	remote, token, err := a.resolveReviewRemote()
	if err != nil {
		return nil, err
	}
	return a.reviewClient.ListPullRequests(a.activeContext(), remote, token, state)
}

// CreatePullRequest opens a new Pull Request (GitHub) or Merge Request (GitLab).
func (a *App) CreatePullRequest(req git.CreatePRRequest) (git.PullRequest, error) {
	remote, token, err := a.resolveReviewRemote()
	if err != nil {
		return git.PullRequest{}, err
	}
	return a.reviewClient.CreatePullRequest(a.activeContext(), remote, token, req)
}

// ListReviewComments fetches inline line-anchored review comments for a Pull/Merge Request.
func (a *App) ListReviewComments(prNumber int) ([]git.ReviewComment, error) {
	remote, token, err := a.resolveReviewRemote()
	if err != nil {
		return nil, err
	}
	return a.reviewClient.ListReviewComments(a.activeContext(), remote, token, prNumber)
}

// AddReviewComment posts a new inline review comment anchored to filePath and 1-based line.
func (a *App) AddReviewComment(prNumber int, filePath string, line int, body string) (git.ReviewComment, error) {
	remote, token, err := a.resolveReviewRemote()
	if err != nil {
		return git.ReviewComment{}, err
	}
	return a.reviewClient.AddReviewComment(a.activeContext(), remote, token, prNumber, filePath, line, body)
}
