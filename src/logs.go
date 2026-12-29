package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const plugin = "lazy-boss"

var notTyped = []string{"<task-notification", "<local-command", "<system-reminder", "<bash-", "<command-name>",
	"<command-message>", "Base directory for this skill", "Caveat:", "[Request interrupted"}

type object = map[string]any

type question struct {
	Asked                         time.Time
	Host, ID, Project, Title, Ask string
	Agent                         string `json:",omitempty"`
}

type summary struct {
	LastInput time.Time
	Questions []question
	Live      []live
}

type session struct {
	cwd, title, renamed, lastInput string
	asked, ask, ending, spoke      string
	reporting, busy, unreadable    bool
	scripted                       bool
	dialogs                        map[string]bool
	recent                         []string
}

func str(o object, key string) string { s, _ := o[key].(string); return s }
func sub(o object, key string) object { m, _ := o[key].(object); return m }
func flag(o object, key string) bool  { b, _ := o[key].(bool); return b }

func objects(v any) (list []object) {
	items, _ := v.([]any)
	for _, item := range items {
		if o, ok := item.(object); ok {
			list = append(list, o)
		}
	}
	return
}

func plain(content any) string {
	if s, ok := content.(string); ok {
		return s
	}
	var texts []string
	for _, o := range objects(content) {
		if t := str(o, "type"); t == "text" || t == "output_text" {
			texts = append(texts, str(o, "text"))
		}
	}
	return strings.Join(texts, "\n")
}

func typed(text string) bool {
	for _, prefix := range notTyped {
		if strings.HasPrefix(text, prefix) {
			return false
		}
	}
	return text != ""
}

const recentKept = 6

func (s *session) keep(who, at, text string) {
	if text = strings.TrimSpace(text); text == "" {
		return
	}
	s.recent = append(s.recent, "## "+who+" "+at+"\n\n"+text[tailStart(text, 3000):])
	s.recent = s.recent[max(0, len(s.recent)-recentKept):]
}

func (s *session) name() string {
	if s.renamed != "" {
		return s.renamed
	}
	return s.title
}

func (s *session) answered() { s.asked, s.ask, s.ending, s.reporting = "", "", "", false }

func (s *session) said(at, ask string) {
	if ask != "" && !s.reporting {
		s.asked, s.ask = at, ask
	}
}

func (s *session) typedIn(at, text string) {
	if s.title == "" {
		s.title = shorten(text, 60)
	}
	s.lastInput = max(s.lastInput, at)
	s.answered()
	s.keep("user", at, text)
}

func questionsIn(list any, field string) string {
	var questions []string
	for _, q := range objects(list) {
		if text := str(q, field); text != "" {
			questions = append(questions, text)
		}
	}
	return strings.Join(questions, " / ")
}

func (s *session) speak(who, at, text, ask string) {
	s.said(at, ask)
	if strings.TrimSpace(text) != "" {
		s.ending, s.spoke = ending(text), at
	}
	s.keep(who, at, text)
}

func (s *session) add(line []byte) {
	var o object
	if json.Unmarshal(line, &o) != nil {
		return
	}
	if t := str(o, "aiTitle"); t != "" {
		s.title = t
	}
	if t := str(o, "customTitle"); t != "" {
		s.renamed = t
	}
	if s.cwd == "" {
		s.cwd = str(o, "cwd")
	}
	if from := str(o, "entrypoint"); from != "" {
		s.scripted = strings.HasPrefix(from, "sdk-")
	}
	if flag(o, "isSidechain") || flag(o, "isMeta") || flag(o, "isCompactSummary") {
		return
	}
	at, content := str(o, "timestamp"), sub(o, "message")["content"]
	attachment := sub(o, "attachment")
	origin := str(sub(o, "origin"), "kind")
	if origin == "" {
		origin = str(sub(attachment, "origin"), "kind")
	}
	if origin == "human" {
		s.lastInput = max(s.lastInput, at)
	}
	switch str(o, "type") {
	case "assistant":
		text := plain(content)
		ask := askIn(text)
		for _, block := range objects(content) {
			if str(block, "type") != "tool_use" {
				continue
			}
			input := sub(block, "input")
			switch str(block, "name") {
			case "Skill":
				s.reporting = s.reporting || strings.HasPrefix(str(input, "skill"), plugin+":")
			case "AskUserQuestion":
				s.dialogs[str(block, "id")] = true
				ask = questionsIn(input["questions"], "question")
				text += "\n" + ask
			}
		}
		s.speak("claude", at, text, ask)
	case "user":
		text := strings.TrimSpace(plain(content))
		if strings.Contains(text, "<command-name>/"+plugin+":") {
			s.reporting = true
			return
		}
		dialog := false
		for _, block := range objects(content) {
			dialog = dialog || s.dialogs[str(block, "tool_use_id")]
		}
		if dialog || typed(text) && (origin == "" || origin == "human") {
			s.answered()
			s.keep("user", at, text)
		}
	case "attachment":
		if str(attachment, "type") == "queued_command" && origin == "human" {
			s.answered()
			s.keep("user", at, plain(attachment["prompt"]))
		}
	}
}

func newSession() *session { return &session{dialogs: map[string]bool{}} }

func readLines(path string, add func([]byte)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		add(line)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func readLog(path string) (*session, error) {
	s := newSession()
	return s, readLines(path, s.add)
}

type sessionLog struct{ agent, id, path string }

func (l sessionLog) read(home string) (*session, error) {
	if a, other := agentCalled(l.agent); other {
		return a.read(home, l)
	}
	return readLog(l.path)
}

func findLog(home, id string) (found sessionLog, err error) {
	paths, err := filepath.Glob(filepath.Join(projectsDir(home), "*", id+"*.jsonl"))
	if err != nil {
		return
	}
	logs := map[string]sessionLog{}
	for _, path := range paths {
		full := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		logs[full] = sessionLog{"", full, path}
	}
	for _, a := range otherAgents {
		for _, log := range a.logs(home) {
			if !strings.HasPrefix(log.id, id) {
				continue
			}
			if byUser, _ := a.byUser(log); byUser {
				logs[log.id] = log
			}
		}
	}
	if len(logs) > 1 {
		return found, fmt.Errorf("%s matches %d sessions; give more digits", id, len(logs))
	}
	for _, found = range logs {
	}
	return
}

func projectsDir(home string) string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "projects")
	}
	return filepath.Join(home, ".claude", "projects")
}

func scanClaude(home string) (sum summary, problems error) {
	sum.Live = liveSessions(home)
	paths, err := filepath.Glob(filepath.Join(projectsDir(home), "*", "*.jsonl"))
	if err != nil {
		return sum, err
	}
	for _, path := range paths {
		s, err := readLog(path)
		if err != nil {
			problems = errors.Join(problems, err)
			continue
		}
		if s.scripted {
			continue
		}
		id := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		undecided := s.judge(home, id)
		for i := range sum.Live {
			if l := &sum.Live[i]; l.ID == id && l.Status == "idle" && undecided {
				l.Ending = s.ending
				l.Spoke, _ = time.Parse(time.RFC3339, s.spoke)
			}
		}
		problems = errors.Join(problems, sum.include(s, "", id, path))
	}
	return sum, problems
}

func (sum *summary) include(s *session, agent, id, path string) error {
	if t, err := time.Parse(time.RFC3339, s.lastInput); err == nil && t.After(sum.LastInput) {
		sum.LastInput = t
	}
	if s.ask == "" {
		return nil
	}
	asked, err := time.Parse(time.RFC3339, s.asked)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	sum.Questions = append(sum.Questions, question{asked, "", id, filepath.Base(s.cwd), s.name(), s.ask, agent})
	return nil
}

func (sum *summary) merge(part summary) {
	sum.Questions = append(sum.Questions, part.Questions...)
	sum.Live = append(sum.Live, part.Live...)
	if part.LastInput.After(sum.LastInput) {
		sum.LastInput = part.LastInput
	}
}

func scan(home string, now time.Time) (summary, error) {
	sum, err := scanClaude(home)
	for _, a := range otherAgents {
		part, problems := a.scan(home, now)
		sum.merge(part)
		err = errors.Join(err, problems)
	}
	return sum, err
}
