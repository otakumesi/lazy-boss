package main

import "testing"

func TestInITerm(t *testing.T) {
	for env, want := range map[string]bool{
		"claude TERM_PROGRAM=iTerm.app LANG=C":                      true,
		"claude LANG=C TERM_PROGRAM=iTerm.app":                      true,
		"claude ITERM_SESSION_ID=w0t0p0:1 TERM_PROGRAM=otty":        false,
		"claude ITERM_SESSION_ID=w0t0p0:1 TERM_PROGRAM=tmux LANG=C": false,
	} {
		if inITerm(env) != want {
			t.Errorf("%q: want %v", env, want)
		}
	}
}
