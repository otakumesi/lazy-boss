package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	agyTyped    = `{"step_index":0,"type":"USER_INPUT","created_at":"2026-01-01T00:00:00Z","content":"<USER_REQUEST>\nWrite the draft\n</USER_REQUEST>\n<ADDITIONAL_METADATA>\nx\n</ADDITIONAL_METADATA>"}`
	agyAsks     = `{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-01-01T00:00:00Z","content":"Should I go ahead?"}`
	agyReports  = `{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-01-01T00:00:00Z","content":"Give me the name and I can start."}`
	agyWorks    = `{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-01-01T00:00:00Z","content":"Should I look?","tool_calls":[{"name":"read_file","args":{}}]}`
	agyForm     = `{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-01-01T00:00:00Z","tool_calls":[{"name":"read_file","args":{}},{"name":"ask_question","args":{"questions":[{"question":"Which color"}]}}]}`
	agyRead     = `{"step_index":2,"type":"GENERIC","status":"DONE","created_at":"2026-01-01T00:00:01Z","content":"text"}`
	agyPicked   = `{"step_index":3,"type":"GENERIC","status":"DONE","created_at":"2026-01-01T00:00:02Z","content":"A1: red"}`
	agyNotified = `{"step_index":4,"type":"SYSTEM_MESSAGE","created_at":"2026-01-01T00:00:03Z","content":"done"}`
)

func writeAntigravity(t *testing.T, home, id string, records ...string) {
	t.Helper()
	dir := antigravityDir(home)
	for path, data := range map[string]string{
		filepath.Join(dir, "conversations", id+".db"):                                         "",
		filepath.Join(dir, "brain", id, ".system_generated", "logs", "transcript_full.jsonl"): strings.Join(records, "\n") + "\n",
		filepath.Join(dir, "history.jsonl"):                                                   `{"display":"x","workspace":"/work/paper","conversationId":"` + one + `"}` + "\n",
		filepath.Join(dir, "annotations", one+".pbtxt"):                                       `title:"Draft \"A\" 案" marked_as_unread:false`,
	} {
		if err := replaceFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAntigravityWaiting(t *testing.T) {
	for name, c := range map[string]struct {
		id      string
		records []string
		want    string
	}{
		"asked":                           {one, []string{agyTyped, agyAsks}, "Should I go ahead?"},
		"a notification is not an answer": {one, []string{agyTyped, agyAsks, agyNotified}, "Should I go ahead?"},
		"answered":                        {one, []string{agyTyped, agyAsks, agyTyped}, ""},
		"thinking aloud":                  {one, []string{agyTyped, agyWorks}, ""},
		"form":                            {one, []string{agyTyped, agyForm}, "Which color"},
		"form, another tool finished":     {one, []string{agyTyped, agyForm, agyRead}, "Which color"},
		"form answered":                   {one, []string{agyTyped, agyForm, agyRead, agyPicked}, ""},
		"form skipped":                    {one, []string{agyTyped, agyForm, agyReports}, ""},
		"started by a script":             {two, []string{agyTyped, agyAsks}, ""},
	} {
		home := codexHome(t)
		writeAntigravity(t, home, c.id, c.records...)
		sum, err := scan(home, time.Now())
		if err != nil {
			t.Fatal(name, err)
		}
		got := ""
		for _, q := range sum.Questions {
			got += q.Ask
			if q.Agent != "agy" || q.ID != one || q.Project != "paper" || q.Title != `Draft "A" 案` {
				t.Errorf("%s: %+v", name, q)
			}
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestAntigravitySession(t *testing.T) {
	home := codexHome(t)
	writeAntigravity(t, home, one, agyTyped, agyReports)
	sum, err := scan(home, time.Now())
	if err != nil || len(sum.Live) != 1 || sum.Live[0].Status != "closed" || sum.Live[0].Ending == "" {
		t.Errorf("got %+v, %v", sum, err)
	}
	if text, err := read(home, one[:8], nil); err != nil || !strings.Contains(text, "\n\nWrite the draft\n") {
		t.Errorf("got %q, %v", text, err)
	}
	if s, err := locate(home, one[:8]); err != nil || s.resume() != "agy --conversation "+one || s.Cwd != "/work/paper" {
		t.Errorf("got %+v, %v", s, err)
	}
	writeAntigravity(t, home, one, `{"kind":"new"}`)
	if _, err := scan(home, time.Now()); err == nil {
		t.Error("said nothing about a log it could not read")
	}
}
