package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	askFirstList = regexp.MustCompile(`(?m)(^  - .+\n)+`)
	yourCall     = regexp.MustCompile(`(?s)## "Your call\."\n.*?(## )`)
)

func (s settings) applyTo(text string) string {
	switch {
	case slices.Contains(s.AskFirst, "everything"):
		text = yourCall.ReplaceAllString(text, "$1")
	case len(s.AskFirst) > 0:
		text = askFirstList.ReplaceAllLiteralString(text, "  - "+strings.Join(s.AskFirst, "\n  - ")+"\n")
	}
	if name := map[string]string{"en": "English", "ja": "Japanese"}[s.Language]; name != "" {
		text += "\nWrite these drafts in " + name + ".\n"
	}
	return text
}

// By default Codex shows the model only the names of skills, without their descriptions.
const whichSkill = `
When the user asks what is waiting for them or how all their sessions stand (返事待ちは？), to open another session, to put one on hold, or to arrange sessions, use the lazy-boss:status skill. To set lazy-boss up or change its settings, use the lazy-boss:init skill.
`

func draftPath(home string) string { return filepath.Join(stateDir(home), "draft") }

// The plugin's own folder changes with each version; an editor setting needs a path that stays.
func writeDraftEditor(home, self string) error {
	script := fmt.Sprintf(`#!/bin/sh
[ -x %[1]s ] && exec %[1]s draft "$@"
case "$EDITOR" in */lazy-boss/draft) EDITOR= ;; esac
exec ${EDITOR:-vi} "$@"
`, quote(self))
	if now, err := os.ReadFile(draftPath(home)); err == nil && string(now) == script {
		return nil
	}
	return replaceFile(draftPath(home), []byte(script), 0o700)
}

func instruct(home, agent string) error {
	self, err := executable()
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(filepath.Dir(self), "..", "instructions.md"))
	if err != nil {
		return err
	}
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	told := c.applyTo(string(text)) + whichSkill
	if agent == "agy" {
		err = encode(object{"injectSteps": []object{{"systemMessage": object{"systemMessage": told}}}})
	} else {
		_, err = fmt.Print(told)
	}
	return errors.Join(err, writeDraftEditor(home, self))
}
