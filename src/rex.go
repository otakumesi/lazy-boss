package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const rexApp = "com.superlogical.rex"

func rex(args ...string) ([]byte, error) {
	path, err := exec.LookPath("rex")
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, "Library/Application Support", rexApp, "RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex")
	}
	return output(exec.Command(path, args...))
}

func rexJSON(into any, args ...string) error {
	out, err := rex(append(args, "--json")...)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, into)
}

type rexClient struct {
	ID    string `json:"client_id"`
	State string `json:"connection_state"`
	Info  struct{ Kind string }
	By    struct{ Transport string } `json:"principal"`
}

func appOnThisMac(clients []rexClient) string {
	for _, c := range clients {
		if c.Info.Kind == "app" && c.State == "connected" && c.By.Transport == "unix" {
			return c.ID
		}
	}
	return ""
}

func selectInRex(session, window string) error {
	var list struct{ Clients []rexClient }
	if err := rexJSON(&list, "client", "ls"); err != nil {
		return err
	}
	app := appOnThisMac(list.Clients)
	if app == "" {
		return fmt.Errorf("Rex.app is not connected")
	}
	_, err := rex("-C", app, "do", "session.select", "session_id="+session, "window_id="+window)
	return err
}

func showRex(block string) error {
	var found struct {
		Session string `json:"session_id"`
		Block   struct {
			Window string `json:"window_id"`
		}
	}
	if err := rexJSON(&found, "block", "inspect", block); err != nil {
		return err
	}
	if err := run("open", "-b", rexApp); err != nil {
		return err
	}
	if _, err := rex("focus", "-s", found.Session, block); err != nil {
		return err
	}
	refused := selectInRex(found.Session, found.Block.Window)
	if refused == nil {
		return nil
	}
	var all struct {
		Sessions []struct {
			ID    string `json:"session_id"`
			Label string
		}
	}
	if err := rexJSON(&all, "ls"); err != nil {
		return err
	}
	if len(all.Sessions) > 1 {
		for _, s := range all.Sessions {
			if s.ID == found.Session {
				fmt.Printf("Rex is in front; if it shows another session, switch to %q by hand (%v)\n", s.Label, refused)
			}
		}
	}
	return nil
}
