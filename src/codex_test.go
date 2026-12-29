package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	codexOne = "01a00000-1111-7000-8000-000000000001"
	codexTwo = "01a00000-2222-7000-8000-000000000002"

	codexMeta     = `{"timestamp":"2026-01-01T00:00:00Z","type":"session_meta","payload":{"cwd":"/work/paper","source":"cli"}}`
	codexSub      = `{"timestamp":"2026-01-01T00:00:00Z","type":"session_meta","payload":{"cwd":"/work/paper","source":{"subagent":{}}}}`
	codexStart    = `{"timestamp":"2026-01-01T00:00:01Z","type":"event_msg","payload":{"type":"task_started"}}`
	codexTyped    = `{"timestamp":"2026-01-01T00:00:02Z","type":"event_msg","payload":{"type":"item_completed","item":{"type":"UserMessage","content":[{"type":"text","text":"Write the draft"}]}}}`
	codexContext  = `{"timestamp":"2026-01-01T00:00:04Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"<environment_context>"}]}}`
	codexComment  = `{"timestamp":"2026-01-01T00:00:03Z","type":"response_item","payload":{"type":"message","role":"assistant","phase":"commentary","content":[{"type":"output_text","text":"Should I look?"}]}}`
	codexAsks     = `{"timestamp":"2026-01-01T00:00:03Z","type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"Should I go ahead?"}]}}`
	codexReports  = `{"timestamp":"2026-01-01T00:00:03Z","type":"response_item","payload":{"type":"message","role":"assistant","phase":"final_answer","content":[{"type":"output_text","text":"Give me the name and I can start."}]}}`
	codexEnd      = `{"timestamp":"2026-01-01T00:00:05Z","type":"event_msg","payload":{"type":"task_complete","last_agent_message":"x"}}`
	codexForm     = `{"timestamp":"2026-01-01T00:00:03Z","type":"response_item","payload":{"type":"function_call","name":"request_user_input_async","call_id":"1","arguments":"{\"questions\":[{\"title\":\"Which color\"}]}"}}`
	codexAccepted = `{"timestamp":"2026-01-01T00:00:03Z","type":"response_item","payload":{"type":"function_call_output","call_id":"1","output":"{}"}}`
)

func writeCodex(t *testing.T, home, id string, records ...string) string {
	t.Helper()
	path := filepath.Join(home, ".codex", "sessions", "2026", "01", "01", "rollout-2026-01-01T00-00-00-"+id+".jsonl")
	if err := replaceFile(path, []byte(strings.Join(records, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func codexHome(t *testing.T) string {
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	return t.TempDir()
}

func TestCodexWaiting(t *testing.T) {
	home := codexHome(t)
	for name, c := range map[string]struct {
		records []string
		want    string
	}{
		"asked":                      {[]string{codexMeta, codexStart, codexTyped, codexAsks, codexEnd}, "Should I go ahead?"},
		"answered":                   {[]string{codexMeta, codexTyped, codexAsks, codexEnd, codexTyped}, ""},
		"context is not an answer":   {[]string{codexMeta, codexTyped, codexAsks, codexEnd, codexContext}, "Should I go ahead?"},
		"thinking aloud":             {[]string{codexMeta, codexTyped, codexComment}, ""},
		"form":                       {[]string{codexMeta, codexTyped, codexForm, codexAccepted}, "Which color"},
		"form answered":              {[]string{codexMeta, codexTyped, codexForm, codexAccepted, codexTyped}, ""},
		"blocking form answered":     {[]string{codexMeta, codexTyped, strings.Replace(codexForm, "_async", "", 1), codexAccepted}, ""},
		"started by another program": {[]string{strings.Replace(codexMeta, "cli", "exec", 1), codexTyped, codexAsks}, ""},
		"started by another Codex":   {[]string{codexSub, codexTyped, codexAsks}, ""},
	} {
		writeCodex(t, home, codexOne, c.records...)
		sum, err := scan(home, time.Now())
		if err != nil {
			t.Fatal(name, err)
		}
		got := ""
		for _, q := range sum.Questions {
			got += q.Ask
			if q.Agent != codex.command || q.ID != codexOne || q.Project != "paper" || q.Title != "Write the draft" {
				t.Errorf("%s: %+v", name, q)
			}
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestClosedCodexSessionIsJudgedOnce(t *testing.T) {
	home := codexHome(t)
	path := writeCodex(t, home, codexOne, codexMeta, codexTyped, codexReports, codexEnd)
	sum, err := scan(home, time.Now())
	if err != nil || len(sum.Live) != 1 || sum.Live[0].Status != "closed" || sum.Live[0].Ending == "" {
		t.Fatalf("got %+v, %v", sum, err)
	}
	if err := judged(home, codexOne, "yes", "1767225603000", nil); err != nil {
		t.Fatal(err)
	}
	if sum, _ := scan(home, time.Now()); len(sum.Live) != 0 || len(sum.Questions) != 1 {
		t.Errorf("got %+v", sum)
	}
	old := time.Now().Add(-othersKept - time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if sum, _ := scan(home, time.Now()); len(sum.Questions) != 0 {
		t.Errorf("an old session was collected: %+v", sum)
	}
}

func TestRunningCodexSession(t *testing.T) {
	home := codexHome(t)
	writeCodex(t, home, codexOne, codexMeta, codexStart, codexTyped)
	if err := replaceFile(codexLock(home, codexOne), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if codex.running(home, codexOne) {
		t.Error("running with nobody holding the lock")
	}
	f, err := os.Open(codexLock(home, codexOne))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if sum, _ := scan(home, time.Now()); len(sum.Live) != 1 || sum.Live[0].Status != "busy" {
		t.Errorf("got %+v", sum)
	}
}

func TestUnreadableCodexLogIsReported(t *testing.T) {
	home := codexHome(t)
	for _, records := range [][]string{{`{"kind":"new"}`}, {codexMeta, codexTyped, codexEnd}} {
		writeCodex(t, home, codexOne, records...)
		if _, err := scan(home, time.Now()); err == nil {
			t.Errorf("said nothing about %v", records)
		}
	}
}

func TestFindLog(t *testing.T) {
	home := codexHome(t)
	writeCodex(t, home, codexOne, codexMeta, codexTyped)
	path := writeCodex(t, home, codexTwo, codexSub, codexTyped)
	s, err := locate(home, codexOne[:8])
	if err != nil || s.resume() != "codex resume "+codexOne || s.Cwd != "/work/paper" {
		t.Errorf("got %+v, %v", s, err)
	}
	if err := os.WriteFile(path, []byte(codexMeta+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := locate(home, codexOne[:8]); err == nil {
		t.Error("two sessions matched, but one was chosen")
	}
	if _, err := locate(home, shortID(codexOne)); err != nil {
		t.Error("the ID as listed does not name one session:", err)
	}
}

func TestOnScreen(t *testing.T) {
	processes := "  10 ??       codex app-server\n  11 ttys001  codex resume abc\n  12 ttys002  codex\n  13 pts/1    codex resume other\n"
	for want, holders := range map[string][]string{"11": {"10"}, "12": {"12"}} {
		if got := onScreen(processes, holders, "codex resume abc"); got != want {
			t.Errorf("held by %v: got %q, want %q", holders, got, want)
		}
	}
	if got := onScreen(processes, []string{"10"}, "codex resume gone"); got != "" {
		t.Errorf("a session with no screen: got %q", got)
	}
}
