// Package updater implements a pure-Go auto-updater that checks a JSON release manifest
// for newer semantic versions and strictly verifies the SHA-256 checksum of downloaded artifacts.
package updater

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// CurrentVersion is injected at release build time via -ldflags.
var CurrentVersion = "0.4.0"

// DefaultManifestURL points to the latest release manifest JSON.
var DefaultManifestURL = "https://github.com/fmilleschitz/TNotes/releases/latest/download/manifest.json"

var (
	ErrNoArtifactForPlatform = errors.New("release manifest contains no artifact for this platform")
	ErrChecksumMismatch      = errors.New("downloaded update failed SHA-256 checksum verification")
)

// Artifact describes a single downloadable platform release artifact and its expected SHA-256 digest.
type Artifact struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size,omitempty"`
	Kind   string `json:"kind,omitempty"` // e.g. "nsis", "exe", "binary"
}

// ReleaseManifest is the JSON schema published alongside each release.
type ReleaseManifest struct {
	Version      string              `json:"version"`
	PublishedAt  string              `json:"publishedAt,omitempty"`
	ReleaseNotes string              `json:"releaseNotes,omitempty"`
	Artifacts    map[string]Artifact `json:"artifacts"`
}

// UpdateCheckResult summarizes whether a newer release is available for the current OS/arch.
type UpdateCheckResult struct {
	CurrentVersion  string    `json:"currentVersion"`
	LatestVersion   string    `json:"latestVersion"`
	UpdateAvailable bool      `json:"updateAvailable"`
	Platform        string    `json:"platform"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	ReleaseNotes    string    `json:"releaseNotes,omitempty"`
	ManifestURL     string    `json:"manifestUrl"`
	Artifact        *Artifact `json:"artifact,omitempty"`
}

// DownloadResult describes a downloaded and SHA-256-verified update package on disk.
type DownloadResult struct {
	Version  string `json:"version"`
	FilePath string `json:"filePath"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Verified bool   `json:"verified"`
}

// Client checks release manifests and downloads SHA-256 verified update binaries/installers.
type Client struct {
	httpClient     *http.Client
	currentVersion string
	platform       string
}

// NewClient constructs a Client using CurrentVersion and runtime.GOOS/runtime.GOARCH.
func NewClient() *Client {
	return &Client{
		httpClient:     &http.Client{Timeout: 60 * time.Second},
		currentVersion: CurrentVersion,
		platform:       runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// CheckForUpdate fetches manifestURL and compares its semantic version against the running build.
func (c *Client) CheckForUpdate(ctx context.Context, manifestURL string) (UpdateCheckResult, error) {
	manifestURL = strings.TrimSpace(manifestURL)
	if manifestURL == "" {
		manifestURL = DefaultManifestURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return UpdateCheckResult{}, fmt.Errorf("create manifest request: %w", err)
	}
	req.Header.Set("User-Agent", "TNotes-Updater/"+c.currentVersion)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return UpdateCheckResult{}, fmt.Errorf("fetch release manifest: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return UpdateCheckResult{}, fmt.Errorf("manifest server returned HTTP %d", resp.StatusCode)
	}

	var manifest ReleaseManifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&manifest); err != nil {
		return UpdateCheckResult{}, fmt.Errorf("decode release manifest: %w", err)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return UpdateCheckResult{}, errors.New("release manifest missing version")
	}

	res := UpdateCheckResult{
		CurrentVersion:  c.currentVersion,
		LatestVersion:   strings.TrimPrefix(strings.TrimSpace(manifest.Version), "v"),
		UpdateAvailable: CompareVersions(manifest.Version, c.currentVersion) > 0,
		Platform:        c.platform,
		PublishedAt:     manifest.PublishedAt,
		ReleaseNotes:    manifest.ReleaseNotes,
		ManifestURL:     manifestURL,
	}
	if art, ok := manifest.Artifacts[c.platform]; ok {
		artCopy := art
		res.Artifact = &artCopy
	}
	return res, nil
}

// DownloadAndVerify downloads the update artifact for the current platform into destDir
// and enforces a strict constant-time SHA-256 verification before keeping the file on disk.
func (c *Client) DownloadAndVerify(ctx context.Context, manifestURL string, destDir string) (DownloadResult, error) {
	check, err := c.CheckForUpdate(ctx, manifestURL)
	if err != nil {
		return DownloadResult{}, err
	}
	if check.Artifact == nil || strings.TrimSpace(check.Artifact.URL) == "" {
		return DownloadResult{}, fmt.Errorf("%w (%s)", ErrNoArtifactForPlatform, c.platform)
	}
	expectedHash := strings.ToLower(strings.TrimSpace(check.Artifact.SHA256))
	if len(expectedHash) != 64 {
		return DownloadResult{}, errors.New("release manifest artifact is missing a valid 64-char SHA-256 digest")
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return DownloadResult{}, fmt.Errorf("create updates dir: %w", err)
	}

	fileName := artifactFilename(check.Artifact.URL, check.LatestVersion)
	finalPath := filepath.Join(destDir, fileName)
	tmpPath := finalPath + ".part"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, check.Artifact.URL, nil)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("create artifact request: %w", err)
	}
	req.Header.Set("User-Agent", "TNotes-Updater/"+c.currentVersion)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("download update artifact: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return DownloadResult{}, fmt.Errorf("artifact server returned HTTP %d", resp.StatusCode)
	}

	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("create temp download file: %w", err)
	}

	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(outFile, hasher), resp.Body)
	closeErr := outFile.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("stream update artifact: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("close downloaded file: %w", closeErr)
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) != 1 {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("%w: expected %s, got %s", ErrChecksumMismatch, expectedHash, actualHash)
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("finalize verified update: %w", err)
	}

	return DownloadResult{
		Version:  check.LatestVersion,
		FilePath: finalPath,
		SHA256:   actualHash,
		Size:     written,
		Verified: true,
	}, nil
}

// ComputeFileSHA256 computes the lowercase hex SHA-256 checksum of filePath.
func ComputeFileSHA256(filePath string) (string, int64, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// CompareVersions compares two SemVer strings (e.g. "v0.5.0" vs "0.4.0").
// Returns 1 if a > b, -1 if a < b, and 0 if equal.
func CompareVersions(a, b string) int {
	pa := parseSemVer(a)
	pb := parseSemVer(b)
	for i := 0; i < 3; i++ {
		if pa.nums[i] != pb.nums[i] {
			if pa.nums[i] > pb.nums[i] {
				return 1
			}
			return -1
		}
	}
	// Release > prerelease (e.g. 1.0.0 > 1.0.0-rc.1)
	if pa.pre == pb.pre {
		return 0
	}
	if pa.pre == "" {
		return 1
	}
	if pb.pre == "" {
		return -1
	}
	return strings.Compare(pa.pre, pb.pre)
}

type semVer struct {
	nums [3]int
	pre  string
}

func parseSemVer(raw string) semVer {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if plusIdx := strings.IndexByte(s, '+'); plusIdx != -1 {
		s = s[:plusIdx]
	}
	var pre string
	if dashIdx := strings.IndexByte(s, '-'); dashIdx != -1 {
		pre = s[dashIdx+1:]
		s = s[:dashIdx]
	}
	parts := strings.Split(s, ".")
	var nums [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			nums[i] = n
		}
	}
	return semVer{nums: nums, pre: pre}
}

func artifactFilename(rawURL string, version string) string {
	if u, err := url.Parse(rawURL); err == nil {
		base := filepath.Base(u.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}
	return fmt.Sprintf("TNotes-%s.bin", version)
}
