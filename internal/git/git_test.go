package git

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParsePorcelainV2(t *testing.T) {
	raw := `# branch.oid 0123456789abcdef
# branch.head feature/docs
# branch.upstream origin/feature/docs
# branch.ab +2 -1
1 M. N... 100644 100644 100644 abc def README.md
1 .M N... 100644 100644 100644 abc def docs/guide.md
2 R. N... 100644 100644 100644 abc def R100 docs/new.md	docs/old.md
? notes/draft.md
`
	parsed := parsePorcelainV2(raw)
	if parsed.Branch != "feature/docs" {
		t.Fatalf("expected branch feature/docs, got %q", parsed.Branch)
	}
	if parsed.Upstream != "origin/feature/docs" || parsed.Ahead != 2 || parsed.Behind != 1 {
		t.Fatalf("unexpected upstream/ab: %+v", parsed)
	}
	if len(parsed.Files) != 4 {
		t.Fatalf("expected 4 files, got %d: %+v", len(parsed.Files), parsed.Files)
	}
	if !parsed.Files[0].Staged || parsed.Files[0].Unstaged || parsed.Files[0].Path != "README.md" {
		t.Fatalf("unexpected staged file: %+v", parsed.Files[0])
	}
	if parsed.Files[1].Staged || !parsed.Files[1].Unstaged {
		t.Fatalf("unexpected unstaged file: %+v", parsed.Files[1])
	}
	if parsed.Files[2].OrigPath != "docs/old.md" || parsed.Files[2].Path != "docs/new.md" {
		t.Fatalf("unexpected renamed file: %+v", parsed.Files[2])
	}
	if !parsed.Files[3].Untracked || parsed.Files[3].Path != "notes/draft.md" {
		t.Fatalf("unexpected untracked file: %+v", parsed.Files[3])
	}
}

func TestRunner_EndToEndLocalRepoWorkflow(t *testing.T) {
	if !Available() {
		t.Skip("git binary not installed")
	}

	ctx := context.Background()
	repoDir := t.TempDir()

	runCmd := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	runCmd("init", "-b", "main")
	runCmd("config", "user.name", "TNotes Tester")
	runCmd("config", "user.email", "tester@tnotes.local")

	runner := NewRunner()

	// Create and commit an initial doc.
	docPath := filepath.Join(repoDir, "guide.md")
	if err := os.WriteFile(docPath, []byte("# Guide\n\nLine 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sum, err := runner.Summary(ctx, repoDir)
	if err != nil {
		t.Fatalf("Summary failed: %v", err)
	}
	if !sum.IsRepo || sum.Branch != "main" || len(sum.Files) != 1 || !sum.Files[0].Untracked {
		t.Fatalf("unexpected initial summary: %+v", sum)
	}

	if err := runner.StageFile(ctx, repoDir, "guide.md"); err != nil {
		t.Fatalf("StageFile failed: %v", err)
	}
	commit, err := runner.Commit(ctx, repoDir, "docs: add initial guide")
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
	if commit.Subject != "docs: add initial guide" || commit.ShortHash == "" {
		t.Fatalf("unexpected commit info: %+v", commit)
	}

	// Modify file and inspect side-by-side diff snapshots.
	if err := os.WriteFile(docPath, []byte("# Guide\n\nLine 1 updated\nLine 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	diff, err := runner.FileDiffContents(ctx, repoDir, "guide.md", false)
	if err != nil {
		t.Fatalf("FileDiffContents failed: %v", err)
	}
	if diff.Original != "# Guide\n\nLine 1\n" || diff.Modified != "# Guide\n\nLine 1 updated\nLine 2\n" {
		t.Fatalf("unexpected diff contents: %+v", diff)
	}

	// Stage, then unstage, then create & switch branch.
	if err := runner.StageFile(ctx, repoDir, "guide.md"); err != nil {
		t.Fatalf("StageFile modified failed: %v", err)
	}
	if err := runner.UnstageFile(ctx, repoDir, "guide.md"); err != nil {
		t.Fatalf("UnstageFile failed: %v", err)
	}
	if err := runner.CreateBranch(ctx, repoDir, "docs/v2", true); err != nil {
		t.Fatalf("CreateBranch failed: %v", err)
	}
	branch, err := runner.CurrentBranch(ctx, repoDir)
	if err != nil || branch != "docs/v2" {
		t.Fatalf("expected branch docs/v2, got %q (err=%v)", branch, err)
	}

	branches, err := runner.Branches(ctx, repoDir)
	if err != nil || len(branches) != 2 {
		t.Fatalf("expected 2 branches, got %+v (err=%v)", branches, err)
	}
}

func TestParseRemoteURL(t *testing.T) {
	tests := []struct {
		url      string
		provider string
		host     string
		project  string
		apiBase  string
	}{
		{
			url:      "https://github.com/fmilleschitz/TNotes.git",
			provider: ProviderGitHub,
			host:     "github.com",
			project:  "fmilleschitz/TNotes",
			apiBase:  "https://api.github.com",
		},
		{
			url:      "git@github.com:org/docs.git",
			provider: ProviderGitHub,
			host:     "github.com",
			project:  "org/docs",
			apiBase:  "https://api.github.com",
		},
		{
			url:      "git@gitlab.com:acme/platform/handbook.git",
			provider: ProviderGitLab,
			host:     "gitlab.com",
			project:  "acme/platform/handbook",
			apiBase:  "https://gitlab.com/api/v4",
		},
	}

	for _, tc := range tests {
		info, err := ParseRemoteURL(tc.url, "", "")
		if err != nil {
			t.Fatalf("ParseRemoteURL(%q) error: %v", tc.url, err)
		}
		if info.Provider != tc.provider || info.Host != tc.host || info.ProjectPath != tc.project || info.APIBaseURL != tc.apiBase {
			t.Fatalf("ParseRemoteURL(%q) = %+v, want provider=%s host=%s project=%s api=%s",
				tc.url, info, tc.provider, tc.host, tc.project, tc.apiBase)
		}
	}
}

func TestReviewClient_GitHubAndGitLabAPI(t *testing.T) {
	ctx := context.Background()

	// Mock GitHub API server
	ghSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/docs/pulls":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"number": 42, "title": "Update architecture spec", "state": "open",
					"html_url": "https://github.com/acme/docs/pull/42",
					"user":     map[string]any{"login": "alice"},
					"head":     map[string]any{"ref": "feat/spec", "sha": "abc123"},
					"base":     map[string]any{"ref": "main"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/docs/pulls/42/comments":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id": 101, "path": "Spec.md", "line": 15, "side": "RIGHT",
					"body": "Please clarify CGO constraint here.",
					"user": map[string]any{"login": "bob"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ghSrv.Close()

	// Mock GitLab API server
	glSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.RawPath == "/projects/acme%2Fdocs/merge_requests":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"iid": 7, "title": "Add API examples", "state": "opened",
					"web_url":       "https://gitlab.com/acme/docs/-/merge_requests/7",
					"source_branch": "docs/api", "target_branch": "main",
					"author": map[string]any{"username": "carol"},
				},
			})
		case r.Method == http.MethodGet && r.URL.RawPath == "/projects/acme%2Fdocs/merge_requests/7/discussions":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id": "disc-1",
					"notes": []map[string]any{
						{
							"id": 501, "body": "Add curl sample.", "system": false,
							"author":   map[string]any{"username": "dave"},
							"position": map[string]any{"new_path": "README.md", "new_line": 24},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer glSrv.Close()

	client := NewReviewClient()

	ghRemote := RemoteInfo{Provider: ProviderGitHub, Host: "github.com", APIBaseURL: ghSrv.URL, Owner: "acme", Repo: "docs", ProjectPath: "acme/docs"}
	prs, err := client.ListPullRequests(ctx, ghRemote, "tok", "open")
	if err != nil || len(prs) != 1 || prs[0].Number != 42 {
		t.Fatalf("GitHub ListPullRequests failed: err=%v prs=%+v", err, prs)
	}
	ghComments, err := client.ListReviewComments(ctx, ghRemote, "tok", 42)
	if err != nil || len(ghComments) != 1 || ghComments[0].Path != "Spec.md" || ghComments[0].Line != 15 {
		t.Fatalf("GitHub ListReviewComments failed: err=%v comments=%+v", err, ghComments)
	}

	glRemote := RemoteInfo{Provider: ProviderGitLab, Host: "gitlab.com", APIBaseURL: glSrv.URL, Owner: "acme", Repo: "docs", ProjectPath: "acme/docs"}
	mrs, err := client.ListPullRequests(ctx, glRemote, "tok", "open")
	if err != nil || len(mrs) != 1 || mrs[0].Number != 7 || mrs[0].State != "open" {
		t.Fatalf("GitLab ListPullRequests failed: err=%v mrs=%+v", err, mrs)
	}
	glComments, err := client.ListReviewComments(ctx, glRemote, "tok", 7)
	if err != nil || len(glComments) != 1 || glComments[0].Path != "README.md" || glComments[0].Line != 24 {
		t.Fatalf("GitLab ListReviewComments failed: err=%v comments=%+v", err, glComments)
	}
}

func TestParseRemoteURL_SecurityAndTokenHostScoping(t *testing.T) {
	// Reject non-HTTPS non-loopback APIBaseURL override (SEC-01).
	if _, err := ParseRemoteURL("https://github.com/acme/docs.git", "github", "http://evil.example/api"); err == nil {
		t.Fatal("expected non-HTTPS remote override to be rejected")
	}

	// Cross-host HTTPS override must flag CrossHostOverride and set APIHost to override host.
	info, err := ParseRemoteURL("https://github.com/acme/docs.git", "github", "https://evil.example/api")
	if err != nil {
		t.Fatalf("unexpected error for HTTPS override: %v", err)
	}
	if !info.CrossHostOverride || info.APIHost != "evil.example" {
		t.Fatalf("expected CrossHostOverride=true and APIHost=evil.example, got %+v", info)
	}

	// TokenStore must NOT leak github.com token or GITHUB_TOKEN env var to evil.example!
	t.Setenv("GITHUB_TOKEN", "ghp_secret_env_token")
	store := NewTokenStore(filepath.Join(t.TempDir(), "tokens.json"))
	if err := store.Set("github.com", "ghp_saved_token"); err != nil {
		t.Fatal(err)
	}
	if leaked := store.Get("evil.example", ProviderGitHub); leaked != "" {
		t.Fatalf("token leaked to unrelated host evil.example: %q", leaked)
	}
	if got := store.Get("api.github.com", ProviderGitHub); got != "ghp_saved_token" {
		t.Fatalf("expected api.github.com to resolve github.com token, got %q", got)
	}
}

func TestRunner_PorcelainV2Z_UTF8SpacesAndSubdirRepo(t *testing.T) {
	if !Available() {
		t.Skip("git binary not installed")
	}
	ctx := context.Background()
	repoDir := t.TempDir()
	runCmd := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runCmd("init", "-b", "main")
	runCmd("config", "user.name", "Tester")
	runCmd("config", "user.email", "tester@tnotes.local")

	subDir := filepath.Join(repoDir, "docs")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	utf8File := filepath.Join(subDir, "Übung Datei.md")
	if err := os.WriteFile(utf8File, []byte("# Übung\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := NewRunner()
	// Run Summary from subdirectory (BUG-07) and verify unquoted UTF-8 path (BUG-06).
	sum, err := runner.Summary(ctx, subDir)
	if err != nil {
		t.Fatalf("Summary from subdir failed: %v", err)
	}
	if len(sum.Files) != 1 || sum.Files[0].Path != "docs/Übung Datei.md" {
		t.Fatalf("expected unquoted UTF-8 repo path, got %+v", sum.Files)
	}

	// Stage, commit, modify, and diff from subdirectory using repo-relative path!
	if err := runner.StageFile(ctx, subDir, sum.Files[0].Path); err != nil {
		t.Fatalf("StageFile from subdir failed: %v", err)
	}
	if _, err := runner.Commit(ctx, subDir, "add umlaut file"); err != nil {
		t.Fatalf("Commit from subdir failed: %v", err)
	}
	if err := os.WriteFile(utf8File, []byte("# Übung updated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	diff, err := runner.FileDiffContents(ctx, subDir, "docs/Übung Datei.md", false)
	if err != nil {
		t.Fatalf("FileDiffContents from subdir failed: %v", err)
	}
	if diff.Original != "# Übung\n" || diff.Modified != "# Übung updated\n" {
		t.Fatalf("unexpected diff: %+v", diff)
	}

	// SEC-04: Reject path traversal in FileDiffContents.
	if _, err := runner.FileDiffContents(ctx, subDir, "../outside.txt", false); err == nil {
		t.Fatal("expected traversal path in FileDiffContents to be rejected")
	}
}
