package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestAgentsExampleMatchesThePlugin(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	shared := read("../AGENTS_EXAMPLE.md")
	settings := read("../hooks/settings.ts")
	asking, _, found := strings.Cut(read("../hooks/register.tsx"), "\n# Reply drafts")
	if !found {
		t.Fatal("register.tsx has no Reply drafts section")
	}
	_, asking, _ = strings.Cut(asking, "# Asking the user")
	lines := regexp.MustCompile(`(?m)^- .+$`).FindAllString(settings+asking, -1)
	for _, m := range regexp.MustCompile(`(?m)^  '(.+)',$`).FindAllStringSubmatch(settings, -1) {
		lines = append(lines, "  - "+m[1])
	}
	if len(lines) != 11 {
		t.Errorf("found %d lines to compare, want 11", len(lines))
	}
	for _, line := range lines {
		if !strings.Contains(shared, line+"\n") {
			t.Errorf("AGENTS_EXAMPLE.md lacks: %s", line)
		}
	}
}
