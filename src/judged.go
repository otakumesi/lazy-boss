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

func recordNeedsUser(home, id, endedAt string) error {
	ms, err := strconv.ParseInt(endedAt, 10, 64)
	if err != nil {
		return err
	}
	if !sessionID.MatchString(id) {
		return errors.New("not a session ID: " + id)
	}
	return writeJSON(judgedPath(home, id), time.UnixMilli(ms))
}

func judgedAsk(home, id string, s *session) (asked, ask string) {
	if s.ending == "" || s.reporting {
		return "", ""
	}
	spoke, err := time.Parse(time.RFC3339, s.spoke)
	if err != nil {
		return "", ""
	}
	var endedAt time.Time
	if readJSON(judgedPath(home, id), &endedAt) != nil || endedAt.Before(spoke) {
		return "", ""
	}
	return s.spoke, s.ending
}
