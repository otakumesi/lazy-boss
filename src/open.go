package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	sessionID = regexp.MustCompile(`^[0-9a-f]{8}[0-9a-f-]*$`)
	ottyPane  = regexp.MustCompile(`\bOTTY_PANE_ID=(\S+)`)
	rexBlock  = regexp.MustCompile(`\bREX_BLOCK=(block:[0-9a-f-]+)`)
	paneID    = regexp.MustCompile(`"pane_id": ?"([^"]+)"`)
)

type place struct {
	where string
	move  func() error
}

func has(command string) bool { _, err := exec.LookPath(command); return err == nil }

func run(name string, args ...string) error {
	_, err := output(exec.Command(name, args...))
	return err
}

func herdr(host string, args ...string) ([]byte, error) {
	if host == "" {
		return output(exec.Command("herdr", args...))
	}
	command := `PATH="$HOME/.local/bin:$PATH" herdr`
	for _, a := range args {
		command += " " + quote(a)
	}
	return ssh(host, command, nil)
}

func herdrPane(host, id string) string {
	out, err := herdr(host, "agent", "list")
	if err != nil {
		return ""
	}
	var list struct {
		Result struct {
			Agents []struct {
				PaneID  string                 `json:"pane_id"`
				Session struct{ Value string } `json:"agent_session"`
			}
		}
	}
	json.Unmarshal(out, &list)
	for _, a := range list.Result.Agents {
		if strings.HasPrefix(a.Session.Value, id) {
			return a.PaneID
		}
	}
	return ""
}

func ottyPanes() map[string]string {
	panes := map[string]string{}
	if !has("otty") {
		return panes
	}
	out, _ := exec.Command("otty", "pane", "list", "--json").Output()
	var list struct {
		Data []struct {
			ID      string
			Session string `json:"agent_session_id"`
		}
	}
	json.Unmarshal(out, &list)
	for _, p := range list.Data {
		panes[p.ID] = p.Session
	}
	return panes
}

func showOtty(pane string) error { return run("open", "otty://pane/"+pane) }

type screen struct{ otty, rex string }

func screenIn(env string) screen {
	if m := rexBlock.FindStringSubmatch(env); m != nil && strings.Contains(env, " TERM_PROGRAM=rex ") {
		return screen{rex: m[1]}
	}
	if m := ottyPane.FindStringSubmatch(env); m != nil {
		return screen{otty: "p_" + m[1]}
	}
	return screen{}
}

func screenOf(pid string) screen {
	env, _ := exec.Command("ps", "-Eww", "-p", pid, "-o", "command=").Output()
	return screenIn(strings.TrimSpace(string(env)) + " ")
}

func lastInput(tty string) float64 {
	out, _ := exec.Command("stat", "-f", "%Fa", "/dev/"+tty).Output()
	seconds, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return seconds
}

func showRunning(command *regexp.Regexp, otherwise string) error {
	alive := ottyPanes()
	out, err := output(exec.Command("ps", "-axo", "pid=,tty=,command="))
	if err != nil {
		return err
	}
	var best screen
	used := 0.0
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !strings.HasPrefix(fields[1], "ttys") || !command.MatchString(strings.Join(fields[2:], " ")) {
			continue
		}
		s := screenOf(fields[0])
		if _, ok := alive[s.otty]; !ok && s.rex == "" {
			continue
		}
		if at := lastInput(fields[1]); at > used {
			best, used = s, at
		}
	}
	switch {
	case best.rex != "":
		return showRex(best.rex)
	case best.otty != "":
		return showOtty(best.otty)
	case has("otty"):
		return newOttyTab("", otherwise)
	}
	fmt.Println("selected in herdr; switch to the terminal showing it:", otherwise)
	return nil
}

func newOttyTab(dir, command string) error {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	args := []string{"tab", "new", "--command", shell + " -ic " + quote(command)}
	if dir != "" {
		args = append(args, "--cwd", dir)
	}
	if err := run("open", "-b", "io.appmakes.otty"); err != nil {
		return err
	}
	return run("otty", args...)
}

func showHerdr(host string) error {
	if host == "" {
		return showRunning(regexp.MustCompile(`^(\S*/)?herdr$`), "herdr")
	}
	h := regexp.QuoteMeta(host)
	return showRunning(regexp.MustCompile(`^ssh .*-t `+h+`\b|^ssh `+h+`$|^herdr --remote `+h+`\b`),
		"ssh -t "+host+" "+quote(`PATH="$HOME/.local/bin:$PATH" herdr`))
}

func runningOn(home, id string) (pid, tty string) {
	paths, _ := filepath.Glob(filepath.Join(filepath.Dir(projectsDir(home)), "sessions", "*.json"))
	for _, path := range paths {
		var s struct {
			Pid       int
			SessionID string `json:"sessionId"`
		}
		if readJSON(path, &s) != nil || !strings.HasPrefix(s.SessionID, id) || syscall.Kill(s.Pid, 0) != nil {
			continue
		}
		pid = strconv.Itoa(s.Pid)
		out, _ := exec.Command("ps", "-p", pid, "-o", "tty=").Output()
		return pid, strings.TrimSpace(string(out))
	}
	return "", ""
}

type located struct{ ID, Cwd string }

func locate(home, id string) (found located, err error) {
	paths, err := filepath.Glob(filepath.Join(projectsDir(home), "*", id+"*.jsonl"))
	if err != nil || len(paths) == 0 {
		return
	}
	if len(paths) > 1 {
		return found, fmt.Errorf("%s matches %d sessions; give more digits", id, len(paths))
	}
	s, err := readLog(paths[0])
	if err != nil {
		return
	}
	return located{strings.TrimSuffix(filepath.Base(paths[0]), ".jsonl"), s.cwd}, nil
}

func read(home, id string, hosts []string) (string, error) {
	paths, err := filepath.Glob(filepath.Join(projectsDir(home), "*", id+"*.jsonl"))
	if err != nil {
		return "", err
	}
	if len(paths) > 0 {
		s, err := readLog(paths[0])
		if err != nil {
			return "", err
		}
		return strings.Join(s.recent, "\n\n"), nil
	}
	problems := fmt.Errorf("no session starts with %s", id)
	for _, host := range hosts {
		out, err := ssh(host, remoteBinary+" read "+id, nil)
		if err == nil {
			return string(out), nil
		}
		problems = errors.Join(problems, fmt.Errorf("%s: %w", host, err))
	}
	return "", problems
}

func resumeInHerdr(host string, s located) error {
	if _, err := ssh(host, "timeout 10 test -d "+quote(s.Cwd), nil); err != nil {
		return fmt.Errorf("%s cannot see the working folder %s", host, s.Cwd)
	}
	created, err := herdr(host, "tab", "create", "--cwd", s.Cwd, "--focus")
	if err != nil {
		return err
	}
	pane := paneID.FindSubmatch(created)
	if pane == nil {
		return fmt.Errorf("herdr did not report the new pane: %s", created)
	}
	for range 5 {
		_, err = herdr(host, "agent", "start", s.ID[:8], "--kind", "claude", "--pane", string(pane[1]), "--", "--resume", s.ID)
		if err == nil || !strings.Contains(err.Error(), "agent_pane_busy") {
			break
		}
		time.Sleep(time.Second)
	}
	return errors.Join(err, showHerdr(host))
}

func find(home, id string, hosts []string) (place, error) {
	for pane, session := range ottyPanes() {
		if strings.HasPrefix(session, id) {
			return place{"open in Otty", func() error { return showOtty(pane) }}, nil
		}
	}
	inHerdr := func(host, pane, name string) place {
		return place{"open in herdr on " + name, func() error {
			if _, err := herdr(host, "agent", "focus", pane); err != nil {
				return err
			}
			return showHerdr(host)
		}}
	}
	if has("herdr") {
		if pane := herdrPane("", id); pane != "" {
			return inHerdr("", pane, "this machine"), nil
		}
	}
	if pid, tty := runningOn(home, id); pid != "" {
		if block := screenOf(pid).rex; block != "" {
			return place{"open in Rex", func() error { return showRex(block) }}, nil
		}
		return place{"already open on this machine, terminal " + tty + "; switch to it by hand", nil}, nil
	}
	s, err := locate(home, id)
	if err != nil {
		return place{}, err
	}
	if s.ID != "" {
		command := "claude --resume " + s.ID
		if has("otty") {
			return place{"closed; resume in a new Otty tab in " + s.Cwd, func() error { return newOttyTab(s.Cwd, command) }}, nil
		}
		return place{"closed; run: cd " + quote(s.Cwd) + " && " + command, nil}, nil
	}
	var problems error
	for _, host := range hosts {
		if pane := herdrPane(host, id); pane != "" {
			return inHerdr(host, pane, host), nil
		}
		out, err := ssh(host, remoteBinary+" locate "+id, nil)
		if err == nil {
			err = json.Unmarshal(out, &s)
		}
		if err != nil {
			problems = errors.Join(problems, fmt.Errorf("%s: %w", host, err))
			continue
		}
		if s.ID == "" {
			continue
		}
		if _, err := herdr(host, "--version"); err == nil {
			return place{"not in herdr; resume in a new herdr tab on " + host + " in " + s.Cwd, func() error { return resumeInHerdr(host, s) }}, nil
		}
		return place{"on " + host + "; if it is closed, run: ssh -t " + host + " " + quote("cd "+quote(s.Cwd)+" && claude --resume "+s.ID), nil}, nil
	}
	return place{}, errors.Join(fmt.Errorf("no session starts with %s", id), problems)
}
