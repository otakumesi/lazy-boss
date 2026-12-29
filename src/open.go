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
	"unicode"
)

var (
	sessionID = regexp.MustCompile(`^[0-9a-f]{8}[0-9a-f-]{0,28}$`)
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

type herdrAgent struct {
	Agent, Cwd string
	PaneID     string                 `json:"pane_id"`
	Status     string                 `json:"agent_status"`
	Session    struct{ Value string } `json:"agent_session"`
}

func herdrAgents(host string) []herdrAgent {
	out, err := herdr(host, "agent", "list")
	if err != nil {
		return nil
	}
	var list struct {
		Result struct{ Agents []herdrAgent }
	}
	json.Unmarshal(out, &list)
	return list.Result.Agents
}

func withSession(agents []herdrAgent, id string) herdrAgent {
	for _, a := range agents {
		if strings.HasPrefix(a.Session.Value, id) {
			return a
		}
	}
	return herdrAgent{}
}

func showRunning(command *regexp.Regexp, otherwise string) error {
	out, err := output(exec.Command("ps", "-axo", "pid=,tty=,command="))
	if err != nil {
		return err
	}
	var env, tty string
	used := 0.0
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !strings.HasPrefix(fields[1], "ttys") || !command.MatchString(strings.Join(fields[2:], " ")) {
			continue
		}
		e := environment(fields[0])
		if at := lastInput(fields[1]); at > used && !inHerdr(e) {
			env, tty, used = e, fields[1], at
		}
	}
	if app := terminalIn(env); app != nil {
		return app.show(tty, env)
	}
	if tty != "" {
		fmt.Printf("selected in herdr, on terminal %s; if it is not in front, switch to it by hand\n", tty)
		return nil
	}
	if app := lastUsedTerminal(); app != nil {
		return app.open(otherwise)
	}
	fmt.Println("selected in herdr; switch to the terminal showing it:", otherwise)
	return nil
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
		return strconv.Itoa(s.Pid), ttyOf(s.Pid)
	}
	log, _ := findLog(home, id)
	if a, other := agentCalled(log.agent); other {
		if n, err := strconv.Atoi(a.pid(home, log.id)); err == nil {
			return strconv.Itoa(n), ttyOf(n)
		}
	}
	return "", ""
}

func ttyOf(pid int) string {
	out, _ := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "tty=").Output()
	return strings.TrimSpace(string(out))
}

type located struct {
	ID, Cwd string
	Agent   string `json:",omitempty"`
}

func (s located) resume() string {
	if a, other := agentCalled(s.Agent); other {
		return a.resume + s.ID
	}
	return "claude --resume " + s.ID
}

func (s located) check() error {
	if !sessionID.MatchString(s.ID) {
		return fmt.Errorf("not a session ID: %q", s.ID)
	}
	if !filepath.IsAbs(s.Cwd) || strings.ContainsFunc(s.Cwd, unicode.IsControl) {
		return fmt.Errorf("not opening %s: its folder name is not safe to pass to a terminal: %q", s.ID, s.Cwd)
	}
	return nil
}

func locate(home, id string) (found located, err error) {
	log, err := findLog(home, id)
	if err != nil || log.id == "" {
		return
	}
	s, err := log.read(home)
	if err != nil {
		return
	}
	return located{log.id, s.cwd, log.agent}, nil
}

func read(home, id string, hosts []string) (string, error) {
	log, err := findLog(home, id)
	if err != nil {
		return "", err
	}
	if log.id != "" {
		s, err := log.read(home)
		if err != nil {
			return "", err
		}
		return strings.Join(s.recent, "\n\n"), nil
	}
	host, full, err := listedOn(home, id, hosts)
	if err != nil {
		return "", err
	}
	out, err := runHelper(host, "read "+full, nil)
	if err != nil {
		return "", fmt.Errorf("%s: %w", host, err)
	}
	return string(out), nil
}

func resumeInHerdr(host string, s located, space string) error {
	if host == "" {
		if _, err := os.Stat(s.Cwd); err != nil {
			return err
		}
	} else if _, err := ssh(host, "timeout 10 test -d "+quote(s.Cwd), nil); err != nil {
		return fmt.Errorf("%s cannot see the working folder %s", host, s.Cwd)
	}
	created, err := newTab(host, s.Cwd, space)
	if err != nil {
		return err
	}
	pane := paneID.FindSubmatch(created)
	if pane == nil {
		return fmt.Errorf("herdr did not report the new pane: %s", created)
	}
	_, err = herdr(host, "pane", "run", string(pane[1]), s.resume())
	return errors.Join(err, showHerdr(host))
}

func find(home, id, space string, hosts []string) (place, error) {
	herdrPlace := func(host, pane, name string) place {
		return place{"open in herdr on " + name, func() error {
			if _, err := herdr(host, "agent", "focus", pane); err != nil {
				return err
			}
			return showHerdr(host)
		}}
	}
	if has("herdr") {
		if pane := withSession(herdrAgents(""), id).PaneID; pane != "" {
			return herdrPlace("", pane, "this machine"), nil
		}
		if s, err := locate(home, id); err == nil {
			if a, other := agentCalled(s.Agent); other {
				if pane := a.inHerdr(home, s.ID, s.Cwd).PaneID; pane != "" {
					return herdrPlace("", pane, "this machine"), nil
				}
			}
		}
	}
	if pid, tty := runningOn(home, id); pid != "" {
		env := environment(pid)
		if app := terminalIn(env); app != nil {
			return place{"open in " + app.name, func() error { return app.show(tty, env) }}, nil
		}
		return place{"already open on this machine, terminal " + tty + "; switch to it by hand", nil}, nil
	}
	s, err := locate(home, id)
	if err != nil {
		return place{}, err
	}
	if s.ID != "" {
		if err := s.check(); err != nil {
			return place{}, err
		}
		if inHerdr(" "+strings.Join(os.Environ(), " ")) && has("herdr") {
			return place{"closed; resume in a new herdr tab in " + s.Cwd, func() error { return resumeInHerdr("", s, space) }}, nil
		}
		command := "cd " + quote(s.Cwd) + " && " + s.resume()
		if app := lastUsedTerminal(); app != nil {
			return place{"closed; resume in " + app.name + " in " + s.Cwd, func() error { return app.open(command) }}, nil
		}
		return place{"closed; run: " + command, nil}, nil
	}
	var problems error
	for _, host := range hosts {
		if pane := withSession(herdrAgents(host), id).PaneID; pane != "" {
			return herdrPlace(host, pane, host), nil
		}
		out, err := runHelper(host, "locate "+id, nil)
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
		if err := s.check(); err != nil {
			return place{}, fmt.Errorf("%s: %w", host, err)
		}
		if _, err := herdr(host, "--version"); err == nil {
			return place{"not in herdr; resume in a new herdr tab on " + host + " in " + s.Cwd, func() error { return resumeInHerdr(host, s, space) }}, nil
		}
		return place{"on " + host + "; if it is closed, run: ssh -t " + host + " " + quote("cd "+quote(s.Cwd)+" && "+s.resume()), nil}, nil
	}
	return place{}, errors.Join(fmt.Errorf("no session starts with %s", id), problems)
}
