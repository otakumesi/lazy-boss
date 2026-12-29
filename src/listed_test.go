package main

import "testing"

func TestListedOn(t *testing.T) {
	home := t.TempDir()
	first, second := "aaaaaaaa-0000-4000-8000-000000000001", "bbbbbbbb-0000-4000-8000-000000000002"
	if err := (listed{"one": {first}}).save(home); err != nil {
		t.Fatal(err)
	}
	seen := listed{}
	seen.add("two", second)
	seen.add("two", "bbbbbbbb; rm -rf ~")
	seen.add("", first)
	if err := seen.save(home); err != nil {
		t.Fatal(err)
	}
	hosts := []string{"one", "two"}
	if host, full, err := listedOn(home, "bbbbbbbb", hosts); host != "two" || full != second || err != nil {
		t.Errorf("got %s %s %v", host, full, err)
	}
	if _, _, err := listedOn(home, "cccccccc", hosts); err == nil {
		t.Error("an ID that no server listed would be sent to one")
	}
	if _, _, err := listedOn(home, "aaaaaaaa", []string{"two"}); err == nil {
		t.Error("a removed server would be asked")
	}
	if err := (listed{"two": {first}}).save(home); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listedOn(home, "aaaaaaaa", hosts); err == nil {
		t.Error("two servers claim the ID, and one was believed")
	}
}

func TestUnsafeFolders(t *testing.T) {
	id := "aaaaaaaa-0000-4000-8000-000000000001"
	for cwd, safe := range map[string]bool{"/a b/日本語/it's": true, "/a\x15b": false, "/a\nb": false, "/a\x1b[2J": false, "relative": false, "": false} {
		if err := (located{ID: id, Cwd: cwd}).check(); (err == nil) != safe {
			t.Errorf("%q: %v", cwd, err)
		}
	}
	if (located{ID: id + "\nrun: something", Cwd: "/a"}).check() == nil {
		t.Error("a made-up ID was accepted")
	}
}
