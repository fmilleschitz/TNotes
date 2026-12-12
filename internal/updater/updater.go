// Package updater implements a pure-Go auto-updater that checks a JSON release manifest
// for newer semantic versions and strictly verifies the SHA-256 checksum of downloaded artifacts.
package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const maxArtifactBytes int64 = 250 << 20 // 250 MiB upper bound on downloaded update artifacts (SEC-06).

// CurrentVersion is injected at release build time via -ldflags.
var CurrentVersion = "0.4.0"

// DefaultManifestURL points to the latest release manifest JSON.
var DefaultManifestURL = "https://github.com/fmilleschitz/TNotes/releases/latest/download/manifest.json"

var (
	ErrNoArtifactForPlatform    = errors.New("release manifest contains no artifact for this platform")
	ErrChecksumMismatch         = errors.New("downloaded update failed SHA-256 checksum verification")
	ErrInsecureURL              = errors.New("update URL must use HTTPS (HTTP is permitted only for loopback hosts)")
	ErrInvalidManifestSignature = errors.New("release manifest Ed25519 signature verification failed")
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
	// Signature is an optional Base64 Ed25519 signature over the canonical unsigned manifest JSON.
	Signature string `json:"signature,omitempty"`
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
	pubKey         ed25519.PublicKey
}

// NewClient constructs a Client using CurrentVersion and runtime.GOOS/runtime.GOARCH.
// Transport timeouts protect dial/TLS/headers without aborting large artifact downloads on slow links (BUG-12.2).
func NewClient() *Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 2 * time.Second,
	}
	return &Client{
		httpClient: &http.Client{
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("stopped after 10 redirects")
				}
				return validateUpdateURL(req.URL.String())
			},
		},
		currentVersion: CurrentVersion,
		platform:       runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// SetPublicKey configures an optional Ed25519 public key used to verify signed release manifests.
func (c *Client) SetPublicKey(pub ed25519.PublicKey) {
	if len(pub) == ed25519.PublicKeySize {
		c.pubKey = append(ed25519.PublicKey(nil), pub...)
	}
}

// SignManifest computes and sets the Ed25519 Signature field over the canonical unsigned manifest JSON.
func SignManifest(priv ed25519.PrivateKey, m *ReleaseManifest) error {
	if len(priv) != ed25519.PrivateKeySize {
		return errors.New("invalid Ed25519 private key")
	}
	canonical, err := canonicalManifestBytes(*m)
	if err != nil {
		return err
	}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, canonical))
	return nil
}

// VerifyManifestSignature verifies m.Signature against pub.
func VerifyManifestSignature(pub ed25519.PublicKey, m ReleaseManifest) error {
	if len(pub) != ed25519.PublicKeySize || strings.TrimSpace(m.Signature) == "" {
		return ErrInvalidManifestSignature
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(m.Signature))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ErrInvalidManifestSignature
	}
	canonical, err := canonicalManifestBytes(m)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, canonical, sig) {
		return ErrInvalidManifestSignature
	}
	return nil
}

func canonicalManifestBytes(m ReleaseManifest) ([]byte, error) {
	m.Signature = ""
	return json.Marshal(m)
}

// CheckForUpdate fetches manifestURL and compares its semantic version against the running build.
func (c *Client) CheckForUpdate(ctx context.Context, manifestURL string) (UpdateCheckResult, error) {
	manifestURL = strings.TrimSpace(manifestURL)
	if manifestURL == "" {
		manifestURL = DefaultManifestURL
	}
	if err := validateUpdateURL(manifestURL); err != nil {
		return UpdateCheckResult{}, err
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
	// If the client is pinned to an Ed25519 release key, verify signature strictly.
	if len(c.pubKey) == ed25519.PublicKeySize && strings.TrimSpace(manifest.Signature) != "" {
		if err := VerifyManifestSignature(c.pubKey, manifest); err != nil {
			return UpdateCheckResult{}, err
		}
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
	if err := validateUpdateURL(check.Artifact.URL); err != nil {
		return DownloadResult{}, fmt.Errorf("artifact URL rejected: %w", err)
	}
	expectedHash := strings.ToLower(strings.TrimSpace(check.Artifact.SHA256))
	if len(expectedHash) != 64 {
		return DownloadResult{}, errors.New("release manifest artifact is missing a valid 64-char SHA-256 digest")
	}
	if check.Artifact.Size > maxArtifactBytes {
		return DownloadResult{}, fmt.Errorf("artifact size %d exceeds maximum allowed %d bytes", check.Artifact.Size, maxArtifactBytes)
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return DownloadResult{}, fmt.Errorf("create updates dir: %w", err)
	}

	fileName, err := artifactFilename(check.Artifact.URL, check.LatestVersion)
	if err != nil {
		return DownloadResult{}, err
	}
	finalPath := filepath.Join(destDir, fileName)
	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("resolve updates dir: %w", err)
	}
	absFinal, err := filepath.Abs(finalPath)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("resolve artifact path: %w", err)
	}
	rel, relErr := filepath.Rel(absDest, absFinal)
	if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.ContainsRune(rel, filepath.Separator) {
		return DownloadResult{}, errors.New("artifact filename escapes updates directory")
	}
	tmpPath := absFinal + ".part"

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
	limited := io.LimitReader(resp.Body, maxArtifactBytes+1)
	written, copyErr := io.Copy(io.MultiWriter(outFile, hasher), limited)
	closeErr := outFile.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("stream update artifact: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("close downloaded file: %w", closeErr)
	}
	if written > maxArtifactBytes {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("downloaded artifact exceeded maximum allowed size (%d bytes)", maxArtifactBytes)
	}
	if check.Artifact.Size > 0 && written != check.Artifact.Size {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("downloaded artifact size mismatch: expected %d bytes, got %d", check.Artifact.Size, written)
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) != 1 {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("%w: expected %s, got %s", ErrChecksumMismatch, expectedHash, actualHash)
	}

	if err := os.Rename(tmpPath, absFinal); err != nil {
		_ = os.Remove(tmpPath)
		return DownloadResult{}, fmt.Errorf("finalize verified update: %w", err)
	}

	return DownloadResult{
		Version:  check.LatestVersion,
		FilePath: absFinal,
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
	return comparePrerelease(pa.pre, pb.pre)
}

// comparePrerelease implements SemVer 2.0.0 §11.4 dot-separated prerelease precedence
// (numeric identifiers compared numerically so rc.10 > rc.2).
func comparePrerelease(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] == pb[i] {
			continue
		}
		na, errA := strconv.Atoi(pa[i])
		nb, errB := strconv.Atoi(pb[i])
		aIsNum := errA == nil && isAllDigits(pa[i])
		bIsNum := errB == nil && isAllDigits(pb[i])
		switch {
		case aIsNum && bIsNum:
			if na > nb {
				return 1
			}
			return -1
		case aIsNum != bIsNum:
			// SemVer 2.0.0 §11.4.3: numeric identifiers always have lower precedence than non-numeric.
			if aIsNum {
				return -1
			}
			return 1
		default:
			return strings.Compare(pa[i], pb[i])
		}
	}
	if len(pa) > len(pb) {
		return 1
	}
	if len(pa) < len(pb) {
		return -1
	}
	return 0
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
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

func validateUpdateURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid update URL: %q", rawURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "https" {
		return nil
	}
	if scheme == "http" {
		host := strings.ToLower(u.Hostname())
		if host == "127.0.0.1" || host == "localhost" || host == "::1" {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrInsecureURL, rawURL)
}

func artifactFilename(rawURL string, version string) (string, error) {
	if u, err := url.Parse(rawURL); err == nil {
		base := path.Base(u.Path)
		if base != "" && base != "." && base != "/" && base != ".." &&
			!strings.ContainsAny(base, `/\`) && !strings.Contains(base, "..") && isSafeFilename(base) {
			return base, nil
		}
	}
	safeVer := sanitizeVersionForFile(version)
	if safeVer == "" {
		return "", errors.New("unable to derive safe artifact filename")
	}
	return fmt.Sprintf("TNotes-%s.bin", safeVer), nil
}

func isSafeFilename(name string) bool {
	if len(name) == 0 || len(name) > 180 {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func sanitizeVersionForFile(v string) string {
	var b strings.Builder
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
