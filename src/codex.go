package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	codex     = "codex"
	codexKept = 30 * 24 * time.Hour
)

func codexDir(home string) string {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(home, ".codex")
}

func codexPaths(home, id string) []string {
	paths, _ := filepath.Glob(filepath.Join(codexDir(home), "sessions", "*", "*", "*", "rollout-*.jsonl"))
	var found []string
	for _, path := range paths {
		if full := codexID(path); full != "" && strings.HasPrefix(full, id) {
			found = append(found, path)
		}
	}
	return found
}

func codexID(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	if len(name) < 36 || !sessionID.MatchString(name[len(name)-36:]) {
		return ""
	}
	return name[len(name)-36:]
}

func startedByUser(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadBytes('\n')
	var o object
	if err := json.Unmarshal(line, &o); err != nil {
		return false, err
	}
	source, known := sub(o, "payload")["source"]
	if !known {
		return false, errors.New("no source")
	}
	return source == "cli" || source == "vscode", nil
}

func codexTitles(home string) map[string]string {
	titles := map[string]string{}
	data, _ := os.ReadFile(filepath.Join(codexDir(home), "session_index.jsonl"))
	for _, line := range strings.Split(string(data), "\n") {
		var o object
		if json.Unmarshal([]byte(line), &o) == nil {
			titles[str(o, "id")] = str(o, "thread_name")
		}
	}
	return titles
}

func readCodexLog(path string) (*session, error) {
	s := newSession()
	return s, readLines(path, s.addCodex)
}

func (s *session) addCodex(line []byte) {
	var o object
	if json.Unmarshal(line, &o) != nil {
		return
	}
	at, payload := str(o, "timestamp"), sub(o, "payload")
	if str(o, "type") == "session_meta" && s.cwd == "" {
		s.cwd = str(payload, "cwd")
	}
	switch str(payload, "type") {
	case "task_started":
		s.busy = true
	case "task_complete", "turn_aborted":
		s.busy = false
		s.missed = str(payload, "last_agent_message") != "" && s.ending == ""
	case "item_completed":
		item := sub(payload, "item")
		if str(item, "type") != "UserMessage" {
			return
		}
		text := plain(item["content"])
		if s.title == "" {
			s.title = shorten(text, 60)
		}
		s.lastInput = max(s.lastInput, at)
		s.answered()
		s.keep("user", at, text)
	case "message":
		if text := plain(payload["content"]); str(payload, "role") == "assistant" && str(payload, "phase") != "commentary" {
			s.speak(codex, at, text, askIn(text))
		}
	case "function_call":
		name := str(payload, "name")
		if !strings.HasPrefix(name, "request_user_input") {
			return
		}
		var input object
		json.Unmarshal([]byte(str(payload, "arguments")), &input)
		var questions []string
		for _, q := range objects(input["questions"]) {
			questions = append(questions, str(q, "title")+str(q, "question"))
		}
		s.dialogs[str(payload, "call_id")] = name == "request_user_input"
		ask := strings.Join(questions, " / ")
		s.speak(codex, at, ask, ask)
	case "function_call_output":
		if s.dialogs[str(payload, "call_id")] {
			s.answered()
		}
	}
}

func codexLock(home, id string) string {
	return filepath.Join(codexDir(home), "thread-writer-locks", id+".lock")
}

func codexRunning(home, id string) bool {
	f, err := os.Open(codexLock(home, id))
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

func codexPid(home, id string) string {
	for _, path := range codexPaths(home, id) {
		if id := codexID(path); codexRunning(home, id) {
			out, _ := exec.Command("lsof", "-t", codexLock(home, id)).Output()
			return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
		}
	}
	return ""
}

func scanCodex(home string, now time.Time) (sum summary, problems error) {
	titles := codexTitles(home)
	unreadable := 0
	for _, path := range codexPaths(home, "") {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		id := codexID(path)
		running := codexRunning(home, id)
		if !running && now.Sub(info.ModTime()) > codexKept {
			continue
		}
		byUser, err := startedByUser(path)
		if err != nil {
			unreadable++
		}
		if !byUser {
			continue
		}
		s, err := readCodexLog(path)
		if err != nil {
			problems = errors.Join(problems, err)
			continue
		}
		if s.cwd == "" || s.missed {
			unreadable++
		}
		if titles[id] != "" {
			s.title = titles[id]
		}
		l := live{ID: id, Agent: codex, Project: filepath.Base(s.cwd), Title: s.name(), Status: "closed", Since: info.ModTime()}
		if running {
			l.Status = "idle"
			if s.busy {
				l.Status = "busy"
				if _, status := herdrAgent("", id); status == "blocked" {
					l.Status = "waiting"
				}
			}
		}
		if s.judge(home, id) && l.Status != "busy" && l.Status != "waiting" {
			l.Ending = s.ending
			l.Spoke, _ = time.Parse(time.RFC3339, s.spoke)
		}
		if running || l.Ending != "" {
			sum.Live = append(sum.Live, l)
		}
		problems = errors.Join(problems, sum.include(s, codex, id, path))
	}
	if unreadable > 0 {
		problems = errors.Join(problems, fmt.Errorf("could not read %d recent Codex sessions; Codex may have changed its log format", unreadable))
	}
	return sum, problems
}
