package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

const othersKept = 30 * 24 * time.Hour

// Claude Code is not here: it alone tells which sessions run and what they are doing.
type otherAgent struct {
	command, name, resume string

	logs   func(home string) []sessionLog
	byUser func(sessionLog) (bool, error)
	read   func(home string, l sessionLog) (*session, error)
	lock   func(home, id string) string
}

var otherAgents = []otherAgent{codex, antigravity}

func agentCalled(command string) (otherAgent, bool) {
	for _, a := range otherAgents {
		if a.command == command {
			return a, true
		}
	}
	return otherAgent{}, false
}

func (a otherAgent) running(home, id string) bool {
	f, err := os.Open(a.lock(home, id))
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

// A server in the background can hold the lock instead of the program on the screen, and keeps it after that closes.
func (a otherAgent) pid(home, id string) string {
	if !a.running(home, id) {
		return ""
	}
	holders, _ := exec.Command("lsof", "-t", a.lock(home, id)).Output()
	out, _ := exec.Command("ps", "-axo", "pid=,tty=,command=").Output()
	return onScreen(string(out), strings.Fields(string(holders)), a.resume+id)
}

func onScreen(processes string, holders []string, resumed string) (pid string) {
	for _, line := range strings.Split(processes, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || strings.HasPrefix(fields[1], "?") {
			continue
		}
		if slices.Contains(holders, fields[0]) {
			return fields[0]
		}
		if strings.HasPrefix(strings.Join(fields[2:], " "), resumed) {
			pid = fields[0]
		}
	}
	return pid
}

func (a otherAgent) scan(home string, now time.Time) (sum summary, problems error) {
	unreadable := 0
	for _, log := range a.logs(home) {
		info, err := os.Stat(log.path)
		if err != nil {
			unreadable++
			continue
		}
		running := a.running(home, log.id)
		if !running && now.Sub(info.ModTime()) > othersKept {
			continue
		}
		byUser, err := a.byUser(log)
		if err != nil {
			unreadable++
		}
		if !byUser {
			continue
		}
		s, err := a.read(home, log)
		if err != nil {
			problems = errors.Join(problems, err)
			continue
		}
		if s.unreadable {
			unreadable++
		}
		l := live{ID: log.id, Agent: a.command, Project: filepath.Base(s.cwd), Title: s.name(), Status: "closed", Since: info.ModTime()}
		if running {
			pane := a.inHerdr(home, log.id, s.cwd)
			switch {
			case s.busy && pane.Status == "blocked":
				l.Status = "waiting"
			case s.busy:
				l.Status = "busy"
			case pane.PaneID != "" || a.pid(home, log.id) != "":
				l.Status = "idle"
			}
		}
		if s.judge(home, log.id) && (l.Status == "idle" || l.Status == "closed") {
			l.Ending = s.ending
			l.Spoke, _ = time.Parse(time.RFC3339, s.spoke)
		}
		if l.Status != "closed" || l.Ending != "" {
			sum.Live = append(sum.Live, l)
		}
		problems = errors.Join(problems, sum.include(s, a.command, log.id, log.path))
	}
	if unreadable > 0 {
		problems = errors.Join(problems, fmt.Errorf("could not read %d recent %s sessions; %[2]s may have changed its log format", unreadable, a.name))
	}
	return sum, problems
}

func (a otherAgent) inHerdr(home, id, cwd string) herdrAgent {
	agents := herdrAgents("")
	if found := withSession(agents, id); found.PaneID != "" {
		return found
	}
	pane := variable(environment(a.pid(home, id)), "HERDR_PANE_ID")
	for _, one := range agents {
		if pane != "" && one.PaneID == pane && one.Agent == a.command && one.Cwd == cwd {
			return one
		}
	}
	return herdrAgent{}
}
