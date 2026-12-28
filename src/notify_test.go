package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestDue(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	ago := func(minutes int) time.Time { return now.Add(-time.Duration(minutes) * time.Minute) }
	for name, c := range map[string]struct {
		input, sent int
		known       bool
		asked       int
		want        bool
	}{
		"idle for 30 minutes":           {31, 100, true, 200, true},
		"once while idle":               {90, 50, true, 200, false},
		"a new question while idle":     {90, 50, false, 40, true},
		"wait while busy":               {5, 100, false, 200, false},
		"every three hours while busy":  {5, 181, true, 200, true},
		"not a question asked just now": {31, 100, false, 10, false},
	} {
		q := question{ID: "a", Asked: ago(c.asked)}
		last := sentDigest{At: ago(c.sent), Asked: map[string]time.Time{}}
		if c.known {
			last.Asked["a"] = q.Asked
		}
		if got := len(due([]question{q}, ago(c.input), last, now)) == 1; got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestOSC777(t *testing.T) {
	got := osc777("a;b\x1b", "c\a\nd")
	if want := "\x1b]777;notify;a b;cd\a"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVersionMatchesManifest(t *testing.T) {
	data, err := os.ReadFile("../.claude-plugin/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct{ Version string }
	if json.Unmarshal(data, &manifest); manifest.Version != version {
		t.Errorf("plugin.json %q, servers.go %q", manifest.Version, version)
	}
}
