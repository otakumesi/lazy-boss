package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type settings struct {
	Language string   `json:"language,omitempty"`
	AskFirst []string `json:"askFirst,omitempty"`
	Judge    string   `json:"judge,omitempty"`
}

type config struct {
	SetUp bool `json:"setUp"`
	settings
	Servers []string             `json:"servers"`
	Hold    map[string]string    `json:"hold"`
	Done    map[string]time.Time `json:"done"`

	SpacesAsked []string `json:"spacesAsked,omitempty"`
}

func stateDir(home string) string { return filepath.Join(home, ".claude", plugin) }

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(path, append(data, '\n'), 0o600)
}

func replaceFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readConfig(home string) (c config, err error) {
	err = readJSON(filepath.Join(stateDir(home), "config.json"), &c)
	if c.Servers == nil {
		c.Servers = []string{}
	}
	if c.Hold == nil {
		c.Hold = map[string]string{}
	}
	if c.Done == nil {
		c.Done = map[string]time.Time{}
	}
	return
}

func (c config) save(home string) error {
	return writeJSON(filepath.Join(stateDir(home), "config.json"), c)
}

func (c config) holding(q question) (name, reason string) {
	for name, reason := range c.Hold {
		if name == q.Project || len(name) >= 8 && strings.HasPrefix(q.ID, name) {
			return name, reason
		}
	}
	return "", ""
}

func (c config) askedAbout(id string) bool {
	return slices.ContainsFunc(c.SpacesAsked, func(asked string) bool { return strings.HasPrefix(id, asked) })
}

func (c config) finished(q question) bool {
	for id, at := range c.Done {
		if strings.HasPrefix(q.ID, id) && !q.Asked.After(at) {
			return true
		}
	}
	return false
}

func (c config) split(all []question) (open []question, held map[string][]question) {
	held = map[string][]question{}
	for _, q := range all {
		if c.finished(q) {
			continue
		}
		if name, _ := c.holding(q); name != "" {
			held[name] = append(held[name], q)
			continue
		}
		open = append(open, q)
	}
	return
}
