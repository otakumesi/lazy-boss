package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type terminalApp struct {
	name, program string
	show          func(tty, env string) error
	open          func(command string) error
}

var terminalApps = []terminalApp{
	{"Otty", "otty", showOtty, openInOtty},
	{"iTerm2", "iTerm.app", script(`on run argv
	tell application id "com.googlecode.iterm2"
		repeat with w in windows
			repeat with t in tabs of w
				repeat with s in sessions of t
					if tty of s is item 1 of argv then
						select w
						select t
						select s
						activate
						return "done"
					end if
				end repeat
			end repeat
		end repeat
	end tell
end run`).show, script(`on run argv
	tell application id "com.googlecode.iterm2"
		activate
		set opened to missing value
		try
			tell current window to set opened to (create tab with default profile command (item 1 of argv))
		end try
		if opened is missing value then create window with default profile command (item 1 of argv)
	end tell
	return "done"
end run`).open},
	{"Terminal", "Apple_Terminal", script(`on run argv
	tell application id "com.apple.Terminal"
		repeat with w in windows
			try
				repeat with t in tabs of w
					if tty of t is item 1 of argv then
						set selected of t to true
						set frontmost of w to true
						activate
						return "done"
					end if
				end repeat
			end try
		end repeat
	end tell
end run`).show, script(`on run argv
	tell application id "com.apple.Terminal"
		do script "exec " & item 1 of argv
		activate
	end tell
	return "done"
end run`).open},
	{"Ghostty", "ghostty", script(`on run argv
	tell application id "com.mitchellh.ghostty"
		repeat with t in terminals
			if tty of t is item 1 of argv then
				focus t
				activate
				return "done"
			end if
		end repeat
	end tell
end run`).show, script(`on run argv
	tell application id "com.mitchellh.ghostty"
		activate
		set c to new surface configuration
		set command of c to item 1 of argv
		if (count of windows) is 0 then
			new window with configuration c
		else
			new tab in front window with configuration c
		end if
	end tell
	return "done"
end run`).open},
}

type script string

func (s script) run(argument string) error {
	out, err := output(exec.Command("osascript", "-e", string(s), argument))
	if err == nil && strings.TrimSpace(string(out)) != "done" {
		err = fmt.Errorf("no tab for terminal %s", argument)
	}
	return err
}

func (s script) show(tty, _ string) error { return s.run("/dev/" + tty) }

func (s script) open(command string) error { return s.run(inShell(command)) }

func inShell(command string) string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	return shell + " -ic " + quote(command)
}

var ottyPane = regexp.MustCompile(`\bOTTY_PANE_ID=(\S+)`)

func showOtty(_, env string) error {
	pane := ottyPane.FindStringSubmatch(env)
	if pane == nil {
		return fmt.Errorf("Otty did not name the pane")
	}
	return run("open", "otty://pane/p_"+pane[1])
}

func openInOtty(command string) error {
	if err := run("open", "-b", "io.appmakes.otty"); err != nil {
		return err
	}
	return run("otty", "tab", "new", "--command", inShell(command))
}

func inHerdr(env string) bool { return strings.Contains(env, " HERDR_ENV=") }

func terminalIn(env string) *terminalApp {
	env += " "
	if inHerdr(env) {
		return nil
	}
	for i, app := range terminalApps {
		if strings.Contains(env, " TERM_PROGRAM="+app.program+" ") {
			return &terminalApps[i]
		}
	}
	return nil
}

func environment(pid string) string {
	out, _ := exec.Command("ps", "-Eww", "-p", pid, "-o", "command=").Output()
	return strings.TrimSpace(string(out))
}

func variable(env, name string) string {
	_, rest, _ := strings.Cut(env, " "+name+"=")
	value, _, _ := strings.Cut(rest, " ")
	return value
}

func lastInput(tty string) float64 {
	out, _ := exec.Command("stat", "-f", "%Fa", "/dev/"+tty).Output()
	seconds, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return seconds
}

func lastUsedTerminal() *terminalApp {
	out, _ := exec.Command("ps", "-axEww", "-o", "tty=,command=").Output()
	apps := map[string]*terminalApp{}
	for _, line := range strings.Split(string(out), "\n") {
		tty, env, _ := strings.Cut(strings.TrimSpace(line), " ")
		if app := terminalIn(env); app != nil && strings.HasPrefix(tty, "ttys") {
			apps[tty] = app
		}
	}
	var last *terminalApp
	used := 0.0
	for tty, app := range apps {
		if at := lastInput(tty); at > used {
			last, used = app, at
		}
	}
	return last
}
