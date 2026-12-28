package main

import (
	"slices"
	"testing"
)

func TestReceivedSettingsReplaceOnlyTheSettings(t *testing.T) {
	home := t.TempDir()
	err := change(home, func(c *config) {
		c.SetUp = true
		c.Language = "en"
		c.AskFirst = []string{"old"}
		c.Servers = []string{"box"}
		c.Hold["project"] = "later"
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := receiveSettings(home, []byte(`{"askFirst":["deleting","installing"]}`)); err != nil {
		t.Fatal(err)
	}
	c, err := readConfig(home)
	if err != nil {
		t.Fatal(err)
	}
	if c.Language != "" || !slices.Equal(c.AskFirst, []string{"deleting", "installing"}) {
		t.Errorf("settings not replaced: %+v", c.settings)
	}
	if !c.SetUp || !slices.Equal(c.Servers, []string{"box"}) || c.Hold["project"] != "later" {
		t.Errorf("something else changed: %+v", c)
	}
}

func TestBrokenSettingsChangeNothing(t *testing.T) {
	home := t.TempDir()
	if err := change(home, func(c *config) { c.AskFirst = []string{"deleting"} }); err != nil {
		t.Fatal(err)
	}
	if err := receiveSettings(home, []byte("not json")); err == nil {
		t.Error("accepted")
	}
	c, _ := readConfig(home)
	if !slices.Equal(c.AskFirst, []string{"deleting"}) {
		t.Errorf("changed: %+v", c.settings)
	}
}
