package main

import (
	"fmt"
	"os/exec"
	"strings"
)

type terminalApp struct{ name, program, selectTab string }

var terminalApps = []terminalApp{
	{"iTerm2", "iTerm.app", `on run argv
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
end run`},
	{"Terminal", "Apple_Terminal", `on run argv
	tell application id "com.apple.Terminal"
		repeat with w in windows
			try
				repeat with t in tabs of w
					if tty of t is item 1 of argv then
						set selected of t to true
						set frontmost of w to true
						activate
						return "shown"
					end if
				end repeat
			end try
		end repeat
	end tell
end run`},
	{"Ghostty", "ghostty", `on run argv
	tell application id "com.mitchellh.ghostty"
		repeat with t in terminals
			if tty of t is item 1 of argv then
				focus t
				activate
				return "shown"
			end if
		end repeat
	end tell
end run`},
}

func terminalIn(env string) *terminalApp {
	for i, app := range terminalApps {
		if strings.Contains(env+" ", " TERM_PROGRAM="+app.program+" ") {
			return &terminalApps[i]
		}
	}
	return nil
}

func (app terminalApp) show(tty string) error {
	out, err := output(exec.Command("osascript", "-e", app.selectTab, "/dev/"+tty))
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "shown" {
		return fmt.Errorf("%s has no tab for terminal %s", app.name, tty)
	}
	return nil
}
