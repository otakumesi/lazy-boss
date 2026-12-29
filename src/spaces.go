package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var unnamedTab = regexp.MustCompile(`^\d*$`)

type spaceSession struct{ ID, Pane, Tab, Title, Cwd string }

type space struct {
	ID, Label string
	Sessions  []spaceSession
}

func parseSpaces(workspaces, agents []byte) ([]space, error) {
	var w struct {
		Result struct {
			Workspaces []struct {
				ID    string `json:"workspace_id"`
				Label string
			}
		}
	}
	var a struct {
		Result struct {
			Agents []struct {
				Pane    string                 `json:"pane_id"`
				Tab     string                 `json:"tab_id"`
				Space   string                 `json:"workspace_id"`
				Title   string                 `json:"terminal_title_stripped"`
				Session struct{ Value string } `json:"agent_session"`
				Cwd     string
			}
		}
	}
	if err := errors.Join(json.Unmarshal(workspaces, &w), json.Unmarshal(agents, &a)); err != nil {
		return nil, err
	}
	var list []space
	for _, ws := range w.Result.Workspaces {
		s := space{ID: ws.ID, Label: ws.Label}
		for _, agent := range a.Result.Agents {
			if agent.Space == ws.ID && agent.Session.Value != "" {
				s.Sessions = append(s.Sessions, spaceSession{agent.Session.Value, agent.Pane, agent.Tab, agent.Title, agent.Cwd})
			}
		}
		list = append(list, s)
	}
	return list, nil
}

func herdrSpaces(host string) ([]space, error) {
	workspaces, err := herdr(host, "workspace", "list")
	if err != nil {
		return nil, err
	}
	agents, err := herdr(host, "agent", "list")
	if err != nil {
		return nil, err
	}
	return parseSpaces(workspaces, agents)
}

func resolveSpace(list []space, name string) (id string, err error) {
	for _, s := range list {
		if s.ID == name {
			return s.ID, nil
		}
	}
	for _, s := range list {
		if s.Label != name {
			continue
		}
		if id != "" {
			return "", fmt.Errorf("more than one space is called %s; give its ID", name)
		}
		id = s.ID
	}
	return id, nil
}

func titleOf(home, id string) string {
	paths, _ := filepath.Glob(filepath.Join(projectsDir(home), "*", id+".jsonl"))
	if len(paths) == 0 {
		return ""
	}
	s, err := readLog(paths[0])
	if err != nil {
		return ""
	}
	return s.name()
}

func herdrMissing(host string, err error) bool {
	var exit *exec.ExitError
	return host == "" && !has("herdr") || errors.As(err, &exit) && exit.ExitCode() == 127
}

func listSpaces(home string) error {
	c, err := readConfig(home)
	if err != nil {
		return err
	}
	hosts := append([]string{""}, c.Servers...)
	found, failed := make([][]space, len(hosts)), make([]error, len(hosts))
	var wg sync.WaitGroup
	for i, host := range hosts {
		wg.Go(func() { found[i], failed[i] = herdrSpaces(host) })
	}
	wg.Wait()
	seen := listed{}
	for i, host := range hosts {
		name := host
		if host == "" {
			name = "this machine"
		}
		if err := failed[i]; err != nil {
			if !herdrMissing(host, err) {
				fmt.Printf("not checked: %s: %v\n", name, err)
			}
			continue
		}
		for _, s := range found[i] {
			fmt.Printf("%s  %s  [%s]\n", s.ID, s.Label, name)
			for _, one := range s.Sessions {
				seen.add(host, one.ID)
				title := one.Title
				if host == "" {
					if t := titleOf(home, one.ID); t != "" {
						title = t
					}
				}
				if title == "" {
					title = "(no title)"
				}
				asked := ""
				if c.askedAbout(one.ID) {
					asked = "  asked"
				}
				fmt.Printf("  %s  %s  %s%s\n", one.ID[:min(8, len(one.ID))], shorten(title, 80), one.Cwd, asked)
			}
		}
	}
	return seen.save(home)
}

func tabName(host, id string) (string, error) {
	out, err := herdr(host, "tab", "get", id)
	if err != nil {
		return "", err
	}
	var tab struct {
		Result struct{ Tab struct{ Label string } }
	}
	if err := json.Unmarshal(out, &tab); err != nil {
		return "", err
	}
	if unnamedTab.MatchString(tab.Result.Tab.Label) {
		return "", nil
	}
	return tab.Result.Tab.Label, nil
}

func moveToSpace(host string, list []space, from space, s spaceSession, name string) error {
	target, err := resolveSpace(list, name)
	if err != nil {
		return err
	}
	if target == from.ID {
		fmt.Println("already in", name)
		return nil
	}
	label, err := tabName(host, s.Tab)
	if err != nil {
		return err
	}
	args, labelFlag := []string{"pane", "move", s.Pane, "--no-focus", "--new-tab", "--workspace", target}, "--label"
	if target == "" {
		args, labelFlag = []string{"pane", "move", s.Pane, "--no-focus", "--new-workspace", "--label", name}, "--tab-label"
	}
	if label != "" {
		args = append(args, labelFlag, label)
	}
	if _, err := herdr(host, args...); err != nil {
		return err
	}
	if target == "" {
		fmt.Println("moved to a new space,", name)
	} else {
		fmt.Println("moved to", name)
	}
	return nil
}

func move(id, name string, hosts []string) error {
	problems := fmt.Errorf("%s is not open in herdr", id)
	for _, host := range append([]string{""}, hosts...) {
		list, err := herdrSpaces(host)
		if err != nil {
			if !herdrMissing(host, err) {
				problems = errors.Join(problems, err)
			}
			continue
		}
		for _, from := range list {
			for _, s := range from.Sessions {
				if strings.HasPrefix(s.ID, id) {
					return moveToSpace(host, list, from, s, name)
				}
			}
		}
	}
	return problems
}

func newTab(host, cwd, name string) ([]byte, error) {
	if name == "" {
		return herdr(host, "tab", "create", "--cwd", cwd, "--focus")
	}
	list, err := herdrSpaces(host)
	if err != nil {
		return nil, err
	}
	target, err := resolveSpace(list, name)
	if err != nil {
		return nil, err
	}
	if target == "" {
		return herdr(host, "workspace", "create", "--cwd", cwd, "--label", name, "--focus")
	}
	return herdr(host, "tab", "create", "--workspace", target, "--cwd", cwd, "--focus")
}
