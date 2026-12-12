package export

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BrowserStatus describes the headless Chromium/Edge executable discovered for PDF export.
type BrowserStatus struct {
	Found        bool   `json:"found"`
	Path         string `json:"path"`
	Name         string `json:"name"`
	IsWSLWindows bool   `json:"isWslWindows,omitempty"`
}

var allowedBrowserNames = map[string]bool{
	"msedge":               true,
	"msedge.exe":           true,
	"microsoft-edge":       true,
	"microsoft-edge-stable": true,
	"microsoft edge":       true,
	"chrome":               true,
	"chrome.exe":           true,
	"google-chrome":        true,
	"google-chrome-stable": true,
	"google chrome":        true,
	"chromium":             true,
	"chromium-browser":     true,
	"brave":                true,
	"brave.exe":            true,
	"brave-browser":        true,
}

// DiscoverBrowser locates a headless Edge or Chromium binary across Windows, Linux, WSL2, and macOS.
// If override is non-empty, it must resolve to an existing executable matching a supported Chromium/Edge browser name.
func DiscoverBrowser(override string) BrowserStatus {
	override = strings.TrimSpace(override)
	if override != "" {
		if path, ok := existingExecutable(override); ok && isSupportedBrowserBinary(path) {
			return BrowserStatus{
				Found:        true,
				Path:         path,
				Name:         filepath.Base(path),
				IsWSLWindows: runtime.GOOS == "linux" && strings.HasSuffix(strings.ToLower(path), ".exe"),
			}
		}
		return BrowserStatus{Found: false}
	}

	switch runtime.GOOS {
	case "windows":
		return discoverWindowsBrowser()
	case "darwin":
		return discoverDarwinBrowser()
	default:
		return discoverLinuxBrowser()
	}
}

func isSupportedBrowserBinary(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return allowedBrowserNames[base]
}

func discoverWindowsBrowser() BrowserStatus {
	for _, name := range []string{"msedge.exe", "chrome.exe", "brave.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return BrowserStatus{Found: true, Path: p, Name: filepath.Base(p)}
		}
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	if localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, `Microsoft\Edge\Application\msedge.exe`))
	}

	if edgeCore := latestEdgeCoreExe(`C:\Program Files (x86)\Microsoft\EdgeCore`); edgeCore != "" {
		candidates = append(candidates, edgeCore)
	}
	if edgeCore := latestEdgeCoreExe(`C:\Program Files\Microsoft\EdgeCore`); edgeCore != "" {
		candidates = append(candidates, edgeCore)
	}

	candidates = append(candidates,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files\BraveSoftware\Brave-Browser\Application\brave.exe`,
	)
	if localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, `Google\Chrome\Application\chrome.exe`))
	}

	for _, c := range candidates {
		if p, ok := existingExecutable(c); ok {
			return BrowserStatus{Found: true, Path: p, Name: filepath.Base(p)}
		}
	}
	return BrowserStatus{Found: false}
}

func discoverLinuxBrowser() BrowserStatus {
	for _, name := range []string{
		"microsoft-edge",
		"microsoft-edge-stable",
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"brave-browser",
	} {
		if p, err := exec.LookPath(name); err == nil {
			return BrowserStatus{Found: true, Path: p, Name: filepath.Base(p)}
		}
	}

	if isWSL() {
		wslCandidates := []string{
			"/mnt/c/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
			"/mnt/c/Program Files/Microsoft/Edge/Application/msedge.exe",
		}
		if edgeCore := latestEdgeCoreExe("/mnt/c/Program Files (x86)/Microsoft/EdgeCore"); edgeCore != "" {
			wslCandidates = append(wslCandidates, edgeCore)
		}
		wslCandidates = append(wslCandidates,
			"/mnt/c/Program Files/Google/Chrome/Application/chrome.exe",
			"/mnt/c/Program Files (x86)/Google/Chrome/Application/chrome.exe",
		)
		for _, c := range wslCandidates {
			if p, ok := existingExecutable(c); ok {
				return BrowserStatus{
					Found:        true,
					Path:         p,
					Name:         filepath.Base(p) + " (Windows host)",
					IsWSLWindows: true,
				}
			}
		}
	}

	return BrowserStatus{Found: false}
}

func discoverDarwinBrowser() BrowserStatus {
	candidates := []string{
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	}
	for _, c := range candidates {
		if p, ok := existingExecutable(c); ok {
			return BrowserStatus{Found: true, Path: p, Name: filepath.Base(p)}
		}
	}
	return BrowserStatus{Found: false}
}

func latestEdgeCoreExe(edgeCoreDir string) string {
	entries, err := os.ReadDir(edgeCoreDir)
	if err != nil {
		return ""
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		return compareDottedVersion(dirs[i], dirs[j]) > 0
	})
	for _, d := range dirs {
		candidate := filepath.Join(edgeCoreDir, d, "msedge.exe")
		if _, ok := existingExecutable(candidate); ok {
			return candidate
		}
	}
	return ""
}

func compareDottedVersion(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	limit := max(len(pa), len(pb))
	for i := 0; i < limit; i++ {
		var va, vb int
		if i < len(pa) {
			va, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			vb, _ = strconv.Atoi(pb[i])
		}
		if va != vb {
			if va > vb {
				return 1
			}
			return -1
		}
	}
	return strings.Compare(a, b)
}

func existingExecutable(path string) (string, bool) {
	if p, err := exec.LookPath(path); err == nil {
		return p, true
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	return path, true
}

func isWSL() bool {
	raw, err := os.ReadFile("/proc/version")
	if err != nil {
		return false
	}
	lower := strings.ToLower(string(raw))
	return strings.Contains(lower, "microsoft") || strings.Contains(lower, "wsl")
}

// wslWindowsTempBase returns a Windows-native mounted directory (/mnt/c/...) for temp files
// so Windows Edge/Chrome does not fail creating profile locks over 9P UNC paths.
func wslWindowsTempBase() string {
	candidates := []string{
		"/mnt/c/Windows/Temp",
	}
	if entries, err := os.ReadDir("/mnt/c/Users"); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			p := filepath.Join("/mnt/c/Users", e.Name(), "AppData", "Local", "Temp")
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				candidates = append([]string{p}, candidates...)
			}
		}
	}
	for _, dir := range candidates {
		if testDir, err := os.MkdirTemp(dir, "tnotes-probe-*"); err == nil {
			_ = os.RemoveAll(testDir)
			return dir
		}
	}
	return ""
}

func renderHTMLFileToPDF(ctx context.Context, browser BrowserStatus, htmlPath string, pdfPath string) error {
	if !browser.Found {
		return errors.New("no headless Edge or Chromium browser found; install Microsoft Edge/Chrome or provide a custom browser path")
	}

	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	tempBase := ""
	if browser.IsWSLWindows {
		tempBase = wslWindowsTempBase()
	}

	profileDir, err := os.MkdirTemp(tempBase, "tnotes-pdf-profile-*")
	if err != nil {
		return fmt.Errorf("create temp browser profile: %w", err)
	}
	defer func() { _ = os.RemoveAll(profileDir) }()

	absHTML, err := filepath.Abs(htmlPath)
	if err != nil {
		return fmt.Errorf("resolve html path: %w", err)
	}
	absPDF, err := filepath.Abs(pdfPath)
	if err != nil {
		return fmt.Errorf("resolve pdf path: %w", err)
	}

	argPDF := absPDF
	argProfile := profileDir
	argURL := pathToFileURL(absHTML)

	if browser.IsWSLWindows {
		// Copy HTML into tempBase if it lives on Linux FS so Windows Edge reads a native drive path.
		workHTML := absHTML
		if tempBase != "" && !strings.HasPrefix(absHTML, "/mnt/") {
			copied := filepath.Join(profileDir, "document.html")
			if raw, rErr := os.ReadFile(absHTML); rErr == nil && os.WriteFile(copied, raw, 0o600) == nil {
				workHTML = copied
			}
		}
		winHTML, err := toWindowsPath(runCtx, workHTML)
		if err != nil {
			return fmt.Errorf("convert html path for Windows browser: %w", err)
		}
		winPDF, err := toWindowsPath(runCtx, absPDF)
		if err != nil {
			return fmt.Errorf("convert pdf path for Windows browser: %w", err)
		}
		winProfile, err := toWindowsPath(runCtx, profileDir)
		if err != nil {
			return fmt.Errorf("convert profile path for Windows browser: %w", err)
		}
		argPDF = winPDF
		argProfile = winProfile
		argURL = windowsPathToFileURL(winHTML)
	}

	// Security hardened flags: NO --allow-file-access-from-files, network isolated via host-resolver-rules.
	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--host-resolver-rules=MAP * ~NOTFOUND",
		"--no-pdf-header-footer",
		"--run-all-compositor-stages-before-draw",
		"--virtual-time-budget=4000",
		"--user-data-dir=" + argProfile,
		"--print-to-pdf=" + argPDF,
		argURL,
	}

	cmd := exec.CommandContext(runCtx, browser.Path, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("headless browser (%s) failed: %w\n%s", browser.Name, err, strings.TrimSpace(string(output)))
	}

	head := make([]byte, 5)
	f, err := os.Open(absPDF)
	if err != nil {
		return fmt.Errorf("PDF output missing at %q after browser run: %w", absPDF, err)
	}
	n, _ := f.Read(head)
	_ = f.Close()
	if n < 5 || string(head) != "%PDF-" {
		return fmt.Errorf("file generated at %q is not a valid PDF document", absPDF)
	}

	return nil
}

func pathToFileURL(absPath string) string {
	if runtime.GOOS == "windows" {
		return windowsPathToFileURL(absPath)
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(absPath)}
	return u.String()
}

func windowsPathToFileURL(winPath string) string {
	slashed := strings.ReplaceAll(winPath, "\\", "/")
	if strings.HasPrefix(slashed, "//") {
		// UNC path: \\host\share\file -> file://host/share/file
		trimmed := strings.TrimPrefix(slashed, "//")
		parts := strings.SplitN(trimmed, "/", 2)
		if len(parts) == 2 {
			u := url.URL{Scheme: "file", Host: parts[0], Path: "/" + parts[1]}
			return u.String()
		}
	}
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	u := url.URL{Scheme: "file", Path: slashed}
	return u.String()
}

func toWindowsPath(ctx context.Context, linuxPath string) (string, error) {
	out, err := exec.CommandContext(ctx, "wslpath", "-w", linuxPath).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
