package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpload(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, filepath.Dir(remoteBinary))
	old := filepath.Join(dir, plugin+"-0.0.1")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"sh", "fish"} {
		if !has(shell) {
			continue
		}
		upload := func(data string) error {
			cmd := exec.Command(shell, "-c", uploadCommand(len("helper")))
			cmd.Dir, cmd.Stdin = home, strings.NewReader(data)
			return cmd.Run()
		}
		for _, cut := range []string{"", "help"} {
			before, _ := filepath.Glob(dir + "/*")
			if upload(cut) == nil {
				t.Errorf("%s: an upload cut to %q was accepted", shell, cut)
			}
			if after, _ := filepath.Glob(dir + "/*"); strings.Join(after, " ") != strings.Join(before, " ") {
				t.Errorf("%s: a cut upload changed %v to %v", shell, before, after)
			}
		}
		if err := upload("helper"); err != nil {
			t.Errorf("%s: %v", shell, err)
		}
		if files, _ := filepath.Glob(dir + "/*"); len(files) != 1 || files[0] != filepath.Join(home, remoteBinary) {
			t.Errorf("%s: left %v", shell, files)
		}
		if data, _ := os.ReadFile(filepath.Join(home, remoteBinary)); string(data) != "helper" {
			t.Errorf("%s: installed %q", shell, data)
		}
	}
}
