package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func judgedPath(home, id string) string {
	return filepath.Join(stateDir(home), "judged", id+".json")
}

func worthJudging(home, message string) (bool, error) {
	if _, err := os.Stat(filepath.Join(stateDir(home), "config.json")); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return askIn(message) == "", nil
}

type verdict struct {
	EndedAt   time.Time
	NeedsUser bool
}

func recordVerdict(home, id string, v verdict) error {
	var last verdict
	if readJSON(judgedPath(home, id), &last) == nil && last.EndedAt.After(v.EndedAt) {
		return nil
	}
	return writeJSON(judgedPath(home, id), v)
}

func judged(home, id, answer, endedAt string, hosts []string) error {
	ms, err := strconv.ParseInt(endedAt, 10, 64)
	if err != nil || ms <= 0 {
		return errors.New("not a time in milliseconds: " + endedAt)
	}
	if !sessionID.MatchString(id) || len(id) != 36 {
		return errors.New("not a full session ID: " + id)
	}
	if answer != "yes" && answer != "no" {
		return errors.New("say yes or no, not " + answer)
	}
	if paths, _ := filepath.Glob(filepath.Join(projectsDir(home), "*", id+".jsonl")); len(paths) == 0 {
		if host, _, err := listedOn(home, id, hosts); err == nil {
			_, err := runHelper(host, "judged "+id+" "+answer+" "+endedAt, nil)
			return err
		}
	}
	return recordVerdict(home, id, verdict{time.UnixMilli(ms), answer == "yes"})
}

func verdictOn(home, id string, spoke time.Time) (needsUser, known bool) {
	var v verdict
	if readJSON(judgedPath(home, id), &v) != nil || v.EndedAt.Before(spoke) {
		return false, false
	}
	return v.NeedsUser, true
}

func (s *session) judge(home, id string) (undecided bool) {
	if s.ask != "" || s.ending == "" || s.reporting {
		return false
	}
	spoke, err := time.Parse(time.RFC3339, s.spoke)
	if err != nil {
		return false
	}
	needsUser, known := verdictOn(home, id, spoke)
	if needsUser {
		s.asked, s.ask = s.spoke, s.ending
	}
	return !known
}
