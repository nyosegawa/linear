package resolve_test

import (
	"testing"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/resolve"
)

func TestStateType(t *testing.T) {
	cases := []struct{ alias, want string }{
		// canonical keys
		{"todo", "unstarted"},
		{"backlog", "backlog"},
		{"planning", "unstarted"},
		{"plan_check", "unstarted"},
		{"doing", "started"},
		{"blocked", "started"},
		{"review", "started"},
		{"done", "completed"},
		{"cancel", "canceled"},
		{"triage", "triage"},
		// backward-compat aliases
		{"in-progress", "started"},
		{"inprogress", "started"},
		{"started", "started"},
		{"completed", "completed"},
		{"cancelled", "canceled"},
		{"canceled", "canceled"},
		// case insensitive
		{"TODO", "unstarted"},
		{"DOING", "started"},
		{"BLOCKED", "started"},
		// empty
		{"", ""},
	}
	for _, c := range cases {
		t.Run(c.alias, func(t *testing.T) {
			got, err := resolve.StateType(c.alias)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Errorf("StateType(%q) = %q, want %q", c.alias, got, c.want)
			}
		})
	}
}

func TestStateTypeInvalid(t *testing.T) {
	_, err := resolve.StateType("flying")
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT, got %v", err)
	}
}

func TestResolveState(t *testing.T) {
	cases := []struct {
		alias    string
		wantName string
		wantType string
	}{
		{"doing", "In Progress", "started"},
		{"in-progress", "In Progress", "started"},
		{"todo", "Todo", "unstarted"},
		{"blocked", "Blocked", "started"},
		{"review", "In Review", "started"},
		{"planning", "Planning", "unstarted"},
		{"plan_check", "Plan Check", "unstarted"},
		{"done", "Done", "completed"},
		{"cancel", "Canceled", "canceled"},
		{"cancelled", "Canceled", "canceled"},
		{"completed", "Done", "completed"},
		{"DOING", "In Progress", "started"},
	}
	for _, c := range cases {
		t.Run(c.alias, func(t *testing.T) {
			name, typ, err := resolve.ResolveState(c.alias)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if name != c.wantName || typ != c.wantType {
				t.Errorf("ResolveState(%q) = (%q, %q), want (%q, %q)", c.alias, name, typ, c.wantName, c.wantType)
			}
		})
	}
}

func TestResolveStateInvalid(t *testing.T) {
	_, _, err := resolve.ResolveState("flying")
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT, got %v", err)
	}
}

func TestResolveStateEmpty(t *testing.T) {
	_, _, err := resolve.ResolveState("")
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT for empty alias, got %v", err)
	}
}

func TestGlobalConfig(t *testing.T) {
	// LoadGlobalConfig returns zero-value when file is missing (never errors)
	t.Setenv("HOME", t.TempDir())
	gc := resolve.LoadGlobalConfig()
	if gc.TeamID != "" || gc.Language != "" || gc.PingURL != "" {
		t.Errorf("expected empty global config, got %+v", gc)
	}
}

func TestGlobalConfigSaveLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	gc := &resolve.GlobalConfig{
		TeamID:   "t1",
		TeamKey:  "SAK",
		TeamName: "Sakasegawa",
		Language: "Japanese",
		PingURL:  "http://localhost:9999/ping",
	}
	if err := resolve.SaveGlobalConfig(gc); err != nil {
		t.Fatal(err)
	}

	loaded := resolve.LoadGlobalConfig()
	if loaded.TeamID != "t1" || loaded.TeamKey != "SAK" || loaded.TeamName != "Sakasegawa" {
		t.Errorf("global config team mismatch: %+v", loaded)
	}
	if loaded.Language != "Japanese" || loaded.PingURL != "http://localhost:9999/ping" {
		t.Errorf("global config prefs mismatch: %+v", loaded)
	}
}
