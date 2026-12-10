package workspace

import (
	"strings"
	"testing"
)

func TestInitLoadSaveTeamWorkspace(t *testing.T) {
	root := t.TempDir()

	// Before init -> defaults, Initialized=false
	before, err := LoadTeamConfig(root)
	if err != nil {
		t.Fatalf("LoadTeamConfig before init failed: %v", err)
	}
	if before.Initialized {
		t.Fatal("expected Initialized=false before init")
	}

	// Init `.doceditor/`
	initCfg, err := InitTeamWorkspace(root, "Platform Docs")
	if err != nil {
		t.Fatalf("InitTeamWorkspace failed: %v", err)
	}
	if !initCfg.Initialized || initCfg.Name != "Platform Docs" {
		t.Fatalf("unexpected initialized config: %+v", initCfg)
	}
	if len(initCfg.Templates) != 1 || initCfg.Templates[0] != "team-print.css" {
		t.Fatalf("expected team-print.css template, got %+v", initCfg.Templates)
	}

	css, err := LoadTemplateCSS(root, "team-print.css")
	if err != nil || !strings.Contains(css, "--accent") {
		t.Fatalf("LoadTemplateCSS failed: err=%v css=%q", err, css)
	}

	// Reject path traversal in LoadTemplateCSS
	if _, err := LoadTemplateCSS(root, "../../etc/passwd"); err == nil {
		t.Fatal("expected path traversal error in LoadTemplateCSS")
	}

	// Update and reload config
	initCfg.Formatting.TabSize = 4
	initCfg.Export.Author = "Core Team"
	initCfg.Review.Provider = "gitlab"
	initCfg.Review.DefaultTarget = "develop"

	saved, err := SaveTeamConfig(root, initCfg)
	if err != nil {
		t.Fatalf("SaveTeamConfig failed: %v", err)
	}
	if saved.Formatting.TabSize != 4 || saved.Export.Author != "Core Team" || saved.Review.Provider != "gitlab" {
		t.Fatalf("unexpected saved config: %+v", saved)
	}
}

func TestApplyFormattingRules(t *testing.T) {
	rules := FormattingRules{
		TrimTrailingWhitespace: true,
		InsertFinalNewline:     true,
	}
	in := "# Title   \nLine with tab\t\nLast line"
	want := "# Title\nLine with tab\nLast line\n"
	if got := ApplyFormattingRules(in, rules); got != want {
		t.Fatalf("ApplyFormattingRules mismatch:\ngot:  %q\nwant: %q", got, want)
	}
}
