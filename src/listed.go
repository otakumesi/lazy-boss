package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Claude may run `read` unasked, so a server is only ever sent an ID that it listed itself.
type listed map[string][]string

func listedPath(home string) string { return filepath.Join(stateDir(home), "listed.json") }

func (l listed) add(host, id string) {
	if host != "" && len(id) == 36 && sessionID.MatchString(id) && !slices.Contains(l[host], id) {
		l[host] = append(l[host], id)
	}
}

func (l listed) save(home string) error {
	all := listed{}
	if err := readJSON(listedPath(home), &all); err != nil {
		return err
	}
	for host, ids := range l {
		for _, id := range ids {
			all.add(host, id)
		}
	}
	return writeJSON(listedPath(home), all)
}

func listedOn(home, id string, hosts []string) (host, full string, err error) {
	all := listed{}
	if err := readJSON(listedPath(home), &all); err != nil {
		return "", "", err
	}
	for _, h := range hosts {
		for _, known := range all[h] {
			if !strings.HasPrefix(known, id) {
				continue
			}
			if full != "" {
				return "", "", fmt.Errorf("%s matches more than one listed session; give more digits", id)
			}
			host, full = h, known
		}
	}
	if full == "" {
		return "", "", fmt.Errorf("no session starts with %s on this machine or in what the servers listed; run `lazy-boss list` or `lazy-boss spaces`, then try again", id)
	}
	return host, full, nil
}
