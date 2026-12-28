package main

import (
	"fmt"
	"os/exec"
	"strings"
)

const selectInITerm = `on run argv
	tell application id "com.googlecode.iterm2"
		repeat with w in windows
			repeat with t in tabs of w
				repeat with s in sessions of t
					if tty of s is item 1 of argv then
						select w
						select t
						select s
						activate
						return "shown"
					end if
				end repeat
			end repeat
		end repeat
	end tell
end run`

func inITerm(env string) bool { return strings.Contains(env+" ", " TERM_PROGRAM=iTerm.app ") }

func showITerm(tty string) error {
	out, err := output(exec.Command("osascript", "-e", selectInITerm, "/dev/"+tty))
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "shown" {
		return fmt.Errorf("iTerm2 has no tab for terminal %s", tty)
	}
	return nil
}
