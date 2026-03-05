package errs_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nyosegawa/linear/internal/errs"
)

func TestFormat(t *testing.T) {
	cases := []struct {
		name  string
		err   *errs.E
		wants []string
	}{
		{
			name:  "basic",
			err:   errs.New(errs.CodeNotFound, "not found"),
			wants: []string{"ERROR[NOT_FOUND]", "not found"},
		},
		{
			name:  "with hint",
			err:   errs.New(errs.CodeInvalidInput, "bad").WithHint("do this"),
			wants: []string{"ERROR[INVALID_INPUT]", "hint: do this"},
		},
		{
			name:  "with context",
			err:   errs.New(errs.CodeAPIError, "fail").WithCtx("k=v", "x=y"),
			wants: []string{"context: k=v", "context: x=y"},
		},
		{
			name:  "wrapped",
			err:   errs.Wrap(errs.CodeNetworkFailed, "timeout", errors.New("dial tcp")),
			wants: []string{"ERROR[NETWORK_FAILED]", "cause=dial tcp"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.err.Format()
			for _, want := range c.wants {
				if !strings.Contains(got, want) {
					t.Errorf("Format() missing %q\ngot: %s", want, got)
				}
			}
		})
	}
}

func TestIs(t *testing.T) {
	err := errs.New(errs.CodeNotFound, "x")
	if !errs.Is(err, errs.CodeNotFound) {
		t.Error("expected true")
	}
	if errs.Is(err, errs.CodeAuthMissing) {
		t.Error("expected false")
	}
	if errs.Is(errors.New("plain"), errs.CodeNotFound) {
		t.Error("expected false for plain error")
	}
}

func TestPrebuilt(t *testing.T) {
	cases := []struct {
		name     string
		err      *errs.E
		wantCode errs.Code
		hintHas  string
	}{
		{"api key", errs.MissingAPIKey(), errs.CodeAuthMissing, "linear.app/settings/api"},
		{"issue not found", errs.IssueNotFound("ABC-1"), errs.CodeNotFound, "ABC-123"},
		{"invalid status", errs.InvalidStatus("blah"), errs.CodeInvalidInput, "todo"},
		{"comment required", errs.CommentRequired(), errs.CodeInvalidInput, "linear update"},
		{"no git", errs.NotInGitRepo(), errs.CodeNoGitRepo, "linear init"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err.Code != c.wantCode {
				t.Errorf("code = %q, want %q", c.err.Code, c.wantCode)
			}
			if !strings.Contains(c.err.Hint, c.hintHas) {
				t.Errorf("hint %q missing %q", c.err.Hint, c.hintHas)
			}
		})
	}
}
