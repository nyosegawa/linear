package git

import "testing"

func TestParseName(t *testing.T) {
	cases := []struct{ url, want string }{
		{"git@github.com:owner/repo.git", "owner/repo"},
		{"git@github.com:owner/repo", "owner/repo"},
		{"https://github.com/owner/repo.git", "owner/repo"},
		{"https://github.com/owner/repo", "owner/repo"},
		{"git@gitlab.com:group/sub/repo.git", "group/sub/repo"},
		{"https://github.com/org/repo.git", "org/repo"},
	}
	for _, c := range cases {
		t.Run(c.url, func(t *testing.T) {
			if got := parseName(c.url); got != c.want {
				t.Errorf("parseName(%q) = %q, want %q", c.url, got, c.want)
			}
		})
	}
}
