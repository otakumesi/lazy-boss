package main

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var replyBlock = regexp.MustCompile("(?s)```reply[^\n]*\n(.*?)\n?```")

func (s *session) draft() string {
	if len(s.recent) == 0 || strings.HasPrefix(s.recent[len(s.recent)-1], "## user ") {
		return ""
	}
	blocks := replyBlock.FindAllStringSubmatch(s.recent[len(s.recent)-1], -1)
	if len(blocks) == 0 {
		return ""
	}
	return strings.TrimSpace(blocks[len(blocks)-1][1])
}

type process struct {
	pid, command string
	resumed      bool
	started      time.Time
}

func processOf(pid int) (p process) {
	ps := exec.Command("ps", "-o", "lstart=,command=", "-p", strconv.Itoa(pid))
	ps.Env = append(os.Environ(), "LC_ALL=C")
	out, _ := ps.Output()
	fields := strings.Fields(string(out))
	if len(fields) < 6 {
		return
	}
	started, _ := time.ParseInLocation("Jan 2 15:04:05 2006", strings.Join(fields[1:5], " "), time.Local)
	return process{strconv.Itoa(pid), filepath.Base(fields[5]), slices.Contains(fields[6:], "resume"), started}
}

func made(id string) time.Time {
	data, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(data) != 16 || data[6]>>4 != 7 {
		return time.Time{}
	}
	var ms int64
	for _, b := range data[:6] {
		ms = ms<<8 | int64(b)
	}
	return time.UnixMilli(ms)
}

type candidate struct {
	id   string
	pid  string
	read *session
}

// Codex does not say which session its editor is for. With no sure answer there is none: another session's draft must not land here.
func pick(all []candidate, by process, cwd string) *session {
	for _, c := range all {
		if c.pid == by.pid {
			return c.read
		}
	}
	all = slices.DeleteFunc(all, func(c candidate) bool {
		return c.pid != "" || c.read.cwd != cwd || !by.resumed && made(c.id).Before(by.started)
	})
	if len(all) != 1 {
		return nil
	}
	return all[0].read
}

// Only for the prompt box: what the agent runs, such as git, inherits the same editor but is not called by the agent itself.
func draftHere(home string) string {
	cwd, _ := os.Getwd()
	by := processOf(os.Getppid())
	a, known := agentCalled(by.command)
	if !known {
		return ""
	}
	var all []candidate
	for _, log := range a.logs(home) {
		if !a.running(home, log.id) {
			continue
		}
		if byUser, _ := a.byUser(log); !byUser {
			continue
		}
		if s, err := a.read(home, log); err == nil {
			all = append(all, candidate{log.id, a.pid(home, log.id), s})
		}
	}
	if s := pick(all, by, cwd); s != nil {
		return s.draft()
	}
	return ""
}

func editDraft(home, path string) error {
	written, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(written)) == "" {
		if draft := draftHere(home); draft != "" {
			return os.WriteFile(path, []byte(draft+"\n"), 0o600)
		}
	}
	editor := "vi"
	for _, own := range []string{os.Getenv("VISUAL"), os.Getenv("EDITOR")} {
		if own != "" && !strings.HasSuffix(own, filepath.Join(plugin, "draft")) {
			editor = own
			break
		}
	}
	edit := exec.Command("sh", "-c", editor+` "$1"`, "sh", path)
	edit.Stdin, edit.Stdout, edit.Stderr = os.Stdin, os.Stdout, os.Stderr
	return edit.Run()
}
