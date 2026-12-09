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

// DiscoverBrowser locates a headless Edge or Chromium binary across Windows, Linux, WSL2, and macOS.
// If override is non-empty, only that executable path is validated.
func DiscoverBrowser(override string) BrowserStatus {
	override = strings.TrimSpace(override)
	if override != "" {
		if path, ok := existingExecutable(override); ok {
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

func discoverWindowsBrowser() BrowserStatus {
	// 1. PATH lookup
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

	// EdgeCore versioned folder (present on Windows machines even when consumer Edge shortcut is absent).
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

	// WSL2 fallback: discover Windows host Edge/EdgeCore/Chrome binaries mounted under /mnt/c.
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
	sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
	for _, d := range dirs {
		candidate := filepath.Join(edgeCoreDir, d, "msedge.exe")
		if _, ok := existingExecutable(candidate); ok {
			return candidate
		}
	}
	return ""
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

func renderHTMLFileToPDF(ctx context.Context, browser BrowserStatus, htmlPath string, pdfPath string) error {
	if !browser.Found {
		return errors.New("no headless Edge or Chromium browser found; install Microsoft Edge/Chrome or provide a custom browser path")
	}

	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	// Isolated profile dir prevents conflicts with an already-running Edge/Chrome instance.
	profileDir, err := os.MkdirTemp("", "tnotes-pdf-profile-*")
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
		winHTML, err := toWindowsPath(runCtx, absHTML)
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

	args := []string{
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--no-pdf-header-footer",
		"--allow-file-access-from-files",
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

	// Confirm the output file is a non-empty PDF.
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
	slashed := filepath.ToSlash(winPath)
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
