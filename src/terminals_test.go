package main

import "testing"

func TestTerminalIn(t *testing.T) {
	for env, want := range map[string]string{
		"claude TERM_PROGRAM=iTerm.app LANG=C":                      "iTerm2",
		"claude LANG=C TERM_PROGRAM=Apple_Terminal":                 "Terminal",
		"claude TERM_PROGRAM=ghostty LANG=C":                        "Ghostty",
		"claude ITERM_SESSION_ID=w0t0p0:1 TERM_PROGRAM=otty":        "Otty",
		"claude TERM_PROGRAM=otty HERDR_ENV=1":                      "",
		"claude ITERM_SESSION_ID=w0t0p0:1 TERM_PROGRAM=tmux LANG=C": "",
	} {
		got := ""
		if app := terminalIn(env); app != nil {
			got = app.name
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", env, got, want)
		}
	}
}
