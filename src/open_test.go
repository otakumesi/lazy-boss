package main

import "testing"

func TestScreenIn(t *testing.T) {
	for name, c := range map[string]struct {
		env  string
		want screen
	}{
		"Rex":                               {"herdr TERM_PROGRAM=rex REX_BLOCK=block:01a2-4e ", screen{rex: "block:01a2-4e"}},
		"Rex, started from Otty":            {"herdr OTTY_PANE_ID=1a_2 TERM_PROGRAM=rex REX_BLOCK=block:01a2 ", screen{rex: "block:01a2"}},
		"Otty":                              {"herdr TERM_PROGRAM=otty OTTY_PANE_ID=1a_2 ", screen{otty: "p_1a_2"}},
		"Otty, started from a Rex terminal": {"herdr REX_BLOCK=block:01a2 TERM_PROGRAM=otty OTTY_PANE_ID=1a_2 ", screen{otty: "p_1a_2"}},
		"another terminal":                  {"herdr TERM_PROGRAM=Apple_Terminal ", screen{}},
	} {
		if got := screenIn(c.env); got != c.want {
			t.Errorf("%s: got %+v, want %+v", name, got, c.want)
		}
	}
}

func TestAppOnThisMac(t *testing.T) {
	client := func(id, state, kind, transport string) rexClient {
		c := rexClient{ID: id, State: state}
		c.Info.Kind, c.By.Transport = kind, transport
		return c
	}
	got := appOnThisMac([]rexClient{
		client("command", "connected", "cli", "unix"),
		client("closed", "lost", "app", "unix"),
		client("phone", "connected", "app", "tcp"),
		client("mac", "connected", "app", "unix"),
	})
	if got != "mac" {
		t.Errorf("got %q", got)
	}
}
