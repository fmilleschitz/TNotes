package app

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// AppearanceSettings persists the user's selected color scheme and editor/preview typography.
type AppearanceSettings struct {
	ThemeID          string  `json:"themeId"`
	EditorFont       string  `json:"editorFont"`
	PreviewFont      string  `json:"previewFont"`
	EditorFontSize   int     `json:"editorFontSize"`
	EditorLineHeight float64 `json:"editorLineHeight"`
	FontLigatures    bool    `json:"fontLigatures"`
}

// AppSettings persists lightweight desktop preferences such as the last opened workspace
// and UI appearance preferences.
type AppSettings struct {
	LastWorkspaceRoot string              `json:"lastWorkspaceRoot,omitempty"`
	Appearance        *AppearanceSettings `json:"appearance,omitempty"`
}

func defaultAppearanceSettings() AppearanceSettings {
	return AppearanceSettings{
		ThemeID:          "midnight",
		EditorFont:       "jetbrains-mono",
		PreviewFont:      "inter",
		EditorFontSize:   14,
		EditorLineHeight: 1.7,
		FontLigatures:    true,
	}
}

func sanitizeAppearanceSettings(in AppearanceSettings) AppearanceSettings {
	def := defaultAppearanceSettings()
	in.ThemeID = strings.TrimSpace(in.ThemeID)
	if in.ThemeID == "" {
		in.ThemeID = def.ThemeID
	}
	in.EditorFont = strings.TrimSpace(in.EditorFont)
	if in.EditorFont == "" {
		in.EditorFont = def.EditorFont
	}
	in.PreviewFont = strings.TrimSpace(in.PreviewFont)
	if in.PreviewFont == "" {
		in.PreviewFont = def.PreviewFont
	}
	if in.EditorFontSize == 0 {
		in.EditorFontSize = def.EditorFontSize
	} else if in.EditorFontSize < 12 {
		in.EditorFontSize = 12
	} else if in.EditorFontSize > 22 {
		in.EditorFontSize = 22
	}
	if in.EditorLineHeight == 0 || math.IsNaN(in.EditorLineHeight) || math.IsInf(in.EditorLineHeight, 0) {
		in.EditorLineHeight = def.EditorLineHeight
	} else {
		clamped := math.Max(1.4, math.Min(2.0, in.EditorLineHeight))
		in.EditorLineHeight = math.Round(clamped*10) / 10
	}
	return in
}

func (a *App) settingsFilePath() string {
	if a.appDataDir == "" {
		return ""
	}
	return filepath.Join(a.appDataDir, "settings.json")
}

func (a *App) loadSettings() AppSettings {
	p := a.settingsFilePath()
	if p == "" {
		return AppSettings{}
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return AppSettings{}
	}
	var cfg AppSettings
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return AppSettings{}
	}
	return cfg
}

func (a *App) writeSettings(cfg AppSettings) error {
	p := a.settingsFilePath()
	if p == "" {
		return nil
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("create settings dir: %w", err)
	}
	if err := os.WriteFile(p, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

func (a *App) saveLastWorkspace(root string) {
	if strings.TrimSpace(root) == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.loadSettings()
	cfg.LastWorkspaceRoot = root
	_ = a.writeSettings(cfg)
}

// GetAppearanceSettings returns the persisted color scheme and font preferences.
func (a *App) GetAppearanceSettings() AppearanceSettings {
	a.mu.RLock()
	cfg := a.loadSettings()
	a.mu.RUnlock()
	if cfg.Appearance == nil {
		return defaultAppearanceSettings()
	}
	return sanitizeAppearanceSettings(*cfg.Appearance)
}

// SaveAppearanceSettings validates and persists color scheme and font preferences in settings.json.
func (a *App) SaveAppearanceSettings(next AppearanceSettings) (AppearanceSettings, error) {
	cleaned := sanitizeAppearanceSettings(next)
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.loadSettings()
	cfg.Appearance = &cleaned
	if err := a.writeSettings(cfg); err != nil {
		return cleaned, err
	}
	return cleaned, nil
}

// isUnsafeDefaultWorkspaceDir prevents TNotes from auto-opening a read-only installation
// directory (such as Windows `C:\Program Files\TNotes\TNotes` launched via desktop shortcut)
// or OS system directory as the user's editing workspace (BUG-03).
func isUnsafeDefaultWorkspaceDir(dir string) bool {
	absDir, err := filepath.Abs(strings.TrimSpace(dir))
	if err != nil || absDir == "" {
		return true
	}

	// Never auto-open the executable's own directory if it's an installed binary folder
	// (in `go run` / `wails dev`, exe is in a temp or build/bin folder, distinct from repo cwd).
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir := filepath.Dir(exe)
		if sameDirectoryPath(absDir, exeDir) {
			return true
		}
	}

	cleaned := filepath.Clean(absDir)
	lower := strings.ToLower(filepath.ToSlash(cleaned))

	// Reject filesystem root (e.g. "/" or "C:/").
	if cleaned == filepath.Dir(cleaned) {
		return true
	}

	if runtime.GOOS == "windows" {
		for _, envKey := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "SystemRoot", "WINDIR"} {
			if base := strings.TrimSpace(os.Getenv(envKey)); base != "" {
				baseSlash := strings.ToLower(filepath.ToSlash(filepath.Clean(base)))
				if lower == baseSlash || strings.HasPrefix(lower, baseSlash+"/") {
					return true
				}
			}
		}
	} else {
		for _, sysPrefix := range []string{"/usr", "/bin", "/sbin", "/lib", "/etc", "/opt"} {
			if lower == sysPrefix || strings.HasPrefix(lower, sysPrefix+"/") {
				return true
			}
		}
	}
	return false
}

func sameDirectoryPath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}
