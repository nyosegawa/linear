package cmd

import (
	"fmt"

	"github.com/nyosegawa/linear/internal/linear"
	"github.com/nyosegawa/linear/internal/resolve"
)

var stateOrder = []string{"started", "unstarted", "backlog", "triage", "completed", "canceled", "cancelled"}

func List(args []string) error {
	alias := ""
	if len(args) > 0 {
		alias = args[0]
	}

	stateType, err := resolve.StateType(alias)
	if err != nil {
		return err
	}

	ctx, err := newContext()
	if err != nil {
		return err
	}

	issues, err := ctx.client.MyIssues(ctx.teamID, ctx.projectID, stateType)
	if err != nil {
		return err
	}

	if len(issues) == 0 {
		if alias != "" {
			fmt.Printf("No issues with status %q\n", alias)
		} else {
			fmt.Println("No issues assigned to you")
		}
		return nil
	}

	if stateType != "" {
		for _, i := range issues {
			fmt.Println(linear.ShortLine(i))
		}
		return nil
	}

	grouped := make(map[string][]linear.Issue)
	for _, i := range issues {
		grouped[i.State.Type] = append(grouped[i.State.Type], i)
	}
	for _, t := range stateOrder {
		if group := grouped[t]; len(group) > 0 {
			fmt.Printf("\n%s\n", linear.GroupLabel(t))
			for _, i := range group {
				fmt.Println(linear.ShortLine(i))
			}
		}
	}
	fmt.Println()
	return nil
}
