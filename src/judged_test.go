package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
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
		sum, err := scan(home, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return len(sum.Questions) == 1 && sum.Questions[0].Ask == "Still working."
	}
	if waits(reports) {
		t.Error("waiting before it was judged")
	}
	const at = "1767225661000"
	for _, bad := range [][3]string{{one, "yes", "soon"}, {"../x", "yes", at}, {one[:8], "yes", at}, {one, "maybe", at}} {
		if judged(home, bad[0], bad[1], bad[2], nil) == nil {
			t.Errorf("took %v", bad)
		}
	}
	if err := judged(home, one, "yes", at, nil); err != nil {
		t.Fatal(err)
	}
	if err := judged(home, one, "no", "1767225660000", nil); err != nil {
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

func TestOnlyUndecidedEndingsAreShown(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	write := func(path, data string) {
		if err := replaceFile(filepath.Join(home, ".claude", path), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ending := func(status string) string {
		write("sessions/1.json", fmt.Sprintf(`{"pid":%d,"sessionId":%q,"kind":"interactive","status":%q}`, os.Getpid(), one, status))
		sum, err := scan(home, time.Now())
		if err != nil || len(sum.Live) != 1 {
			t.Fatalf("%+v, %v", sum, err)
		}
		return sum.Live[0].Ending
	}
	write("projects/p/"+one+".jsonl", reports+"\n")
	if ending("idle") != "Still working." || ending("busy") != "" {
		t.Error("want the ending of an idle session only")
	}
	if err := judged(home, one, "no", "1767225660000", nil); err != nil {
		t.Fatal(err)
	}
	if ending("idle") != "" {
		t.Error("a judged ending was shown again")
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
