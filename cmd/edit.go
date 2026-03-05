package cmd

import (
	"fmt"
	"strings"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/linear"
)

// Edit handles: linear edit <id> "<new title>" ["<new description>"]
// Description, when provided, must meet the minimum length requirement.
func Edit(args []string) error {
	if len(args) < 2 {
		return errs.New(errs.CodeInvalidInput, "missing arguments").
			WithHint("Usage: linear edit <id> \"<title>\" [\"<description>\"]\nOmit description to update title only.")
	}

	input := linear.IssueUpdateInput{
		Title: strings.TrimSpace(args[1]),
	}
	if len(args) >= 3 {
		desc := strings.TrimSpace(strings.Join(args[2:], " "))
		if len([]rune(desc)) < minDescLen {
			return errs.New(errs.CodeInvalidInput,
				fmt.Sprintf("description is too short (%d chars, minimum %d)", len([]rune(desc)), minDescLen)).
				WithHint("Description must be at least 500 characters covering context, acceptance criteria, and background.")
		}
		input.Description = desc
	}

	ctx, err := newContext()
	if err != nil {
		return err
	}

	issue, err := ctx.client.Issue(normalizeID(args[0], ctx.teamKey))
	if err != nil {
		return err
	}

	updated, err := ctx.client.UpdateIssue(issue.ID, input)
	if err != nil {
		return err
	}

	fmt.Printf("Updated %s: %s\n%s\n", updated.Identifier, updated.Title, updated.URL)
	ctx.formatReminder()
	ctx.sendLocalPing()
	return nil
}
