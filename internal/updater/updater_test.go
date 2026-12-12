package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.5.0", "0.4.0", 1},
		{"0.4.0", "v0.4.0", 0},
		{"0.4.0", "0.4.1", -1},
		{"1.0.0", "1.0.0-rc.1", 1},
		{"1.0.0-beta.1", "1.0.0-beta.2", -1},
		{"1.0.0-rc.10", "1.0.0-rc.2", 1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestUpdater_SecurityRejectsPlainHTTPNonLoopback(t *testing.T) {
	client := NewClient()
	if _, err := client.CheckForUpdate(context.Background(), "http://evil.example/manifest.json"); !errors.Is(err, ErrInsecureURL) {
		t.Fatalf("expected ErrInsecureURL for non-loopback HTTP manifest, got %v", err)
	}
	name, err := artifactFilename("https://example.com/releases/..%2Fevil.exe", "0.5.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name == "..%2Fevil.exe" || name == "../evil.exe" {
		t.Fatalf("unsafe filename allowed: %q", name)
	}
}

func TestUpdater_CheckDownloadAndSHA256Verification(t *testing.T) {
	ctx := context.Background()
	binaryPayload := []byte("fake-tnotes-installer-executable-bytes")
	sum := sha256.Sum256(binaryPayload)
	goodHash := hex.EncodeToString(sum[:])

	var srvURL string
	serveHash := goodHash

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			manifest := ReleaseManifest{
				Version:      "0.5.0",
				PublishedAt:  "2026-12-20T12:00:00Z",
				ReleaseNotes: "Milestone 4 Release",
				Artifacts: map[string]Artifact{
					"windows/amd64": {
						URL:    srvURL + "/TNotes-amd64-installer.exe",
						SHA256: serveHash,
						Size:   int64(len(binaryPayload)),
						Kind:   "nsis",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(manifest)
		case "/TNotes-amd64-installer.exe":
			_, _ = w.Write(binaryPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	client := &Client{
		httpClient:     srv.Client(),
		currentVersion: "0.4.0",
		platform:       "windows/amd64",
	}

	// 1. Check detects newer version 0.5.0 > 0.4.0
	check, err := client.CheckForUpdate(ctx, srv.URL+"/manifest.json")
	if err != nil {
		t.Fatalf("CheckForUpdate failed: %v", err)
	}
	if !check.UpdateAvailable || check.LatestVersion != "0.5.0" || check.Artifact == nil {
		t.Fatalf("unexpected check result: %+v", check)
	}

	// 2. Download succeeds and verifies SHA-256
	destDir := t.TempDir()
	res, err := client.DownloadAndVerify(ctx, srv.URL+"/manifest.json", destDir)
	if err != nil {
		t.Fatalf("DownloadAndVerify valid artifact failed: %v", err)
	}
	if !res.Verified || res.SHA256 != goodHash {
		t.Fatalf("unexpected download result: %+v", res)
	}
	if _, err := os.Stat(res.FilePath); err != nil {
		t.Fatalf("verified update file missing: %v", err)
	}

	// 3. Tampered checksum -> MUST fail with ErrChecksumMismatch and delete temp file!
	serveHash = "0000000000000000000000000000000000000000000000000000000000000000"
	badDir := t.TempDir()
	if _, err := client.DownloadAndVerify(ctx, srv.URL+"/manifest.json", badDir); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("expected ErrChecksumMismatch, got %v", err)
	}
	if entries, _ := os.ReadDir(badDir); len(entries) != 0 {
		t.Fatalf("expected no unverified files left in %q, found %d", badDir, len(entries))
	}

	// 4. ComputeFileSHA256 helper check
	computed, size, err := ComputeFileSHA256(filepath.Join(destDir, "TNotes-amd64-installer.exe"))
	if err != nil || computed != goodHash || size != int64(len(binaryPayload)) {
		t.Fatalf("ComputeFileSHA256 mismatch: hash=%s size=%d err=%v", computed, size, err)
	}
}
