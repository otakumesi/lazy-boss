package main

import (
	"os/exec"
	"testing"
)

func TestQuoteInEveryShell(t *testing.T) {
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		if !has(shell) {
			continue
		}
		for _, folder := range []string{"/a b", "/it's", `/back\slash`, `/end\`, `/x\';echo injected;#`, `/x'\'';echo injected;#`, "/$(echo injected)`echo injected`"} {
			once := "printf %s " + quote(folder)
			for command, how := range map[string]string{once: "once", "sh -c " + quote(once): "nested in sh", shell + " -c " + quote(once): "nested"} {
				out, err := exec.Command(shell, "-c", command).CombinedOutput()
				if string(out) != folder || err != nil {
					t.Errorf("%s, %s: %q became %q (%v)", shell, how, folder, out, err)
				}
			}
		}
	}
}
