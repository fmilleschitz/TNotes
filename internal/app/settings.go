package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// AppSettings persists lightweight desktop preferences such as the last opened workspace.
type AppSettings struct {
	LastWorkspaceRoot string `json:"lastWorkspaceRoot,omitempty"`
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

func (a *App) saveLastWorkspace(root string) {
	p := a.settingsFilePath()
	if p == "" || strings.TrimSpace(root) == "" {
		return
	}
	cfg := a.loadSettings()
	cfg.LastWorkspaceRoot = root
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(p, append(data, '\n'), 0o600)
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
