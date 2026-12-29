package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var codex = otherAgent{"codex", "Codex", "codex resume ", codexLogs, startedByUser, readCodexLog, codexLock}

func codexDir(home string) string {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(home, ".codex")
}

func codexLogs(home string) (logs []sessionLog) {
	paths, _ := filepath.Glob(filepath.Join(codexDir(home), "sessions", "*", "*", "*", "rollout-*.jsonl"))
	for _, path := range paths {
		if id := codexID(path); id != "" {
			logs = append(logs, sessionLog{"codex", id, path})
		}
	}
	return
}

func codexID(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	if len(name) < 36 || !sessionID.MatchString(name[len(name)-36:]) {
		return ""
	}
	return name[len(name)-36:]
}

func startedByUser(l sessionLog) (bool, error) {
	f, err := os.Open(l.path)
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

func readCodexLog(home string, l sessionLog) (*session, error) {
	s := newSession()
	if err := readLines(l.path, s.addCodex); err != nil {
		return nil, err
	}
	s.renamed = codexTitles(home)[l.id]
	s.unreadable = s.unreadable || s.cwd == ""
	return s, nil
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
		s.unreadable = str(payload, "last_agent_message") != "" && s.ending == ""
	case "item_completed":
		item := sub(payload, "item")
		if str(item, "type") != "UserMessage" {
			return
		}
		s.typedIn(at, plain(item["content"]))
	case "message":
		if text := plain(payload["content"]); str(payload, "role") == "assistant" && str(payload, "phase") != "commentary" {
			s.speak("codex", at, text, askIn(text))
		}
	case "function_call":
		name := str(payload, "name")
		if !strings.HasPrefix(name, "request_user_input") {
			return
		}
		var input object
		json.Unmarshal([]byte(str(payload, "arguments")), &input)
		s.dialogs[str(payload, "call_id")] = name == "request_user_input"
		ask := cmp.Or(questionsIn(input["questions"], "title"), questionsIn(input["questions"], "question"))
		s.speak("codex", at, ask, ask)
	case "function_call_output":
		if s.dialogs[str(payload, "call_id")] {
			s.answered()
		}
	}
}

func codexLock(home, id string) string {
	return filepath.Join(codexDir(home), "thread-writer-locks", id+".lock")
}
