package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	idleAfter  = 30 * time.Minute
	whileBusy  = 3 * time.Hour
	namesShown = 3
	label      = "local.lazy-boss"
)

type sentDigest struct {
	At    time.Time
	Asked map[string]time.Time
}

func (d sentDigest) has(q question) bool { return d.Asked[q.ID].Equal(q.Asked) }

func due(open []question, lastInput time.Time, last sentDigest, now time.Time) []question {
	var fresh, known []question
	for _, q := range open {
		if now.Sub(q.Asked) < idleAfter {
			continue
		}
		if last.has(q) {
			known = append(known, q)
		} else {
			fresh = append(fresh, q)
		}
	}
	send := now.Sub(last.At) >= whileBusy
	if now.Sub(lastInput) >= idleAfter {
		send = last.At.Before(lastInput) || len(fresh) > 0
	}
	if !send {
		return nil
	}
	return append(fresh, known...)
}

type wording struct{ title, fresh, more, unreachable, days, hours, open, close, test string }

var (
	english  = wording{"%d waiting for your reply", "New: ", "%d more", "could not check %s", "%.0fd", "%.0fh", " (", ")", "Test notification"}
	japanese = wording{"返事待ち %d件", "新: ", "ほか%d件", "%s は確かめられず", "%.0f日", "%.0f時間", "（", "）", "通知のテスト"}
)

func (c config) wording() wording {
	switch c.Language {
	case "ja":
		return japanese
	case "en":
		return english
	}
	out, _ := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	if first := strings.Trim(string(out), "(\n \""); strings.HasPrefix(first, "ja") {
		return japanese
	}
	return english
}

func (w wording) waited(d time.Duration) string {
	if d >= 48*time.Hour {
		return fmt.Sprintf(w.days, d.Hours()/24)
	}
	return fmt.Sprintf(w.hours, d.Hours())
}

func (w wording) compose(list []question, last sentDigest, failed []string, now time.Time) (title, body string) {
	var items []string
	for _, q := range list[:min(len(list), namesShown)] {
		item := q.name() + w.open + w.waited(now.Sub(q.Asked)) + w.close
		if !last.has(q) {
			item = w.fresh + item
		}
		items = append(items, item)
	}
	if rest := len(list) - len(items); rest > 0 {
		items = append(items, fmt.Sprintf(w.more, rest))
	}
	for _, host := range failed {
		items = append(items, fmt.Sprintf(w.unreachable, host))
	}
	return fmt.Sprintf(w.title, len(list)), strings.Join(items, " / ")
}

func osc777(title, body string) string {
	clean := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, s)
	}
	return "\x1b]777;notify;" + strings.ReplaceAll(clean(title), ";", " ") + ";" + clean(body) + "\a"
}

func ottyTerminal() string {
	out, _ := exec.Command("pgrep", "-x", "herdr|zsh|bash|fish|claude|codex|agy").Output()
	for _, pid := range strings.Fields(string(out)) {
		out, _ := exec.Command("ps", "-Eww", "-p", pid, "-o", "tty=,command=").Output()
		line := string(out)
		if strings.HasPrefix(line, "ttys") && strings.Contains(line, " OTTY_PANE_ID=") && !strings.Contains(line, " HERDR_ENV=") {
			return "/dev/" + strings.Fields(line)[0]
		}
	}
	return ""
}

func show(title, body string) error {
	if tty := ottyTerminal(); tty != "" {
		return os.WriteFile(tty, []byte(osc777(title, body)), 0)
	}
	_, err := output(exec.Command("osascript", "-e", "on run argv", "-e",
		"display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run", "--", title, body))
	return err
}

func digest(home string, now time.Time) error {
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	statePath := filepath.Join(stateDir(home), "notified.json")
	var last sentDigest
	if err := readJSON(statePath, &last); err != nil {
		return err
	}
	sum, failed := collect(home, c.Servers, now)
	var problems error
	for name, err := range failed {
		problems = errors.Join(problems, fmt.Errorf("%s %s: %w", now.Format(time.DateTime), name, err))
	}
	open, _ := c.split(sum.Questions)
	slices.SortFunc(open, func(a, b question) int { return a.Asked.Compare(b.Asked) })
	list := due(open, sum.LastInput, last, now)
	if len(list) == 0 {
		return problems
	}
	title, body := c.wording().compose(list, last, slices.Sorted(maps.Keys(failed)), now)
	if err := show(title, body); err != nil {
		return errors.Join(problems, err)
	}
	next := sentDigest{now, map[string]time.Time{}}
	if len(failed) > 0 {
		maps.Copy(next.Asked, last.Asked)
	}
	for _, q := range list {
		next.Asked[q.ID] = q.Asked
	}
	return errors.Join(problems, writeJSON(statePath, next))
}

func notifierPath(home string) string { return filepath.Join(stateDir(home), "notifier") }

func plistPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist")
}

func copyNotifier(home string) error {
	self, err := executable()
	if err != nil || self == notifierPath(home) {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	return replaceFile(notifierPath(home), data, 0o755)
}

func refreshNotifier(home string) error {
	if _, err := os.Stat(notifierPath(home)); err != nil {
		return nil
	}
	if out, err := exec.Command(notifierPath(home), "version").Output(); err == nil && strings.TrimSpace(string(out)) == version {
		return nil
	}
	return copyNotifier(home)
}

func escape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func domain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func notifyOn(home string) error {
	if err := copyNotifier(home); err != nil {
		return err
	}
	environment := ""
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		environment = "<key>EnvironmentVariables</key><dict><key>CLAUDE_CONFIG_DIR</key><string>" + escape(dir) + "</string></dict>\n"
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + label + `</string>
<key>ProgramArguments</key><array><string>` + escape(notifierPath(home)) + `</string><string>digest</string></array>
<key>StartInterval</key><integer>900</integer>
` + environment + `<key>StandardErrorPath</key><string>` + escape(filepath.Join(stateDir(home), "notify.log")) + `</string>
</dict></plist>
`
	if err := os.MkdirAll(filepath.Dir(plistPath(home)), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(plistPath(home), []byte(plist), 0o644); err != nil {
		return err
	}
	exec.Command("launchctl", "bootout", domain()+"/"+label).Run()
	var err error
	for range 5 {
		if _, err = output(exec.Command("launchctl", "bootstrap", domain(), plistPath(home))); err == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return err
}

func notifyOff(home string) error {
	exec.Command("launchctl", "bootout", domain()+"/"+label).Run()
	for _, path := range []string{plistPath(home), notifierPath(home)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func encode(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }
