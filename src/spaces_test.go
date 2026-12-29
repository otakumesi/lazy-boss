package main

import "testing"

func TestParseSpaces(t *testing.T) {
	list, err := parseSpaces(
		[]byte(`{"result":{"workspaces":[{"workspace_id":"w1","label":"paper"},{"workspace_id":"w2","label":"empty"}]}}`),
		[]byte(`{"result":{"agents":[
			{"pane_id":"w1:p1","tab_id":"w1:t1","workspace_id":"w1","cwd":"/a","agent_session":{"value":"aaaaaaaa-1"}},
			{"pane_id":"w1:p2","tab_id":"w1:t2","workspace_id":"w1","cwd":"/a"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || len(list[0].Sessions) != 1 || len(list[1].Sessions) != 0 {
		t.Fatalf("got %+v", list)
	}
	if got, want := list[0].Sessions[0], (spaceSession{"aaaaaaaa-1", "w1:p1", "w1:t1", "", "/a"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResolveSpace(t *testing.T) {
	list := []space{{ID: "w1", Label: "paper"}, {ID: "w2", Label: "twice"}, {ID: "w3", Label: "twice"}}
	for name, want := range map[string]string{"w2": "w2", "paper": "w1", "new work": ""} {
		if got, err := resolveSpace(list, name); got != want || err != nil {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := resolveSpace(list, "twice"); err == nil {
		t.Error("an ambiguous name was accepted")
	}
}

func TestAskedAbout(t *testing.T) {
	c := config{SpacesAsked: []string{"aaaaaaaa"}}
	if !c.askedAbout("aaaaaaaa-1") || c.askedAbout("bbbbbbbb-1") {
		t.Error("wrong sessions marked as asked about")
	}
}
