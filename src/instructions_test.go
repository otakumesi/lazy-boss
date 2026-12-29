package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestInstructionsFollowTheSettings(t *testing.T) {
	data, err := os.ReadFile("../instructions.md")
	if err != nil {
		t.Fatal(err)
	}
	example := string(data)
	if got := (settings{}).applyTo(example); got != example {
		t.Error("changed without settings")
	}
	got := settings{AskFirst: []string{"renaming $1 files"}, Language: "ja"}.applyTo(example)
	if !strings.Contains(got, "instructions reserve for the user:\n  - renaming $1 files\n- While") || !strings.Contains(got, "in Japanese") {
		t.Errorf("got %s", got)
	}
	got = settings{AskFirst: []string{"everything"}}.applyTo(example)
	if strings.Contains(got, "Your call") || !strings.Contains(got, `## "Bring me options."`) {
		t.Errorf("got %s", got)
	}
}

func TestVersionsMatch(t *testing.T) {
	for _, path := range []string{"../.claude-plugin/plugin.json", "../.codex-plugin/plugin.json", "../plugin.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var manifest struct{ Version string }
		if json.Unmarshal(data, &manifest) != nil || manifest.Version != version {
			t.Errorf("%s says %q, want %s", path, manifest.Version, version)
		}
	}
}

func TestDraftEditorOutlivesThePlugin(t *testing.T) {
	home := t.TempDir()
	if err := writeDraftEditor(home, "/removed/lazy-boss"); err != nil {
		t.Fatal(err)
	}
	edit := exec.Command(draftPath(home), "prompt.md")
	edit.Env = append(os.Environ(), "EDITOR=echo opened")
	if out, err := edit.CombinedOutput(); string(out) != "opened prompt.md\n" {
		t.Errorf("got %q, %v", out, err)
	}
}
