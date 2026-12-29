package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const version = "0.4.0"

const remoteBinary = ".claude/" + plugin + "/" + plugin + "-" + version

var hostName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@-]*$`)

var outsideQuotes = strings.NewReplacer(`'`, `'\''`, `\`, `'\\'`)

// fish, unlike POSIX shells, reads a backslash inside single quotes as an escape.
func quote(s string) string { return "'" + outsideQuotes.Replace(s) + "'" }

const (
	answerTime = time.Minute
	uploadTime = 5 * time.Minute
)

func ssh(host, command string, stdin []byte) ([]byte, error) {
	return sshWithin(answerTime, host, command, stdin)
}

func sshWithin(limit time.Duration, host, command string, stdin []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15", host, command)
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.WaitDelay = time.Second
	out, err := output(cmd)
	if ctx.Err() != nil {
		return nil, fmt.Errorf("no answer from %s within %s", host, limit)
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	return out, err
}

func output(cmd *exec.Cmd) ([]byte, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		err = fmt.Errorf("%s: %w %s", filepath.Base(cmd.Path), err, strings.TrimSpace(stderr.String()))
	}
	return out, err
}

func binaryFor(uname string) (string, error) {
	fields := strings.Fields(uname)
	arch := map[string]string{"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
	if len(fields) != 2 || arch[fields[1]] == "" || fields[0] != "Linux" && fields[0] != "Darwin" {
		return "", fmt.Errorf("unsupported system: %q", uname)
	}
	self, err := executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(self), plugin+"-"+strings.ToLower(fields[0])+"-"+arch[fields[1]]), nil
}

func executable() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(self)
}

func uploadCommand(size int) string {
	return "sh -c " + quote(fmt.Sprintf(`new=%s.$$.new
mkdir -p %s && cat > "$new" && [ "$(wc -c < "$new")" -eq %d ] && chmod 755 "$new" && rm -f %[2]s/%[4]s-[0-9]*[0-9] && mv "$new" %[1]s && exit
rm -f "$new"
echo "the helper did not arrive whole" >&2
exit 1`, remoteBinary, filepath.Dir(remoteBinary), size, plugin))
}

func install(host string) error {
	uname, err := ssh(host, "uname -sm", nil)
	if err != nil {
		return err
	}
	path, err := binaryFor(string(uname))
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = sshWithin(uploadTime, host, uploadCommand(len(data)), data)
	return err
}

func runHelper(host, args string, stdin []byte) ([]byte, error) {
	command := remoteBinary + " " + args
	out, err := ssh(host, command, stdin)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 127 {
		if err = install(host); err != nil {
			return nil, fmt.Errorf("could not update the helper: %w", err)
		}
		out, err = ssh(host, command, stdin)
	}
	return out, err
}

func hasPlugin(host string) (bool, error) {
	out, err := ssh(host, fmt.Sprintf(`grep -qs '"%s@' ~/.claude/plugins/installed_plugins.json && echo yes || echo no`, plugin), nil)
	return strings.TrimSpace(string(out)) == "yes", err
}

func shareSettings(c config, hosts []string) error {
	data, err := json.Marshal(c.settings)
	if err != nil {
		return err
	}
	var failed error
	for _, host := range hosts {
		if _, err := runHelper(host, "receive-settings", data); err != nil {
			failed = errors.Join(failed, fmt.Errorf("saved here, but not on %s: %w", host, err))
		}
	}
	return failed
}

func receiveSettings(home string, data []byte) error {
	var s settings
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return change(home, func(c *config) { c.settings = s })
}

func scanServer(host string) (sum summary, err error) {
	out, err := runHelper(host, "scan", nil)
	if len(out) > 0 {
		err = errors.Join(err, json.Unmarshal(out, &sum))
	}
	for i := range sum.Questions {
		sum.Questions[i].Host = host
	}
	for i := range sum.Live {
		sum.Live[i].Host = host
	}
	return
}

func scanAll(home string, hosts []string) (sum summary, failed map[string]error) {
	failed = map[string]error{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	merge := func(name string, part summary, err error) {
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			failed[name] = err
		}
		sum.Questions = append(sum.Questions, part.Questions...)
		sum.Live = append(sum.Live, part.Live...)
		if part.LastInput.After(sum.LastInput) {
			sum.LastInput = part.LastInput
		}
	}
	for _, host := range hosts {
		wg.Go(func() {
			part, err := scanServer(host)
			merge(host, part, err)
		})
	}
	part, err := scan(home)
	merge("this machine", part, err)
	wg.Wait()
	return
}
