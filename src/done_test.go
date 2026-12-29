package main

import (
	"testing"
	"time"
)

func TestDoneKeepsItsReasonUntilUndone(t *testing.T) {
	now := time.Now()
	c := config{Done: map[string]time.Time{one[:8]: now.Add(-time.Hour)}}
	q := question{ID: one, Asked: now.Add(-time.Minute)}
	if _, done := c.finished(q); done {
		t.Error("an old mark hid a newer question")
	}
	c.finish(one, "fixed elsewhere", now)
	if mark, done := c.finished(q); !done || c.DoneWhy[mark] != "fixed elsewhere" || len(c.Done) != 1 {
		t.Errorf("got %q, %v, %+v", mark, done, c)
	}
	c.finish(one[:8], "", now)
	if mark, done := c.finished(q); !done || c.DoneWhy[mark] != "" {
		t.Error("an old reason was kept for a new mark")
	}
	c.reopen(one)
	if _, done := c.finished(q); done || len(c.Done)+len(c.DoneWhy) != 0 {
		t.Errorf("still marked: %+v", c)
	}
}
