package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

const usage = `usage:
  lazy-boss list                    questions waiting for a reply, oldest first, then the other running sessions
  lazy-boss read ID                 the end of that session's conversation
  lazy-boss open [-n] ID [SPACE]    go to that session (-n: only say where it is; SPACE: the herdr space to resume it in)
  lazy-boss spaces                  herdr spaces and the sessions in them
  lazy-boss spaces asked ID...      remember that the user was asked how to arrange these sessions
  lazy-boss move ID SPACE           move an open session to a herdr space, by ID or name; an unknown name makes a new one
  lazy-boss hold NAME REASON        hide a project folder name or a session ID until unhold
  lazy-boss unhold NAME
  lazy-boss done ID [REASON]        hide the current question of a session until undone
  lazy-boss undone ID
  lazy-boss server add|remove HOST  also collect from an ssh host
  lazy-boss judged ID yes|no TIME   whether the answer that ended at TIME needs the user, as list offers it
  lazy-boss judge haiku|sonnet      which model checks an answer with no clear question
  lazy-boss ask-first THING...      what Claude must never do without asking ("default", or "everything")
  lazy-boss language auto|en|ja     auto follows the language you write in
  lazy-boss setup-done              stop suggesting the setup
  lazy-boss notify on|off|test      macOS notifications, checked every 15 minutes
  lazy-boss instructions codex|agy  what the plugin tells Codex or Antigravity as a session starts
  lazy-boss draft FILE              as their editor: put the draft reply into FILE, or open $EDITOR`

var spaces = regexp.MustCompile(`[\s\x{3000}]+`)

func shorten(s string, runes int) string {
	r := []rune(strings.TrimSpace(spaces.ReplaceAllString(s, " ")))
	return string(r[:min(len(r), runes)])
}

func (q question) name() string {
	if q.Title != "" {
		return q.Title
	}
	return q.Project
}

const closedShown = 20

func shortID(id string) string {
	digits := 8
	if len(id) == 36 && id[14] == '7' {
		digits = 13
	}
	return id[:min(digits, len(id))]
}

func whereabouts(project, host, agent string) string {
	where := clean(project, 40) + ", " + cmp.Or(host, "this machine")
	if a, other := agentCalled(agent); other {
		where += ", " + a.name
	}
	return where
}

func (l live) print(now time.Time) {
	state := clean(l.Status, 20) + " for " + english.waited(now.Sub(l.Since))
	if l.Status == "closed" {
		state = "last active " + english.waited(now.Sub(l.Since)) + " ago"
	}
	fmt.Printf("  %s  %s  [%s]  %s\n", shortID(l.ID), clean(l.Title, 80), whereabouts(l.Project, l.Host, l.Agent), state)
	if l.Ending != "" {
		fmt.Printf("    not judged: %s\n    lazy-boss judged %s yes|no %d\n", clean(l.Ending, 300), l.ID, l.Spoke.UnixMilli())
	}
}

func list(home string, now time.Time) error {
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	if !c.SetUp {
		fmt.Println("not set up: showing this machine only; /lazy-boss:init sets where to collect from, notifications, what Claude must ask first, and the language")
	}
	sum, failed := collect(home, c.Servers, now)
	seen := listed{}
	for _, q := range sum.Questions {
		seen.add(q.Host, q.ID)
	}
	for _, l := range sum.Live {
		seen.add(l.Host, l.ID)
	}
	open, held := c.split(sum.Questions)
	slices.SortFunc(open, func(a, b question) int { return a.Asked.Compare(b.Asked) })
	fmt.Printf("waiting: %d\n", len(open))
	for _, q := range open {
		fmt.Printf("\n%s  %s  [%s]  asked %s (%s ago)\n  %s\n", shortID(q.ID), q.name(), whereabouts(q.Project, q.Host, q.Agent),
			q.Asked.Local().Format("2006-01-02 15:04 MST"), english.waited(now.Sub(q.Asked)), shorten(q.Ask, 300))
	}
	rest := c.notWaiting(sum.Live, open)
	slices.SortFunc(rest, func(a, b live) int { return b.Since.Compare(a.Since) })
	var running, closed []live
	for _, l := range rest {
		if l.Status == "closed" {
			closed = append(closed, l)
		} else {
			running = append(running, l)
		}
	}
	if len(running) > 0 {
		fmt.Printf("\nrunning, no question found: %d\n", len(running))
	}
	for _, l := range running {
		l.print(now)
		for _, q := range sum.Questions {
			if mark, done := c.finished(q); done && q.ID == l.ID {
				fmt.Printf("    marked done on %s: %s\n", c.Done[mark].Local().Format("2006-01-02"), cmp.Or(clean(c.DoneWhy[mark], 200), "no reason recorded"))
			}
		}
	}
	if len(closed) > 0 {
		fmt.Printf("\nnot known to be open, not judged: %d\n", len(closed))
	}
	for i, l := range closed {
		if i == closedShown {
			fmt.Printf("  and %d older, shown once these are judged\n", len(closed)-i)
			break
		}
		l.print(now)
	}
	for _, name := range slices.Sorted(maps.Keys(held)) {
		fmt.Printf("\non hold: %s: %s (%d)\n", name, c.Hold[name], len(held[name]))
	}
	for _, name := range slices.Sorted(maps.Keys(failed)) {
		fmt.Printf("\nnot fully checked: %s: %v\n", name, failed[name])
	}
	return seen.save(home)
}

func change(home string, edit func(*config)) error {
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	edit(&c)
	return c.save(home)
}

func changeEverywhere(home string, edit func(*config)) error {
	if err := change(home, edit); err != nil {
		return err
	}
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	return shareSettings(c, c.Servers)
}

func addServer(home, host string) error {
	if err := install(host); err != nil {
		return err
	}
	err := change(home, func(c *config) {
		if !slices.Contains(c.Servers, host) {
			c.Servers = append(c.Servers, host)
		}
	})
	if err != nil {
		return err
	}
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	installed, err := hasPlugin(host)
	if err == nil && !installed {
		fmt.Printf("the plugin is not installed on %s\n", host)
	}
	return errors.Join(err, shareSettings(c, []string{host}))
}

func command(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	now := time.Now()
	is := func(n int, words ...string) bool { return len(args) == n && slices.Equal(args[:len(words)], words) }
	switch {
	case is(1, "version"):
		fmt.Println(version)
		return nil
	case is(1, "scan"):
		sum, err := scan(home, now)
		return errors.Join(encode(sum), err)
	case is(1, "receive-settings"):
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		return receiveSettings(home, data)
	case is(2, "locate"):
		s, err := locate(home, args[1])
		if err != nil {
			return err
		}
		return encode(s)
	case is(1, "worth-judging"):
		message, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		worth, err := worthJudging(home, string(message))
		if err != nil {
			return err
		}
		return encode(worth)
	case is(4, "judged"):
		c, err := readConfig(home)
		if err != nil {
			return err
		}
		return judged(home, args[1], args[2], args[3], c.Servers)
	case is(1, "waiting"):
		rows, err := waiting(home, now)
		if err != nil {
			return err
		}
		return encode(rows)
	case is(1, "digest"):
		return digest(home, now)
	case is(1, "list"):
		return errors.Join(refreshNotifier(home), list(home, now))
	case is(2, "read"):
		if !sessionID.MatchString(args[1]) {
			return errors.New("give at least the first 8 characters of the session ID")
		}
		c, err := readConfig(home)
		if err != nil {
			return err
		}
		text, err := read(home, args[1], c.Servers)
		if err == nil {
			fmt.Println(text)
		}
		return err
	case is(1, "spaces"):
		return listSpaces(home)
	case len(args) > 2 && args[0] == "spaces" && args[1] == "asked":
		for _, id := range args[2:] {
			if !sessionID.MatchString(id) {
				return errors.New("give at least the first 8 characters of each session ID")
			}
		}
		return change(home, func(c *config) {
			for _, id := range args[2:] {
				if !c.askedAbout(id) {
					c.SpacesAsked = append(c.SpacesAsked, id)
				}
			}
		})
	case is(3, "move"):
		if !sessionID.MatchString(args[1]) {
			return errors.New("give at least the first 8 characters of the session ID")
		}
		c, err := readConfig(home)
		if err != nil {
			return err
		}
		return move(args[1], args[2], c.Servers)
	case len(args) > 1 && args[0] == "open":
		rest := args[1:]
		onlySay := rest[0] == "-n"
		if onlySay {
			rest = rest[1:]
		}
		if len(rest) < 1 || len(rest) > 2 {
			return errors.New(usage)
		}
		id, space := rest[0], strings.Join(rest[1:], "")
		if !sessionID.MatchString(id) {
			return errors.New("give at least the first 8 characters of the session ID")
		}
		c, err := readConfig(home)
		if err != nil {
			return err
		}
		p, err := find(home, id, space, c.Servers)
		if err != nil {
			return err
		}
		fmt.Println(p.where)
		if p.move == nil || onlySay {
			return nil
		}
		return p.move()
	case is(2, "instructions", "codex"), is(2, "instructions", "agy"):
		return instruct(home, args[1])
	case is(2, "draft"):
		return editDraft(home, args[1])
	case is(1, "setup-done"):
		return change(home, func(c *config) { c.SetUp = true })
	case is(3, "hold"):
		return change(home, func(c *config) { c.Hold[args[1]] = args[2] })
	case is(2, "unhold"):
		return change(home, func(c *config) { delete(c.Hold, args[1]) })
	case is(2, "done"), is(3, "done"), is(2, "undone"):
		if !sessionID.MatchString(args[1]) {
			return errors.New("give at least the first 8 characters of the session ID")
		}
		return change(home, func(c *config) {
			if args[0] == "undone" {
				c.reopen(args[1])
			} else {
				c.finish(args[1], strings.Join(args[2:], ""), now)
			}
		})
	case is(3, "server", "add"):
		host := args[2]
		if !hostName.MatchString(host) {
			return fmt.Errorf("not a host name: %q", host)
		}
		return addServer(home, host)
	case is(3, "server", "remove"):
		return change(home, func(c *config) {
			c.Servers = slices.DeleteFunc(c.Servers, func(h string) bool { return h == args[2] })
		})
	case is(2, "notify", "on"):
		return notifyOn(home)
	case is(2, "notify", "off"):
		return notifyOff(home)
	case is(2, "notify", "test"):
		c, err := readConfig(home)
		if err != nil {
			return err
		}
		return show("lazy-boss", c.wording().test)
	case is(2, "language") && slices.Contains([]string{"auto", "en", "ja"}, args[1]):
		return changeEverywhere(home, func(c *config) { c.Language = strings.TrimPrefix(args[1], "auto") })
	case is(2, "judge") && slices.Contains([]string{"haiku", "sonnet"}, args[1]):
		return changeEverywhere(home, func(c *config) { c.Judge = args[1] })
	case is(2, "ask-first", "default"):
		return changeEverywhere(home, func(c *config) { c.AskFirst = nil })
	case len(args) > 1 && args[0] == "ask-first":
		return changeEverywhere(home, func(c *config) { c.AskFirst = args[1:] })
	}
	return errors.New(usage)
}

func main() {
	if err := command(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
