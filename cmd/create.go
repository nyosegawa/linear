package cmd

import (
	"fmt"
	"strings"

	"github.com/nyosegawa/linear/internal/errs"
)

const minDescLen = 500

func Create(args []string) error {
	if len(args) < 2 {
		return errs.New(errs.CodeInvalidInput, "title and description are required").
			WithHint("Usage: linear create \"<title>\" \"<description>\"\nDescription must be at least 500 characters.")
	}

	title := strings.TrimSpace(args[0])
	if title == "" {
		return errs.New(errs.CodeInvalidInput, "title cannot be empty")
	}

	desc := strings.TrimSpace(strings.Join(args[1:], " "))
	if len([]rune(desc)) < minDescLen {
		return errs.New(errs.CodeInvalidInput, fmt.Sprintf("description is too short (%d chars, minimum %d)", len([]rune(desc)), minDescLen)).
			WithHint("Provide a detailed description covering context, acceptance criteria, and any relevant background.\nDescription must be at least 500 characters.")
	}

	ctx, err := newContext()
	if err != nil {
		return err
	}

	issue, err := ctx.client.CreateIssue(ctx.teamID, ctx.projectID, title, desc)
	if err != nil {
		return err
	}

	fmt.Printf("Created %s: %s\n%s\n", issue.Identifier, issue.Title, issue.URL)
	ctx.formatReminder()
	ctx.sendLocalPing()
	return nil
}
