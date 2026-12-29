package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
)

type live struct {
	Host, ID, Project, Title, Status, Ending string
	Since, Spoke                             time.Time
	Agent                                    string `json:",omitempty"`
}

func liveSessions(home string) (list []live) {
	paths, _ := filepath.Glob(filepath.Join(filepath.Dir(projectsDir(home)), "sessions", "*.json"))
	for _, path := range paths {
		var s struct {
			Pid                                int
			SessionID, Cwd, Kind, Name, Status string
			StatusUpdatedAt                    int64
		}
		if readJSON(path, &s) != nil || s.Kind != "interactive" || !sessionID.MatchString(s.SessionID) || syscall.Kill(s.Pid, 0) != nil {
			continue
		}
		list = append(list, live{ID: s.SessionID, Project: filepath.Base(s.Cwd), Title: s.Name, Status: s.Status, Since: time.UnixMilli(s.StatusUpdatedAt)})
	}
	return
}

func (c config) notWaiting(all []live, open []question) []live {
	return slices.DeleteFunc(slices.Clone(all), func(l live) bool {
		held, _ := c.holding(question{ID: l.ID, Project: l.Project})
		return held != "" || slices.Contains(asking(), l.ID) ||
			slices.ContainsFunc(open, func(q question) bool { return q.ID == l.ID })
	})
}

func asking() []string {
	return []string{os.Getenv("CLAUDE_CODE_SESSION_ID"), os.Getenv("CODEX_THREAD_ID"), os.Getenv("ANTIGRAVITY_CONVERSATION_ID")}
}

func clean(s string, runes int) string {
	return shorten(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s), runes)
}

const freshFor = 5 * time.Minute

type collected struct {
	At        time.Time
	Questions []question
}

func collectedPath(home string) string { return filepath.Join(stateDir(home), "waiting.json") }

func collect(home string, hosts []string, now time.Time) (summary, map[string]error) {
	sum, failed := scanAll(home, hosts, now)
	kept := slices.Clone(sum.Questions)
	for i := range kept {
		kept[i].Ask = ""
	}
	if err := writeJSON(collectedPath(home), collected{now, kept}); err != nil {
		failed["the row above the prompt"] = err
	}
	return sum, failed
}

func alone(path string) (release func(), err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

type waitingRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func waiting(home string, now time.Time) ([]waitingRow, error) {
	c, err := readConfig(home)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(stateDir(home), 0o700); err != nil {
		return nil, err
	}
	release, err := alone(collectedPath(home) + ".lock")
	if err != nil {
		return nil, err
	}
	defer release()
	var last collected
	if readJSON(collectedPath(home), &last) != nil || now.Sub(last.At) > freshFor {
		sum, _ := collect(home, c.Servers, now)
		last.Questions = sum.Questions
	}
	open, _ := c.split(last.Questions)
	slices.SortFunc(open, func(a, b question) int { return b.Asked.Compare(a.Asked) })
	rows := []waitingRow{}
	for _, q := range open {
		rows = append(rows, waitingRow{q.ID, clean(q.name(), 30)})
	}
	return rows, nil
}
