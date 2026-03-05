package git

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
)

type Repo struct {
	Root string
	Name string // "owner/repo" from git remote origin
}

func Detect() (*Repo, error) {
	root, err := run("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	r := &Repo{Root: root}
	if url, err := run("remote", "get-url", "origin"); err == nil {
		r.Name = parseName(url)
	}
	return r, nil
}

func parseName(url string) string {
	url = strings.TrimSuffix(strings.TrimSpace(url), ".git")
	if m := regexp.MustCompile(`^git@[^:]+:(.+)$`).FindStringSubmatch(url); len(m) == 2 {
		return m[1]
	}
	if m := regexp.MustCompile(`^https?://[^/]+/(.+)$`).FindStringSubmatch(url); len(m) == 2 {
		return m[1]
	}
	return url
}

func run(args ...string) (string, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}
