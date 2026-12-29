package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	one   = "aaaaaaaa-0000-4000-8000-000000000001"
	two   = "bbbbbbbb-0000-4000-8000-000000000002"
	three = "cccccccc-0000-4000-8000-000000000003"
)

func TestLiveSessions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CLAUDE_CODE_SESSION_ID", three)
	for i, s := range []struct {
		id, kind string
		pid      int
	}{{one, "interactive", os.Getpid()}, {two, "interactive", os.Getpid()}, {three, "interactive", os.Getpid()}, {one, "print", os.Getpid()}, {one, "interactive", 1 << 30}} {
		data := fmt.Sprintf(`{"pid":%d,"sessionId":%q,"cwd":"/work/paper","kind":%q,"name":"Draft","status":"idle","statusUpdatedAt":1000}`, s.pid, s.id, s.kind)
		if err := replaceFile(filepath.Join(home, ".claude", "sessions", fmt.Sprint(i, ".json")), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	all := liveSessions(home)
	if len(all) != 3 {
		t.Fatalf("got %+v", all)
	}
	left := config{}.notWaiting(all, []question{{ID: two}})
	if len(left) != 1 || left[0] != (live{ID: one, Project: "paper", Title: "Draft", Status: "idle", Since: time.UnixMilli(1000)}) {
		t.Errorf("got %+v", left)
	}
	if left := (config{Hold: map[string]string{"paper": "later"}}).notWaiting(all, nil); len(left) != 0 {
		t.Errorf("a session on hold was listed: %+v", left)
	}
}

func TestWaitingUsesWhatWasJustCollected(t *testing.T) {
	home, now := t.TempDir(), time.Now()
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	save := func(at time.Time) {
		err := writeJSON(collectedPath(home), collected{at, []question{{ID: one, Title: "old", Asked: now.Add(-time.Hour)}, {ID: two, Title: "new\x1b[2J", Asked: now}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	save(now.Add(-time.Minute))
	rows, err := waiting(home, now)
	if got, _ := json.Marshal(rows); err != nil || string(got) != `[{"id":"`+two+`","name":"new [2J"},{"id":"`+one+`","name":"old"}]` {
		t.Errorf("got %s, %v", got, err)
	}
	save(now.Add(-time.Hour))
	if rows, err := waiting(home, now); len(rows) != 0 || err != nil {
		t.Errorf("an old collection was used: %v, %v", rows, err)
	}
}
