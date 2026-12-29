package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func feed(records ...string) *session {
	s := &session{dialogs: map[string]bool{}}
	for _, r := range records {
		if !json.Valid([]byte(r)) {
			panic(r)
		}
		s.add([]byte(r))
	}
	return s
}

const (
	asks     = `{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","message":{"content":[{"type":"text","text":"Should I go ahead?"}]}}`
	reports  = `{"type":"assistant","timestamp":"2026-01-01T00:01:00Z","message":{"content":[{"type":"text","text":"Still working."}]}}`
	replies  = `{"type":"user","timestamp":"2026-01-01T00:02:00Z","origin":{"kind":"human"},"message":{"content":"yes"}}`
	notified = `{"type":"user","timestamp":"2026-01-01T00:02:00Z","origin":{"kind":"task-notification"},"message":{"content":"done"}}`
	queued   = `{"type":"attachment","timestamp":"2026-01-01T00:02:00Z","attachment":{"type":"queued_command","prompt":"yes","origin":{"kind":"human"}}}`
	usesUs   = `{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","message":{"content":[{"type":"tool_use","name":"Skill","id":"1","input":{"skill":"lazy-boss:status"}}]}}`
	typesUs  = `{"type":"user","timestamp":"2026-01-01T00:00:00Z","message":{"content":"<command-message>x</command-message>\n<command-name>/lazy-boss:status</command-name>"}}`
	dialog   = `{"type":"assistant","timestamp":"2026-01-01T00:00:00Z","message":{"content":[{"type":"tool_use","name":"AskUserQuestion","id":"q1","input":{"questions":[{"question":"Which color"}]}}]}}`
	picked   = `{"type":"user","timestamp":"2026-01-01T00:01:00Z","message":{"content":[{"type":"tool_result","tool_use_id":"q1","content":"red"}]}}`
)

func TestWaiting(t *testing.T) {
	for name, c := range map[string]struct {
		records []string
		want    bool
	}{
		"asked":                              {[]string{asks}, true},
		"progress keeps the question":        {[]string{asks, reports}, true},
		"answered":                           {[]string{asks, replies}, false},
		"answered while Claude was working":  {[]string{asks, queued}, false},
		"a notification is not an answer":    {[]string{asks, notified}, true},
		"dialog":                             {[]string{dialog}, true},
		"dialog answered":                    {[]string{dialog, picked}, false},
		"our own report":                     {[]string{replies, usesUs, asks}, false},
		"our own report, typed":              {[]string{typesUs, asks}, false},
		"a question after our own report":    {[]string{usesUs, replies, asks}, true},
		"our own report keeps the older one": {[]string{asks, typesUs, reports}, true},
	} {
		if got := feed(c.records...).ask != ""; got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestScriptedSessionsAreLeftOut(t *testing.T) {
	home := codexHome(t)
	from := func(entrypoint, record string) string {
		return strings.Replace(record, "{", `{"entrypoint":"`+entrypoint+`",`, 1)
	}
	for name, c := range map[string]struct {
		records []string
		want    int
	}{
		"typed":                 {[]string{from("cli", asks)}, 1},
		"older log":             {[]string{asks}, 1},
		"script":                {[]string{from("sdk-cli", asks)}, 0},
		"script, then taken up": {[]string{from("sdk-cli", asks), from("cli", replies), from("cli", asks)}, 1},
	} {
		if err := replaceFile(filepath.Join(home, ".claude", "projects", "p", one+".jsonl"), []byte(strings.Join(c.records, "\n")), 0o600); err != nil {
			t.Fatal(err)
		}
		if sum, err := scan(home, time.Now()); err != nil || len(sum.Questions) != c.want {
			t.Errorf("%s: got %+v, %v", name, sum, err)
		}
	}
}
