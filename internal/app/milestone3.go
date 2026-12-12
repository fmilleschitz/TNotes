package app

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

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

// repoSubdirPrefix returns the slash-separated path of workspaceRoot relative to repoRoot
// (empty string when workspaceRoot IS repoRoot).
func repoSubdirPrefix(repoRoot, workspaceRoot string) string {
	if repoRoot == "" || workspaceRoot == "" {
		return ""
	}
	absRepo, errA := filepath.Abs(repoRoot)
	absWS, errB := filepath.Abs(workspaceRoot)
	if errA != nil || errB != nil {
		return ""
	}
	if evalRepo, err := filepath.EvalSymlinks(absRepo); err == nil {
		absRepo = evalRepo
	}
	if evalWS, err := filepath.EvalSymlinks(absWS); err == nil {
		absWS = evalWS
	}
	rel, err := filepath.Rel(absRepo, absWS)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(rel)
}

func mapRepoPathToWorkspace(repoPath, subdirPrefix string) string {
	cleaned := path.Clean(strings.ReplaceAll(strings.TrimSpace(repoPath), `\`, "/"))
	if subdirPrefix == "" {
		return cleaned
	}
	prefix := subdirPrefix + "/"
	if strings.HasPrefix(cleaned, prefix) {
		return strings.TrimPrefix(cleaned, prefix)
	}
	return ""
}

func mapWorkspacePathToRepo(wsPath, subdirPrefix string) string {
	cleaned := path.Clean(strings.ReplaceAll(strings.TrimSpace(wsPath), `\`, "/"))
	if subdirPrefix == "" || cleaned == "." {
		return cleaned
	}
	return subdirPrefix + "/" + cleaned
}

// GitSummary returns Git repository status, branch, ahead/behind counts, remote URL, and changed files.
func (a *App) GitSummary() (git.RepoSummary, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	if root == "" {
		return git.RepoSummary{GitAvailable: git.Available(), Files: []git.FileStatus{}}, nil
	}
	sum, err := a.gitRunner.Summary(a.activeContext(), root)
	if err != nil || !sum.IsRepo {
		return sum, err
	}
	// Populate workspace-relative paths for changed files when the workspace is a Git subdirectory (BUG-07).
	prefix := repoSubdirPrefix(sum.Root, root)
	for i := range sum.Files {
		sum.Files[i].WorkspacePath = mapRepoPathToWorkspace(sum.Files[i].Path, prefix)
	}
	return sum, nil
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
// Accepts either a repo-relative path (from GitPanel) or a workspace-relative path (from an open editor tab).
func (a *App) GitFileDiff(relPath string, staged bool) (git.FileDiff, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return git.FileDiff{}, err
	}
	targetPath := relPath
	if repoRoot, _, _, isRepo := a.gitRunner.RemoteInfoRaw(a.activeContext(), root); isRepo {
		if prefix := repoSubdirPrefix(repoRoot, root); prefix != "" && !strings.HasPrefix(filepath.ToSlash(strings.TrimSpace(relPath)), prefix+"/") {
			// If caller passed a workspace-relative path that exists in workspaceRoot, translate to repo-relative.
			candidateWS := filepath.Join(root, filepath.FromSlash(relPath))
			candidateRepo := filepath.Join(repoRoot, filepath.FromSlash(relPath))
			if _, errRepo := os.Stat(candidateRepo); errRepo != nil {
				if _, errWS := os.Stat(candidateWS); errWS == nil {
					targetPath = mapWorkspacePathToRepo(relPath, prefix)
				}
			}
		}
	}
	return a.gitRunner.FileDiffContents(a.activeContext(), root, targetPath, staged)
}

// --- Milestone 3: Shared Team Workspaces (.doceditor/) ---

// GetTeamConfig loads `.doceditor/config.yaml` and discovered templates/snippets.
func (a *App) GetTeamConfig() (workspace.TeamConfig, error) {
	a.mu.RLock()
	root := a.workspaceRoot
	a.mu.RUnlock()
	return a.loadTeamConfigCached(root)
}

// InitTeamWorkspace scaffolds `.doceditor/` (config.yaml, snippets/, templates/team-print.css).
func (a *App) InitTeamWorkspace(teamName string) (workspace.TeamConfig, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return workspace.TeamConfig{}, err
	}
	cfg, err := workspace.InitTeamWorkspace(root, teamName)
	if err == nil {
		a.invalidateTeamConfigCache()
		if a.snippetMgr != nil {
			a.snippetMgr.Invalidate()
		}
	}
	return cfg, err
}

// SaveTeamConfig updates `.doceditor/config.yaml` in the active workspace.
func (a *App) SaveTeamConfig(cfg workspace.TeamConfig) (workspace.TeamConfig, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return workspace.TeamConfig{}, err
	}
	saved, err := workspace.SaveTeamConfig(root, cfg)
	if err == nil {
		a.invalidateTeamConfigCache()
	}
	return saved, err
}

// --- Milestone 3: GitHub & GitLab Review Workflows ---

func (a *App) resolveReviewRemote() (git.RemoteInfo, string, string, error) {
	root, err := a.currentWorkspaceRoot()
	if err != nil {
		return git.RemoteInfo{}, "", "", err
	}
	// Lightweight git rev-parse + remote get-url only (avoids full `git status -uall`, OPT-04.1).
	repoRoot, _, remoteURL, isRepo := a.gitRunner.RemoteInfoRaw(a.activeContext(), root)
	if !isRepo || remoteURL == "" {
		return git.RemoteInfo{}, "", "", errors.New("workspace has no configured Git remote URL")
	}

	var providerOverride, baseOverride string
	if cfg, cErr := a.loadTeamConfigCached(root); cErr == nil && cfg.Initialized {
		providerOverride = cfg.Review.Provider
		baseOverride = cfg.Review.BaseURL
	}

	remote, err := git.ParseRemoteURL(remoteURL, providerOverride, baseOverride)
	if err != nil {
		return git.RemoteInfo{}, "", "", err
	}

	// Strictly scope token lookup to the actual destination APIHost (SEC-01).
	tokenHost := remote.APIHost
	if tokenHost == "" {
		tokenHost = remote.Host
	}
	token := ""
	if a.tokenStore != nil {
		token = a.tokenStore.Get(tokenHost, remote.Provider)
	}
	remote.HasToken = token != ""
	return remote, token, repoRoot, nil
}

// GetReviewRemote returns parsed GitHub/GitLab remote metadata and whether an API token is configured.
func (a *App) GetReviewRemote() (git.RemoteInfo, error) {
	remote, _, _, err := a.resolveReviewRemote()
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
	remote, token, _, err := a.resolveReviewRemote()
	if err != nil {
		return nil, err
	}
	return a.reviewClient.ListPullRequests(a.activeContext(), remote, token, state)
}

// CreatePullRequest opens a new Pull Request (GitHub) or Merge Request (GitLab).
func (a *App) CreatePullRequest(req git.CreatePRRequest) (git.PullRequest, error) {
	remote, token, _, err := a.resolveReviewRemote()
	if err != nil {
		return git.PullRequest{}, err
	}
	return a.reviewClient.CreatePullRequest(a.activeContext(), remote, token, req)
}

// ListReviewComments fetches inline line-anchored review comments for a Pull/Merge Request.
func (a *App) ListReviewComments(prNumber int) ([]git.ReviewComment, error) {
	remote, token, repoRoot, err := a.resolveReviewRemote()
	if err != nil {
		return nil, err
	}
	comments, err := a.reviewClient.ListReviewComments(a.activeContext(), remote, token, prNumber)
	if err != nil {
		return nil, err
	}
	// Translate repo-relative comment paths to workspace-relative paths when workspace is a repo subdirectory (BUG-07).
	if wsRoot, rErr := a.currentWorkspaceRoot(); rErr == nil {
		if prefix := repoSubdirPrefix(repoRoot, wsRoot); prefix != "" {
			for i := range comments {
				if mapped := mapRepoPathToWorkspace(comments[i].Path, prefix); mapped != "" {
					comments[i].Path = mapped
				}
			}
		}
	}
	return comments, nil
}

// AddReviewComment posts a new inline review comment anchored to filePath and 1-based line.
func (a *App) AddReviewComment(prNumber int, filePath string, line int, body string) (git.ReviewComment, error) {
	remote, token, repoRoot, err := a.resolveReviewRemote()
	if err != nil {
		return git.ReviewComment{}, err
	}
	repoPath := filePath
	prefix := ""
	if wsRoot, rErr := a.currentWorkspaceRoot(); rErr == nil {
		prefix = repoSubdirPrefix(repoRoot, wsRoot)
		if prefix != "" && !strings.HasPrefix(filepath.ToSlash(strings.TrimSpace(filePath)), prefix+"/") {
			repoPath = mapWorkspacePathToRepo(filePath, prefix)
		}
	}
	comment, err := a.reviewClient.AddReviewComment(a.activeContext(), remote, token, prNumber, repoPath, line, body)
	if err != nil {
		return git.ReviewComment{}, err
	}
	if prefix != "" {
		if mapped := mapRepoPathToWorkspace(comment.Path, prefix); mapped != "" {
			comment.Path = mapped
		}
	}
	return comment, nil
}
