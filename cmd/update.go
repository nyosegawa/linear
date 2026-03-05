package cmd

import (
	"fmt"
	"strings"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/linear"
	"github.com/nyosegawa/linear/internal/resolve"
)

// Update handles: linear update <id> <status> "<comment>"
func Update(args []string) error {
	if len(args) < 2 {
		return errs.CommentRequired()
	}

	id, alias := args[0], args[1]
	comment := strings.TrimSpace(strings.Join(args[2:], " "))
	if comment == "" {
		return errs.CommentRequired()
	}

	stateName, stateType, err := resolve.ResolveState(alias)
	if err != nil {
		return err
	}

	ctx, err := newContext()
	if err != nil {
		return err
	}

	issue, err := ctx.client.Issue(normalizeID(id, ctx.teamKey))
	if err != nil {
		return err
	}

	state, err := ctx.client.ResolveOrCreateStateByName(ctx.teamID, stateName, stateType)
	if err != nil {
		return err
	}

	updated, err := ctx.client.UpdateIssue(issue.ID, linear.IssueUpdateInput{StateID: state.ID})
	if err != nil {
		return err
	}

	if err := ctx.client.AddComment(issue.ID, comment); err != nil {
		fmt.Printf("%s %s → %s\n", linear.Emoji(updated.State.Type), updated.Identifier, state.Name)
		fmt.Printf("⚠ state updated but comment failed: %s\n", err.Error())
		ctx.formatReminder()
		ctx.sendLocalPing()
		return nil
	}

	fmt.Printf("%s %s → %s\n", linear.Emoji(updated.State.Type), updated.Identifier, state.Name)
	fmt.Printf("  💬 %s\n", comment)
	ctx.formatReminder()
	ctx.sendLocalPing()
	return nil
}
