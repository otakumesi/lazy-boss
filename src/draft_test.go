package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDraftIsTheLastReplyBlockOfTheLastAnswer(t *testing.T) {
	block := func(text string) string { return "```reply\n" + text + "\n```" }
	for name, c := range map[string]struct {
		said []string
		want string
	}{
		"nothing said":     {nil, ""},
		"no block":         {[]string{"codex", "Done."}, ""},
		"two lines":        {[]string{"codex", "Which?\n\n" + block("1. Blue\n2. {{date}}")}, "1. Blue\n2. {{date}}"},
		"last of two":      {[]string{"codex", block("old") + "\n" + block("new")}, "new"},
		"already answered": {[]string{"codex", block("Blue"), "user", "Orange"}, ""},
	} {
		s := newSession()
		for i := 0; i < len(c.said); i += 2 {
			s.keep(c.said[i], "2026-12-28T00:00:00Z", c.said[i+1])
		}
		if got := s.draft(); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestPickLeavesOutWhatIsNotSure(t *testing.T) {
	const early, late = "01a2c1ba-5464-7d61-bf45-cfc8b20858a2", "01a2c1bb-5464-7d61-bf45-cfc8b20858a2"
	here, there := &session{cwd: "/work"}, &session{cwd: "/other"}
	between := process{pid: "10", started: made(early).Add(time.Second)}
	before := process{pid: "10", started: made(early).Add(-time.Second)}
	other := &session{cwd: "/work"}
	for name, c := range map[string]struct {
		all  []candidate
		by   process
		want *session
	}{
		"holds the session":             {[]candidate{{early, "10", there}, {late, "", here}}, before, there},
		"only one in the folder":        {[]candidate{{early, "", here}, {late, "", there}}, before, here},
		"seen in another window":        {[]candidate{{early, "11", here}}, before, nil},
		"nothing said here yet":         {[]candidate{{early, "", here}}, between, nil},
		"resumed from the list":         {[]candidate{{early, "", here}}, process{pid: "10", resumed: true, started: made(late)}, here},
		"older one just closed":         {[]candidate{{early, "", other}, {late, "", here}}, between, here},
		"two started after this window": {[]candidate{{early, "", other}, {late, "", here}}, before, nil},
	} {
		if got := pick(c.all, c.by, "/work"); got != c.want {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestEditorOpensWhenThereIsNoDraft(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prompt.md")
	os.WriteFile(path, []byte("half written"), 0o600)
	t.Setenv("VISUAL", "/home/me/.claude/lazy-boss/draft")
	t.Setenv("EDITOR", "sh -c 'echo edited >> \"$1\"' sh")
	if err := editDraft(t.TempDir(), path); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.HasPrefix(string(data), "half written") || !strings.Contains(string(data), "edited") {
		t.Errorf("got %q", data)
	}
}

func TestProcessOfReadsTheStart(t *testing.T) {
	p := processOf(os.Getpid())
	if p.command == "" || time.Since(p.started) > time.Hour || time.Since(p.started) < 0 {
		t.Errorf("got %+v", p)
	}
}
