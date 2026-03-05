package cmd

import (
	"testing"

	"github.com/nyosegawa/linear/internal/errs"
)

func TestNormalizeID(t *testing.T) {
	cases := []struct{ input, key, want string }{
		{"ABC-123", "ABC", "ABC-123"},
		{"abc-123", "ABC", "ABC-123"},
		{"123", "ABC", "ABC-123"},
		{"42", "FRN", "FRN-42"},
		{"123", "", "123"},
		{" ABC-1 ", "ABC", "ABC-1"},
	}
	for _, c := range cases {
		t.Run(c.input+"/"+c.key, func(t *testing.T) {
			if got := normalizeID(c.input, c.key); got != c.want {
				t.Errorf("normalizeID(%q, %q) = %q, want %q", c.input, c.key, got, c.want)
			}
		})
	}
}

func TestUpdateRequiresComment(t *testing.T) {
	cases := []struct {
		args     []string
		wantCode errs.Code
	}{
		{nil, errs.CodeInvalidInput},
		{[]string{"ABC-1"}, errs.CodeInvalidInput},
		{[]string{"ABC-1", "done"}, errs.CodeInvalidInput},
		{[]string{"ABC-1", "done", ""}, errs.CodeInvalidInput},
	}
	for _, c := range cases {
		err := Update(c.args)
		if !errs.Is(err, c.wantCode) {
			t.Errorf("Update(%v) error code = %v, want %s", c.args, err, c.wantCode)
		}
	}
}

func TestUpdateInvalidStatus(t *testing.T) {
	err := Update([]string{"ABC-1", "flying", "a comment"})
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT, got %v", err)
	}
}

func TestGetMissingID(t *testing.T) {
	if !errs.Is(Get(nil), errs.CodeInvalidInput) {
		t.Error("expected INVALID_INPUT")
	}
}

func TestCreateRequiresDescription(t *testing.T) {
	err := Create([]string{"My Issue"})
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT, got %v", err)
	}
}

func TestCreateMissingTitle(t *testing.T) {
	for _, args := range [][]string{nil, {""}} {
		if !errs.Is(Create(args), errs.CodeInvalidInput) {
			t.Errorf("Create(%v): expected INVALID_INPUT", args)
		}
	}
}

func TestCreateShortDescription(t *testing.T) {
	err := Create([]string{"Title", "too short"})
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT for short description, got %v", err)
	}
}

func TestCreateDescriptionMinLength(t *testing.T) {
	// exactly 499 runes → fail
	desc499 := string(make([]rune, 499))
	err := Create([]string{"Title", desc499})
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Error("499 chars should fail")
	}

	// exactly 500 runes → passes validation (will fail at API without real client)
	// We just check it doesn't return an INVALID_INPUT error
	desc500 := string(make([]rune, 500))
	err = Create([]string{"Title", desc500})
	// Will fail at newContext() since no API key, but not INVALID_INPUT
	if errs.Is(err, errs.CodeInvalidInput) {
		t.Error("500 chars should pass description validation")
	}
}

func TestEditMissingArgs(t *testing.T) {
	cases := [][]string{nil, {"ABC-1"}}
	for _, args := range cases {
		if !errs.Is(Edit(args), errs.CodeInvalidInput) {
			t.Errorf("Edit(%v): expected INVALID_INPUT", args)
		}
	}
}

func TestEditShortDescription(t *testing.T) {
	err := Edit([]string{"ABC-1", "New Title", "short desc"})
	if !errs.Is(err, errs.CodeInvalidInput) {
		t.Errorf("expected INVALID_INPUT for short description, got %v", err)
	}
}
