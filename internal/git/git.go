// Package git wraps the local git CLI via os/exec (zero CGO / no libgit2) and provides
// pure-Go GitHub & GitLab REST API clients for Pull/Merge Request review workflows.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	localGitTimeout   = 15 * time.Second
	networkGitTimeout = 60 * time.Second
)

// FileStatus represents the working-tree and index status of a single repository path.
type FileStatus struct {
	Path          string `json:"path"`
	WorkspacePath string `json:"workspacePath,omitempty"`
	OrigPath      string `json:"origPath,omitempty"`
	Index         string `json:"index"`
	WorkDir       string `json:"workDir"`
	Staged        bool   `json:"staged"`
	Unstaged      bool   `json:"unstaged"`
	Untracked     bool   `json:"untracked"`
	Conflict      bool   `json:"conflict"`
}

// RepoSummary describes the current Git state of a workspace directory.
type RepoSummary struct {
	GitAvailable bool         `json:"gitAvailable"`
	IsRepo       bool         `json:"isRepo"`
	Root         string       `json:"root"`
	Branch       string       `json:"branch"`
	Upstream     string       `json:"upstream,omitempty"`
	Ahead        int          `json:"ahead"`
	Behind       int          `json:"behind"`
	Detached     bool         `json:"detached"`
	RemoteName   string       `json:"remoteName,omitempty"`
	RemoteURL    string       `json:"remoteUrl,omitempty"`
	Files        []FileStatus `json:"files"`
	Clean        bool         `json:"clean"`
}

// BranchInfo describes a local Git branch.
type BranchInfo struct {
	Name       string `json:"name"`
	Current    bool   `json:"current"`
	Upstream   string `json:"upstream,omitempty"`
	LastCommit string `json:"lastCommit,omitempty"`
}

// CommitInfo describes a Git commit entry.
type CommitInfo struct {
	Hash      string `json:"hash"`
	ShortHash string `json:"shortHash"`
	Subject   string `json:"subject"`
	Author    string `json:"author"`
	Date      string `json:"date"`
}

// FileDiff holds full-text Original and Modified snapshots for @codemirror/merge Side-by-Side Diff.
type FileDiff struct {
	Path          string `json:"path"`
	Original      string `json:"original"`
	Modified      string `json:"modified"`
	OriginalLabel string `json:"originalLabel"`
	ModifiedLabel string `json:"modifiedLabel"`
	Staged        bool   `json:"staged"`
	IsBinary      bool   `json:"isBinary"`
	IsNew         bool   `json:"isNew"`
	IsDeleted     bool   `json:"isDeleted"`
}

// Client executes local Git operations against a repository directory.
type Client interface {
	Summary(ctx context.Context, repoDir string) (RepoSummary, error)
	Status(ctx context.Context, repoDir string) ([]FileStatus, error)
	CurrentBranch(ctx context.Context, repoDir string) (string, error)
	Branches(ctx context.Context, repoDir string) ([]BranchInfo, error)
	CreateBranch(ctx context.Context, repoDir string, name string, checkout bool) error
	CheckoutBranch(ctx context.Context, repoDir string, name string) error
	StageFile(ctx context.Context, repoDir string, relPath string) error
	StageAll(ctx context.Context, repoDir string) error
	UnstageFile(ctx context.Context, repoDir string, relPath string) error
	UnstageAll(ctx context.Context, repoDir string) error
	DiscardFile(ctx context.Context, repoDir string, relPath string) error
	Commit(ctx context.Context, repoDir string, message string) (CommitInfo, error)
	Pull(ctx context.Context, repoDir string) (string, error)
	Push(ctx context.Context, repoDir string, setUpstream bool) (string, error)
	RecentCommits(ctx context.Context, repoDir string, limit int) ([]CommitInfo, error)
	FileDiffContents(ctx context.Context, repoDir string, relPath string, staged bool) (FileDiff, error)
}

// Runner implements Client using the system `git` binary via os/exec.
type Runner struct {
	rootMu    sync.RWMutex
	rootCache map[string]string
}

// NewRunner creates a new local git CLI runner.
func NewRunner() *Runner {
	return &Runner{rootCache: make(map[string]string, 8)}
}

var (
	gitLookupOnce sync.Once
	gitLookupOK   bool
)

// Available reports whether a system git binary is reachable on PATH (cached after first lookup).
func Available() bool {
	gitLookupOnce.Do(func() {
		_, err := exec.LookPath("git")
		gitLookupOK = err == nil
	})
	return gitLookupOK
}

// resolveRepoRoot finds the top-level Git working tree root containing dir so repo-relative
// paths always work even when the open workspace is a subdirectory of the Git repository (BUG-07).
// Positive lookups are cached and validated with a single os.Stat(.git) to avoid repeated `git rev-parse` spawns.
func (r *Runner) resolveRepoRoot(ctx context.Context, dir string) (string, error) {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return "", errors.New("repository directory is required")
	}
	cacheKey := trimmed
	if abs, err := filepath.Abs(trimmed); err == nil {
		cacheKey = abs
	}

	r.rootMu.RLock()
	cached := r.rootCache[cacheKey]
	r.rootMu.RUnlock()
	if cached != "" {
		if _, err := os.Stat(filepath.Join(cached, ".git")); err == nil {
			return cached, nil
		}
		r.rootMu.Lock()
		delete(r.rootCache, cacheKey)
		r.rootMu.Unlock()
	}

	rootOut, stderr, err := r.run(ctx, trimmed, localGitTimeout, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not a git repository: %w (%s)", err, strings.TrimSpace(stderr))
	}
	root := strings.TrimSpace(rootOut)
	if root == "" {
		return "", errors.New("not a git repository")
	}

	r.rootMu.Lock()
	if r.rootCache == nil {
		r.rootCache = make(map[string]string, 8)
	}
	if len(r.rootCache) >= 64 {
		clear(r.rootCache)
	}
	r.rootCache[cacheKey] = root
	r.rootMu.Unlock()
	return root, nil
}

// RepoRoot resolves the top-level Git repository root containing repoDir (cached).
func (r *Runner) RepoRoot(ctx context.Context, repoDir string) (string, bool) {
	if !Available() || strings.TrimSpace(repoDir) == "" {
		return "", false
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return "", false
	}
	return root, true
}

// RemoteInfoRaw resolves only the repository root and primary remote URL without running `git status`.
func (r *Runner) RemoteInfoRaw(ctx context.Context, repoDir string) (repoRoot, remoteName, remoteURL string, isRepo bool) {
	root, ok := r.RepoRoot(ctx, repoDir)
	if !ok {
		return "", "", "", false
	}
	name, url := r.primaryRemote(ctx, root)
	return root, name, url, true
}

func (r *Runner) primaryRemote(ctx context.Context, repoRoot string) (string, string) {
	if urlOut, _, err := r.run(ctx, repoRoot, localGitTimeout, "remote", "get-url", "origin"); err == nil {
		return "origin", strings.TrimSpace(urlOut)
	}
	if remotesOut, _, rErr := r.run(ctx, repoRoot, localGitTimeout, "remote"); rErr == nil {
		remotes := strings.Fields(remotesOut)
		if len(remotes) > 0 {
			if u, _, uErr := r.run(ctx, repoRoot, localGitTimeout, "remote", "get-url", remotes[0]); uErr == nil {
				return remotes[0], strings.TrimSpace(u)
			}
		}
	}
	return "", ""
}

func (r *Runner) run(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, string, error) {
	raw, stderr, err := r.runRaw(ctx, dir, timeout, args...)
	return string(raw), stderr, err
}

func (r *Runner) runRaw(ctx context.Context, dir string, timeout time.Duration, args ...string) ([]byte, string, error) {
	if !Available() {
		return nil, "", errors.New("git executable not found on PATH")
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.String(), err
}

// Summary inspects the Git repository containing repoDir and returns branch, remote, and file status.
func (r *Runner) Summary(ctx context.Context, repoDir string) (RepoSummary, error) {
	summary := RepoSummary{
		GitAvailable: Available(),
		Files:        []FileStatus{},
	}
	if !summary.GitAvailable || strings.TrimSpace(repoDir) == "" {
		return summary, nil
	}

	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		// Directory is simply not inside a Git repository.
		return summary, nil
	}
	summary.IsRepo = true
	summary.Root = root

	// Run git status and remote URL lookup concurrently to halve wall-clock latency.
	var (
		wg         sync.WaitGroup
		statusRaw  []byte
		stderr     string
		statusErr  error
		remoteName string
		remoteURL  string
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		statusRaw, stderr, statusErr = r.runRaw(ctx, root, localGitTimeout, "status", "--porcelain=v2", "--branch", "-uall", "-z")
	}()
	go func() {
		defer wg.Done()
		remoteName, remoteURL = r.primaryRemote(ctx, root)
	}()
	wg.Wait()

	if statusErr != nil {
		return summary, fmt.Errorf("git status: %w (%s)", statusErr, strings.TrimSpace(stderr))
	}

	parsed := parsePorcelainV2Z(statusRaw)
	summary.Branch = parsed.Branch
	summary.Upstream = parsed.Upstream
	summary.Ahead = parsed.Ahead
	summary.Behind = parsed.Behind
	summary.Detached = parsed.Detached
	summary.Files = parsed.Files
	summary.Clean = len(parsed.Files) == 0
	summary.RemoteName = remoteName
	summary.RemoteURL = remoteURL

	return summary, nil
}

// Status returns changed/untracked files in repoDir.
func (r *Runner) Status(ctx context.Context, repoDir string) ([]FileStatus, error) {
	sum, err := r.Summary(ctx, repoDir)
	if err != nil {
		return nil, err
	}
	return sum.Files, nil
}

// CurrentBranch returns the active branch name (or "(detached)").
func (r *Runner) CurrentBranch(ctx context.Context, repoDir string) (string, error) {
	sum, err := r.Summary(ctx, repoDir)
	if err != nil {
		return "", err
	}
	return sum.Branch, nil
}

// Branches returns all local branches sorted with the active branch first.
func (r *Runner) Branches(ctx context.Context, repoDir string) ([]BranchInfo, error) {
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return nil, err
	}
	out, stderr, err := r.run(
		ctx,
		root,
		localGitTimeout,
		"branch",
		"--format=%(HEAD)\t%(refname:short)\t%(upstream:short)\t%(objectname:short)",
	)
	if err != nil {
		return nil, fmt.Errorf("git branch: %w (%s)", err, strings.TrimSpace(stderr))
	}

	branches := make([]BranchInfo, 0)
	for _, line := range strings.Split(strings.TrimRight(out, "\r\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		info := BranchInfo{
			Current: strings.TrimSpace(parts[0]) == "*",
			Name:    strings.TrimSpace(parts[1]),
		}
		if len(parts) > 2 {
			info.Upstream = strings.TrimSpace(parts[2])
		}
		if len(parts) > 3 {
			info.LastCommit = strings.TrimSpace(parts[3])
		}
		branches = append(branches, info)
	}
	return branches, nil
}

// CreateBranch validates and creates a new branch, optionally checking it out immediately.
func (r *Runner) CreateBranch(ctx context.Context, repoDir string, name string, checkout bool) error {
	name = strings.TrimSpace(name)
	if err := validateRefName(name); err != nil {
		return err
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "check-ref-format", "--branch", name); err != nil {
		return fmt.Errorf("invalid branch name %q: %s", name, strings.TrimSpace(stderr))
	}
	var args []string
	if checkout {
		args = []string{"checkout", "-b", name}
	} else {
		args = []string{"branch", name}
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, args...); err != nil {
		return fmt.Errorf("create branch %q: %w (%s)", name, err, strings.TrimSpace(stderr))
	}
	return nil
}

// CheckoutBranch switches the working tree to an existing branch.
func (r *Runner) CheckoutBranch(ctx context.Context, repoDir string, name string) error {
	name = strings.TrimSpace(name)
	if err := validateRefName(name); err != nil {
		return err
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "checkout", name); err != nil {
		return fmt.Errorf("checkout branch %q: %w (%s)", name, err, strings.TrimSpace(stderr))
	}
	return nil
}

// StageFile stages a single file (including deletions or untracked files).
func (r *Runner) StageFile(ctx context.Context, repoDir string, relPath string) error {
	cleanPath, err := validateRepoRelPath(relPath)
	if err != nil {
		return err
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "add", "--", cleanPath); err != nil {
		return fmt.Errorf("stage %q: %w (%s)", cleanPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// StageAll stages all modified, deleted, and untracked files in the repository.
func (r *Runner) StageAll(ctx context.Context, repoDir string) error {
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "add", "-A"); err != nil {
		return fmt.Errorf("stage all: %w (%s)", err, strings.TrimSpace(stderr))
	}
	return nil
}

// UnstageFile removes a file from the Git staging index while keeping working-tree edits.
func (r *Runner) UnstageFile(ctx context.Context, repoDir string, relPath string) error {
	cleanPath, err := validateRepoRelPath(relPath)
	if err != nil {
		return err
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	// Check if HEAD exists; on unborn branches, fall back to `git rm --cached`.
	if _, _, headErr := r.run(ctx, root, localGitTimeout, "rev-parse", "--verify", "HEAD"); headErr != nil {
		if _, stderr, err := r.run(ctx, root, localGitTimeout, "rm", "--cached", "--", cleanPath); err != nil {
			return fmt.Errorf("unstage %q: %w (%s)", cleanPath, err, strings.TrimSpace(stderr))
		}
		return nil
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "reset", "HEAD", "--", cleanPath); err != nil {
		return fmt.Errorf("unstage %q: %w (%s)", cleanPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// UnstageAll clears all staged changes from the index.
func (r *Runner) UnstageAll(ctx context.Context, repoDir string) error {
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, _, headErr := r.run(ctx, root, localGitTimeout, "rev-parse", "--verify", "HEAD"); headErr != nil {
		if _, stderr, err := r.run(ctx, root, localGitTimeout, "rm", "-r", "--cached", "."); err != nil {
			return fmt.Errorf("unstage all: %w (%s)", err, strings.TrimSpace(stderr))
		}
		return nil
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "reset", "HEAD"); err != nil {
		return fmt.Errorf("unstage all: %w (%s)", err, strings.TrimSpace(stderr))
	}
	return nil
}

// DiscardFile reverts unstaged working-tree edits for a tracked file.
func (r *Runner) DiscardFile(ctx context.Context, repoDir string, relPath string) error {
	cleanPath, err := validateRepoRelPath(relPath)
	if err != nil {
		return err
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "checkout", "--", cleanPath); err != nil {
		return fmt.Errorf("discard changes for %q: %w (%s)", cleanPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// Commit creates a new Git commit from the current index.
func (r *Runner) Commit(ctx context.Context, repoDir string, message string) (CommitInfo, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return CommitInfo{}, errors.New("commit message is required")
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return CommitInfo{}, err
	}
	if _, stderr, err := r.run(ctx, root, localGitTimeout, "commit", "-m", message); err != nil {
		return CommitInfo{}, fmt.Errorf("git commit: %w (%s)", err, strings.TrimSpace(stderr))
	}
	commits, err := r.RecentCommits(ctx, root, 1)
	if err != nil || len(commits) == 0 {
		return CommitInfo{Subject: firstLine(message)}, nil
	}
	return commits[0], nil
}

// Pull fetches and integrates upstream changes for the current branch.
func (r *Runner) Pull(ctx context.Context, repoDir string) (string, error) {
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return "", err
	}
	stdout, stderr, err := r.run(ctx, root, networkGitTimeout, "pull")
	combined := strings.TrimSpace(strings.TrimSpace(stdout) + "\n" + strings.TrimSpace(stderr))
	if err != nil {
		return combined, fmt.Errorf("git pull: %w (%s)", err, combined)
	}
	if combined == "" {
		return "Already up to date.", nil
	}
	return combined, nil
}

// Push pushes local commits to the configured remote (optionally setting upstream).
func (r *Runner) Push(ctx context.Context, repoDir string, setUpstream bool) (string, error) {
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return "", err
	}
	args := []string{"push"}
	if setUpstream {
		sum, err := r.Summary(ctx, root)
		if err != nil {
			return "", err
		}
		remote := sum.RemoteName
		if remote == "" {
			remote = "origin"
		}
		if sum.Branch != "" && !sum.Detached {
			args = []string{"push", "-u", remote, sum.Branch}
		}
	}
	stdout, stderr, err := r.run(ctx, root, networkGitTimeout, args...)
	combined := strings.TrimSpace(strings.TrimSpace(stdout) + "\n" + strings.TrimSpace(stderr))
	if err != nil {
		return combined, fmt.Errorf("git push: %w (%s)", err, combined)
	}
	if combined == "" {
		return "Push completed.", nil
	}
	return combined, nil
}

// RecentCommits returns up to limit recent commits from HEAD.
func (r *Runner) RecentCommits(ctx context.Context, repoDir string, limit int) ([]CommitInfo, error) {
	if limit <= 0 {
		limit = 15
	}
	root, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return []CommitInfo{}, nil
	}
	out, _, err := r.run(
		ctx,
		root,
		localGitTimeout,
		"log",
		fmt.Sprintf("-n%d", limit),
		"--format=%H\t%h\t%s\t%an\t%cs",
	)
	if err != nil {
		// Unborn repo with zero commits returns empty slice cleanly.
		return []CommitInfo{}, nil
	}

	commits := make([]CommitInfo, 0, limit)
	for _, line := range strings.Split(strings.TrimRight(out, "\r\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		commits = append(commits, CommitInfo{
			Hash:      parts[0],
			ShortHash: parts[1],
			Subject:   parts[2],
			Author:    parts[3],
			Date:      parts[4],
		})
	}
	return commits, nil
}

// FileDiffContents returns Original and Modified text versions of relPath for side-by-side diff viewing.
// If staged is true: compares HEAD:<path> vs index :<path>.
// If staged is false: compares index :<path> (or HEAD:<path>) vs working-tree file on disk.
func (r *Runner) FileDiffContents(ctx context.Context, repoDir string, relPath string, staged bool) (FileDiff, error) {
	cleanPath, err := validateRepoRelPath(relPath)
	if err != nil {
		return FileDiff{}, err
	}

	repoRoot, err := r.resolveRepoRoot(ctx, repoDir)
	if err != nil {
		return FileDiff{}, err
	}

	diff := FileDiff{
		Path:   cleanPath,
		Staged: staged,
	}

	var origBytes, modBytes []byte
	var origExists, modExists bool

	if staged {
		diff.OriginalLabel = "HEAD"
		diff.ModifiedLabel = "Staged (Index)"
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", "HEAD:"+cleanPath); err == nil {
			origBytes = b
			origExists = true
		}
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", ":"+cleanPath); err == nil {
			modBytes = b
			modExists = true
		}
	} else {
		diff.OriginalLabel = "Index / HEAD"
		diff.ModifiedLabel = "Working Tree"
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", ":"+cleanPath); err == nil {
			origBytes = b
			origExists = true
		} else if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", "HEAD:"+cleanPath); err == nil {
			origBytes = b
			origExists = true
		}
		diskPath, containmentErr := resolveRepoDiskPath(repoRoot, cleanPath)
		if containmentErr != nil {
			return FileDiff{}, containmentErr
		}
		if b, err := os.ReadFile(diskPath); err == nil {
			modBytes = b
			modExists = true
		}
	}

	diff.IsNew = !origExists && modExists
	diff.IsDeleted = origExists && !modExists
	if looksBinary(origBytes) || looksBinary(modBytes) {
		diff.IsBinary = true
		return diff, nil
	}

	diff.Original = strings.ReplaceAll(string(origBytes), "\r\n", "\n")
	diff.Modified = strings.ReplaceAll(string(modBytes), "\r\n", "\n")
	return diff, nil
}

func validateRepoRelPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("file path is required")
	}
	if strings.ContainsRune(raw, 0) {
		return "", errors.New("invalid file path")
	}
	// Reject Windows drive prefixes or absolute paths before converting slashes.
	if filepath.IsAbs(raw) || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) || (len(raw) >= 2 && raw[1] == ':') {
		return "", fmt.Errorf("repository path must be relative: %q", raw)
	}
	slashed := strings.ReplaceAll(raw, `\`, "/")
	cleaned := path.Clean(slashed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("repository path escapes root: %q", raw)
	}
	return cleaned, nil
}

func resolveRepoDiskPath(repoRoot, cleanRelPath string) (string, error) {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return "", fmt.Errorf("resolve repo root: %w", err)
	}
	evalRoot := absRoot
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		evalRoot = resolved
	}

	diskPath := filepath.Join(absRoot, filepath.FromSlash(cleanRelPath))
	rel, err := filepath.Rel(absRoot, diskPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes repository root: %q", cleanRelPath)
	}

	// If the file exists on disk, verify symlinks do not escape the repository root (SEC-04).
	if resolved, err := filepath.EvalSymlinks(diskPath); err == nil {
		evalRel, relErr := filepath.Rel(evalRoot, resolved)
		if relErr != nil || evalRel == ".." || strings.HasPrefix(evalRel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("symlink escapes repository root: %q", cleanRelPath)
		}
		return resolved, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect file path: %w", err)
	}

	return diskPath, nil
}

type parsedPorcelain struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Detached bool
	Files    []FileStatus
}

// parsePorcelainV2Z parses NUL-delimited `git status --porcelain=v2 --branch -uall -z` output,
// preserving UTF-8 characters (umlauts), spaces, quotes, and special characters without C-escaping (BUG-06).
func parsePorcelainV2Z(raw []byte) parsedPorcelain {
	res := parsedPorcelain{Files: []FileStatus{}}
	records := bytes.Split(raw, []byte{0})
	for i := 0; i < len(records); i++ {
		rec := string(records[i])
		if rec == "" {
			continue
		}

		switch {
		case strings.HasPrefix(rec, "# branch.head "):
			head := strings.TrimSpace(strings.TrimPrefix(rec, "# branch.head "))
			res.Branch = head
			res.Detached = head == "(detached)"

		case strings.HasPrefix(rec, "# branch.upstream "):
			res.Upstream = strings.TrimSpace(strings.TrimPrefix(rec, "# branch.upstream "))

		case strings.HasPrefix(rec, "# branch.ab "):
			parseBranchAB(strings.TrimPrefix(rec, "# branch.ab "), &res)

		case strings.HasPrefix(rec, "1 "):
			// Ordinary changed entry: `1 XY sub mH mI mW hH hI path`
			parts := strings.SplitN(rec, " ", 9)
			if len(parts) < 9 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			idxChar := string(xy[0])
			workChar := string(xy[1])
			res.Files = append(res.Files, FileStatus{
				Path:     parts[8],
				Index:    idxChar,
				WorkDir:  workChar,
				Staged:   idxChar != ".",
				Unstaged: workChar != ".",
			})

		case strings.HasPrefix(rec, "2 "):
			// Renamed/copied entry with -z: `2 XY sub mH mI mW hH hI Xscore path\0origPath\0`
			parts := strings.SplitN(rec, " ", 10)
			origPath := ""
			if i+1 < len(records) {
				i++
				origPath = string(records[i])
			}
			if len(parts) < 10 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			idxChar := string(xy[0])
			workChar := string(xy[1])
			res.Files = append(res.Files, FileStatus{
				Path:     parts[9],
				OrigPath: origPath,
				Index:    idxChar,
				WorkDir:  workChar,
				Staged:   idxChar != ".",
				Unstaged: workChar != ".",
			})

		case strings.HasPrefix(rec, "u "):
			// Unmerged entry: `u XY sub m1 m2 m3 mW h1 h2 h3 path`
			parts := strings.SplitN(rec, " ", 11)
			if len(parts) < 11 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			res.Files = append(res.Files, FileStatus{
				Path:     parts[10],
				Index:    string(xy[0]),
				WorkDir:  string(xy[1]),
				Staged:   true,
				Unstaged: true,
				Conflict: true,
			})

		case strings.HasPrefix(rec, "? "):
			pathStr := strings.TrimPrefix(rec, "? ")
			res.Files = append(res.Files, FileStatus{
				Path:      pathStr,
				Index:     "?",
				WorkDir:   "?",
				Unstaged:  true,
				Untracked: true,
			})
		}
	}
	return res
}

func parseBranchAB(raw string, res *parsedPorcelain) {
	for _, f := range strings.Fields(raw) {
		if strings.HasPrefix(f, "+") {
			if n, err := strconv.Atoi(strings.TrimPrefix(f, "+")); err == nil {
				res.Ahead = n
			}
		} else if strings.HasPrefix(f, "-") {
			if n, err := strconv.Atoi(strings.TrimPrefix(f, "-")); err == nil {
				res.Behind = n
			}
		}
	}
}

func parsePorcelainV2(output string) parsedPorcelain {
	res := parsedPorcelain{Files: []FileStatus{}}
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "# branch.head "):
			head := strings.TrimSpace(strings.TrimPrefix(line, "# branch.head "))
			res.Branch = head
			res.Detached = head == "(detached)"

		case strings.HasPrefix(line, "# branch.upstream "):
			res.Upstream = strings.TrimSpace(strings.TrimPrefix(line, "# branch.upstream "))

		case strings.HasPrefix(line, "# branch.ab "):
			fields := strings.Fields(strings.TrimPrefix(line, "# branch.ab "))
			for _, f := range fields {
				if strings.HasPrefix(f, "+") {
					if n, err := strconv.Atoi(strings.TrimPrefix(f, "+")); err == nil {
						res.Ahead = n
					}
				} else if strings.HasPrefix(f, "-") {
					if n, err := strconv.Atoi(strings.TrimPrefix(f, "-")); err == nil {
						res.Behind = n
					}
				}
			}

		case strings.HasPrefix(line, "1 "):
			// Ordinary changed entry: `1 XY sub mH mI mW hH hI path`
			parts := strings.SplitN(line, " ", 9)
			if len(parts) < 9 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			idxChar := string(xy[0])
			workChar := string(xy[1])
			res.Files = append(res.Files, FileStatus{
				Path:     parts[8],
				Index:    idxChar,
				WorkDir:  workChar,
				Staged:   idxChar != ".",
				Unstaged: workChar != ".",
			})

		case strings.HasPrefix(line, "2 "):
			// Renamed/copied entry: `2 XY sub mH mI mW hH hI Xscore path\torigPath`
			parts := strings.SplitN(line, " ", 10)
			if len(parts) < 10 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			idxChar := string(xy[0])
			workChar := string(xy[1])
			pathPair := strings.SplitN(parts[9], "\t", 2)
			fs := FileStatus{
				Path:     pathPair[0],
				Index:    idxChar,
				WorkDir:  workChar,
				Staged:   idxChar != ".",
				Unstaged: workChar != ".",
			}
			if len(pathPair) == 2 {
				fs.OrigPath = pathPair[1]
			}
			res.Files = append(res.Files, fs)

		case strings.HasPrefix(line, "u "):
			// Unmerged entry: `u XY sub m1 m2 m3 mW h1 h2 h3 path`
			parts := strings.SplitN(line, " ", 11)
			if len(parts) < 11 || len(parts[1]) < 2 {
				continue
			}
			xy := parts[1]
			res.Files = append(res.Files, FileStatus{
				Path:     parts[10],
				Index:    string(xy[0]),
				WorkDir:  string(xy[1]),
				Staged:   true,
				Unstaged: true,
				Conflict: true,
			})

		case strings.HasPrefix(line, "? "):
			path := strings.TrimPrefix(line, "? ")
			res.Files = append(res.Files, FileStatus{
				Path:      path,
				Index:     "?",
				WorkDir:   "?",
				Unstaged:  true,
				Untracked: true,
			})
		}
	}
	return res
}

func validateRefName(name string) error {
	if name == "" {
		return errors.New("branch name is required")
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("invalid branch name %q: must not start with '-'", name)
	}
	return nil
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx != -1 {
		return s[:idx]
	}
	return s
}

func looksBinary(data []byte) bool {
	limit := min(8000, len(data))
	return bytes.IndexByte(data[:limit], 0) != -1
}
