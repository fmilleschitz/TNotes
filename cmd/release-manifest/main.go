// Command release-manifest generates a SHA-256 signed release manifest.json
// for the TNotes Auto-Updater from compiled Windows NSIS / Linux release artifacts.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fmilleschitz/TNotes/internal/license"
	"github.com/fmilleschitz/TNotes/internal/updater"
)

func main() {
	version := flag.String("version", updater.CurrentVersion, "Release semantic version (e.g. 0.4.0)")
	baseURL := flag.String("base-url", "", "Base download URL prefix (defaults to GitHub release tag for -version)")
	notes := flag.String("notes", "", "Release notes summary")
	winFile := flag.String("windows", "", "Path to Windows installer or .exe (windows/amd64)")
	linuxFile := flag.String("linux", "", "Path to Linux binary (linux/amd64)")
	signKey := flag.String("sign-key", os.Getenv("RELEASE_SIGNING_KEY"), "Optional Base64 Ed25519 private key to sign manifest.json")
	outFile := flag.String("out", "", "Output path for manifest.json (stdout if empty)")
	flag.Parse()

	cleanVer := strings.TrimPrefix(strings.TrimSpace(*version), "v")
	resolvedBase := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	if resolvedBase == "" {
		resolvedBase = fmt.Sprintf("https://github.com/fmilleschitz/TNotes/releases/download/v%s", cleanVer)
	}

	manifest := updater.ReleaseManifest{
		Version:      cleanVer,
		PublishedAt:  time.Now().UTC().Format(time.RFC3339),
		ReleaseNotes: *notes,
		Artifacts:    make(map[string]updater.Artifact),
	}

	if *winFile != "" {
		hash, size, err := updater.ComputeFileSHA256(*winFile)
		if err != nil {
			log.Fatalf("hash windows artifact: %v", err)
		}
		manifest.Artifacts["windows/amd64"] = updater.Artifact{
			URL:    fmt.Sprintf("%s/%s", resolvedBase, filepath.Base(*winFile)),
			SHA256: hash,
			Size:   size,
			Kind:   "nsis",
		}
	}

	if *linuxFile != "" {
		hash, size, err := updater.ComputeFileSHA256(*linuxFile)
		if err != nil {
			log.Fatalf("hash linux artifact: %v", err)
		}
		manifest.Artifacts["linux/amd64"] = updater.Artifact{
			URL:    fmt.Sprintf("%s/%s", resolvedBase, filepath.Base(*linuxFile)),
			SHA256: hash,
			Size:   size,
			Kind:   "binary",
		}
	}

	if keyStr := strings.TrimSpace(*signKey); keyStr != "" {
		priv, err := license.DecodePrivateKey(keyStr)
		if err != nil {
			log.Fatalf("decode signing key: %v", err)
		}
		if err := updater.SignManifest(priv, &manifest); err != nil {
			log.Fatalf("sign manifest: %v", err)
		}
	}

	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		log.Fatalf("marshal manifest: %v", err)
	}
	encoded = append(encoded, '\n')

	if *outFile == "" {
		_, _ = os.Stdout.Write(encoded)
		return
	}
	if err := os.WriteFile(*outFile, encoded, 0o644); err != nil {
		log.Fatalf("write manifest: %v", err)
	}
}
