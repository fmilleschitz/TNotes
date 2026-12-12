package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fmilleschitz/TNotes/internal/license"
	"github.com/fmilleschitz/TNotes/internal/updater"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// AppVersionInfo describes the running TNotes release version and update manifest defaults.
type AppVersionInfo struct {
	Version            string `json:"version"`
	Platform           string `json:"platform"`
	DefaultManifestURL string `json:"defaultManifestUrl"`
}

// --- Milestone 4: Offline Ed25519 Enterprise Licensing ---

// GetLicenseStatus verifies the installed license file completely offline.
func (a *App) GetLicenseStatus() license.Status {
	if a.licenseStore == nil {
		return license.Status{Mode: license.ModeCommunity, Features: []string{}}
	}
	return a.licenseStore.Status()
}

// ImportLicenseDialog opens a native OS file picker for a `.tnotes-license` file,
// verifies its Ed25519 signature and expiry offline, and installs it locally.
func (a *App) ImportLicenseDialog() (license.Status, error) {
	if a.ctx == nil {
		return a.GetLicenseStatus(), errors.New("application context not initialized")
	}
	selected, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Import TNotes Enterprise License",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "TNotes License (*.tnotes-license; *.json)", Pattern: "*.tnotes-license;*.json"},
		},
	})
	if err != nil {
		return a.GetLicenseStatus(), fmt.Errorf("open license dialog: %w", err)
	}
	if strings.TrimSpace(selected) == "" {
		return a.GetLicenseStatus(), nil
	}
	raw, err := os.ReadFile(selected)
	if err != nil {
		return a.GetLicenseStatus(), fmt.Errorf("read license file: %w", err)
	}
	return a.InstallLicenseText(string(raw))
}

// InstallLicenseText validates signed Ed25519 license JSON offline and persists it if valid.
func (a *App) InstallLicenseText(raw string) (license.Status, error) {
	if a.licenseStore == nil {
		return license.Status{Mode: license.ModeInvalid, Features: []string{}}, errors.New("license store not initialized")
	}
	return a.licenseStore.Install([]byte(strings.TrimSpace(raw)))
}

// RemoveLicense removes the locally installed enterprise license file.
func (a *App) RemoveLicense() (license.Status, error) {
	if a.licenseStore == nil {
		return license.Status{Mode: license.ModeCommunity, Features: []string{}}, nil
	}
	return a.licenseStore.Remove()
}

// --- Milestone 4: SHA-256 Verified Auto-Updater ---

// GetAppVersion returns the compiled app version, OS/arch platform, and default manifest URL.
func (a *App) GetAppVersion() AppVersionInfo {
	return AppVersionInfo{
		Version:            updater.CurrentVersion,
		Platform:           runtime.GOOS + "/" + runtime.GOARCH,
		DefaultManifestURL: updater.DefaultManifestURL,
	}
}

// CheckForUpdates checks a JSON release manifest for a newer semantic version.
func (a *App) CheckForUpdates(manifestURL string) (updater.UpdateCheckResult, error) {
	if a.updaterClient == nil {
		return updater.UpdateCheckResult{}, errors.New("updater client not initialized")
	}
	return a.updaterClient.CheckForUpdate(a.activeContext(), manifestURL)
}

// DownloadVerifiedUpdate downloads the release artifact for this platform and verifies its SHA-256 hash.
func (a *App) DownloadVerifiedUpdate(manifestURL string) (updater.DownloadResult, error) {
	if a.updaterClient == nil {
		return updater.DownloadResult{}, errors.New("updater client not initialized")
	}
	updatesDir := filepath.Join(a.appDataDir, "updates")
	return a.updaterClient.DownloadAndVerify(a.activeContext(), manifestURL, updatesDir)
}
