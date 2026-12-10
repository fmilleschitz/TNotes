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
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	localGitTimeout   = 15 * time.Second
	networkGitTimeout = 60 * time.Second
)

// FileStatus represents the working-tree and index status of a single repository path.
type FileStatus struct {
	Path      string `json:"path"`
	OrigPath  string `json:"origPath,omitempty"`
	Index     string `json:"index"`
	WorkDir   string `json:"workDir"`
	Staged    bool   `json:"staged"`
	Unstaged  bool   `json:"unstaged"`
	Untracked bool   `json:"untracked"`
	Conflict  bool   `json:"conflict"`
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
type Runner struct{}

// NewRunner creates a new local git CLI runner.
func NewRunner() *Runner {
	return &Runner{}
}

// Available reports whether a system git binary is reachable on PATH.
func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func (r *Runner) run(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, string, error) {
	if !Available() {
		return "", "", errors.New("git executable not found on PATH")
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
	return stdout.String(), stderr.String(), err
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

	rootOut, _, err := r.run(ctx, repoDir, localGitTimeout, "rev-parse", "--show-toplevel")
	if err != nil {
		// Directory is simply not inside a Git repository.
		return summary, nil
	}
	summary.IsRepo = true
	summary.Root = strings.TrimSpace(rootOut)

	statusOut, stderr, err := r.run(ctx, summary.Root, localGitTimeout, "status", "--porcelain=v2", "--branch", "-uall")
	if err != nil {
		return summary, fmt.Errorf("git status: %w (%s)", err, strings.TrimSpace(stderr))
	}

	parsed := parsePorcelainV2(statusOut)
	summary.Branch = parsed.Branch
	summary.Upstream = parsed.Upstream
	summary.Ahead = parsed.Ahead
	summary.Behind = parsed.Behind
	summary.Detached = parsed.Detached
	summary.Files = parsed.Files
	summary.Clean = len(parsed.Files) == 0

	// Resolve primary remote URL (prefer origin, fallback to first configured remote).
	if urlOut, _, err := r.run(ctx, summary.Root, localGitTimeout, "remote", "get-url", "origin"); err == nil {
		summary.RemoteName = "origin"
		summary.RemoteURL = strings.TrimSpace(urlOut)
	} else if remotesOut, _, rErr := r.run(ctx, summary.Root, localGitTimeout, "remote"); rErr == nil {
		remotes := strings.Fields(remotesOut)
		if len(remotes) > 0 {
			if u, _, uErr := r.run(ctx, summary.Root, localGitTimeout, "remote", "get-url", remotes[0]); uErr == nil {
				summary.RemoteName = remotes[0]
				summary.RemoteURL = strings.TrimSpace(u)
			}
		}
	}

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
	out, stderr, err := r.run(
		ctx,
		repoDir,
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
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "check-ref-format", "--branch", name); err != nil {
		return fmt.Errorf("invalid branch name %q: %s", name, strings.TrimSpace(stderr))
	}
	var args []string
	if checkout {
		args = []string{"checkout", "-b", name}
	} else {
		args = []string{"branch", name}
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, args...); err != nil {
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
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "checkout", name); err != nil {
		return fmt.Errorf("checkout branch %q: %w (%s)", name, err, strings.TrimSpace(stderr))
	}
	return nil
}

// StageFile stages a single file (including deletions or untracked files).
func (r *Runner) StageFile(ctx context.Context, repoDir string, relPath string) error {
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		return errors.New("file path is required")
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "add", "--", relPath); err != nil {
		return fmt.Errorf("stage %q: %w (%s)", relPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// StageAll stages all modified, deleted, and untracked files in the repository.
func (r *Runner) StageAll(ctx context.Context, repoDir string) error {
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "add", "-A"); err != nil {
		return fmt.Errorf("stage all: %w (%s)", err, strings.TrimSpace(stderr))
	}
	return nil
}

// UnstageFile removes a file from the Git staging index while keeping working-tree edits.
func (r *Runner) UnstageFile(ctx context.Context, repoDir string, relPath string) error {
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		return errors.New("file path is required")
	}
	// Check if HEAD exists; on unborn branches, fall back to `git rm --cached`.
	if _, _, headErr := r.run(ctx, repoDir, localGitTimeout, "rev-parse", "--verify", "HEAD"); headErr != nil {
		if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "rm", "--cached", "--", relPath); err != nil {
			return fmt.Errorf("unstage %q: %w (%s)", relPath, err, strings.TrimSpace(stderr))
		}
		return nil
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "reset", "HEAD", "--", relPath); err != nil {
		return fmt.Errorf("unstage %q: %w (%s)", relPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// UnstageAll clears all staged changes from the index.
func (r *Runner) UnstageAll(ctx context.Context, repoDir string) error {
	if _, _, headErr := r.run(ctx, repoDir, localGitTimeout, "rev-parse", "--verify", "HEAD"); headErr != nil {
		if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "rm", "-r", "--cached", "."); err != nil {
			return fmt.Errorf("unstage all: %w (%s)", err, strings.TrimSpace(stderr))
		}
		return nil
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "reset", "HEAD"); err != nil {
		return fmt.Errorf("unstage all: %w (%s)", err, strings.TrimSpace(stderr))
	}
	return nil
}

// DiscardFile reverts unstaged working-tree edits for a tracked file.
func (r *Runner) DiscardFile(ctx context.Context, repoDir string, relPath string) error {
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		return errors.New("file path is required")
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "checkout", "--", relPath); err != nil {
		return fmt.Errorf("discard changes for %q: %w (%s)", relPath, err, strings.TrimSpace(stderr))
	}
	return nil
}

// Commit creates a new Git commit from the current index.
func (r *Runner) Commit(ctx context.Context, repoDir string, message string) (CommitInfo, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return CommitInfo{}, errors.New("commit message is required")
	}
	if _, stderr, err := r.run(ctx, repoDir, localGitTimeout, "commit", "-m", message); err != nil {
		return CommitInfo{}, fmt.Errorf("git commit: %w (%s)", err, strings.TrimSpace(stderr))
	}
	commits, err := r.RecentCommits(ctx, repoDir, 1)
	if err != nil || len(commits) == 0 {
		return CommitInfo{Subject: firstLine(message)}, nil
	}
	return commits[0], nil
}

// Pull fetches and integrates upstream changes for the current branch.
func (r *Runner) Pull(ctx context.Context, repoDir string) (string, error) {
	stdout, stderr, err := r.run(ctx, repoDir, networkGitTimeout, "pull")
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
	args := []string{"push"}
	if setUpstream {
		sum, err := r.Summary(ctx, repoDir)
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
	stdout, stderr, err := r.run(ctx, repoDir, networkGitTimeout, args...)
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
	out, _, err := r.run(
		ctx,
		repoDir,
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
	relPath = filepath.ToSlash(strings.TrimSpace(relPath))
	if relPath == "" {
		return FileDiff{}, errors.New("file path is required")
	}

	rootOut, _, err := r.run(ctx, repoDir, localGitTimeout, "rev-parse", "--show-toplevel")
	if err != nil {
		return FileDiff{}, fmt.Errorf("not a git repository: %w", err)
	}
	repoRoot := strings.TrimSpace(rootOut)

	diff := FileDiff{
		Path:   relPath,
		Staged: staged,
	}

	var origBytes, modBytes []byte
	var origExists, modExists bool

	if staged {
		diff.OriginalLabel = "HEAD"
		diff.ModifiedLabel = "Staged (Index)"
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", "HEAD:"+relPath); err == nil {
			origBytes = b
			origExists = true
		}
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", ":"+relPath); err == nil {
			modBytes = b
			modExists = true
		}
	} else {
		diff.OriginalLabel = "Index / HEAD"
		diff.ModifiedLabel = "Working Tree"
		if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", ":"+relPath); err == nil {
			origBytes = b
			origExists = true
		} else if b, _, err := r.runRaw(ctx, repoRoot, localGitTimeout, "show", "HEAD:"+relPath); err == nil {
			origBytes = b
			origExists = true
		}
		diskPath := filepath.Join(repoRoot, filepath.FromSlash(relPath))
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

type parsedPorcelain struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Detached bool
	Files    []FileStatus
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
