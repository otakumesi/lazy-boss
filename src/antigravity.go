package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	antigravity = otherAgent{"agy", "Antigravity", "agy --conversation ", antigravityLogs, typedInAntigravity, readAntigravityLog, antigravityLock}

	antigravityTitle   = regexp.MustCompile(`(?:^|\s)title:("(?:[^"\\]|\\.)*")`)
	antigravityRequest = regexp.MustCompile(`(?s)<USER_REQUEST>\n?(.*?)\n?</USER_REQUEST>`)
)

func antigravityDir(home string) string { return filepath.Join(home, ".gemini", "antigravity-cli") }

func antigravityLock(home, id string) string {
	return filepath.Join(antigravityDir(home), "presence", id+".lock")
}

func antigravityFolders(home string) map[string]string {
	folders := map[string]string{}
	readLines(filepath.Join(antigravityDir(home), "history.jsonl"), func(line []byte) {
		var o object
		if json.Unmarshal(line, &o) == nil && len(str(o, "conversationId")) == 36 && sessionID.MatchString(str(o, "conversationId")) {
			folders[str(o, "conversationId")] = str(o, "workspace")
		}
	})
	return folders
}

// The history holds what was typed at the prompt, so runs started by a script are not in it.
func antigravityLogs(home string) (logs []sessionLog) {
	for id := range antigravityFolders(home) {
		dir := antigravityDir(home)
		if _, err := os.Stat(filepath.Join(dir, "conversations", id+".db")); err == nil {
			logs = append(logs, sessionLog{"agy", id, filepath.Join(dir, "brain", id, ".system_generated", "logs", "transcript_full.jsonl")})
		}
	}
	return
}

func typedInAntigravity(sessionLog) (bool, error) { return true, nil }

func readAntigravityLog(home string, l sessionLog) (*session, error) {
	s := newSession()
	if err := readLines(l.path, s.addAntigravity); err != nil {
		return nil, err
	}
	s.cwd = antigravityFolders(home)[l.id]
	data, _ := os.ReadFile(filepath.Join(antigravityDir(home), "annotations", l.id+".pbtxt"))
	if m := antigravityTitle.FindSubmatch(data); m != nil {
		s.renamed, _ = strconv.Unquote(string(m[1]))
	}
	s.unreadable = s.lastInput == ""
	return s, nil
}

func (s *session) addAntigravity(line []byte) {
	var o object
	if json.Unmarshal(line, &o) != nil {
		return
	}
	at, text := str(o, "created_at"), str(o, "content")
	step, _ := o["step_index"].(float64)
	switch str(o, "type") {
	case "USER_INPUT":
		if m := antigravityRequest.FindStringSubmatch(text); m != nil {
			text = m[1]
		}
		s.typedIn(at, text)
		s.busy = true
	case "PLANNER_RESPONSE":
		if len(s.dialogs) > 0 {
			s.answered()
			clear(s.dialogs)
		}
		calls := objects(o["tool_calls"])
		s.busy = len(calls) > 0
		ask := ""
		if !s.busy {
			ask = askIn(text)
		}
		for i, call := range calls {
			if str(call, "name") != "ask_question" {
				continue
			}
			ask = questionsIn(sub(call, "args")["questions"], "question")
			text += "\n" + ask
			s.dialogs[strconv.Itoa(int(step)+1+i)] = true
		}
		if ask != "" || !s.busy {
			s.speak("antigravity", at, text, ask)
		}
	case "GENERIC":
		if number := strconv.Itoa(int(step)); s.dialogs[number] {
			s.answered()
			delete(s.dialogs, number)
		}
		if strings.HasPrefix(str(o, "status"), "CANCEL") {
			s.busy = false
		}
	}
}
