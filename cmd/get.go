package cmd

import (
	"fmt"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/linear"
)

func Get(args []string) error {
	if len(args) == 0 {
		return errs.New(errs.CodeInvalidInput, "missing issue ID").
			WithHint("Usage: linear get <id>  (e.g. ABC-123 or 123)")
	}

	ctx, err := newContext()
	if err != nil {
		return err
	}

	issue, err := ctx.client.Issue(normalizeID(args[0], ctx.teamKey))
	if err != nil {
		return err
	}

	fmt.Print(linear.DetailBlock(*issue))
	return nil
}
