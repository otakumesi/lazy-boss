package main

import (
	"path/filepath"
	"testing"
)

func TestJudgedMessageWaitsUntilAnswered(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	waits := func(records ...string) bool {
		log := ""
		for _, r := range records {
			log += r + "\n"
		}
		if err := replaceFile(filepath.Join(home, ".claude", "projects", "p", one+".jsonl"), []byte(log), 0o600); err != nil {
			t.Fatal(err)
		}
		sum, err := scan(home)
		if err != nil {
			t.Fatal(err)
		}
		return len(sum.Questions) == 1 && sum.Questions[0].Ask == "Still working."
	}
	if waits(reports) {
		t.Error("waiting before it was judged")
	}
	if err := recordNeedsUser(home, one, "soon"); err == nil {
		t.Error("took a bad time")
	}
	if err := recordNeedsUser(home, "../x", "1"); err == nil {
		t.Error("took a bad ID")
	}
	if err := recordNeedsUser(home, one, "1767225661000"); err != nil {
		t.Fatal(err)
	}
	later := `{"type":"assistant","timestamp":"2026-01-01T00:03:00Z","message":{"content":[{"type":"text","text":"Still working."}]}}`
	if !waits(reports) {
		t.Error("not waiting after it was judged")
	}
	if waits(reports, replies) || waits(reports, replies, later) || waits(typesUs, reports) {
		t.Error("an old verdict was used")
	}
}

func TestWorthJudging(t *testing.T) {
	home := t.TempDir()
	if worth, err := worthJudging(home, "The push was blocked."); worth || err != nil {
		t.Errorf("judged before the setup: %v, %v", worth, err)
	}
	if err := (config{}).save(home); err != nil {
		t.Fatal(err)
	}
	for message, want := range map[string]bool{"The push was blocked.": true, "Should I go ahead?": false} {
		if worth, err := worthJudging(home, message); worth != want || err != nil {
			t.Errorf("%q: %v, %v", message, worth, err)
		}
	}
}
