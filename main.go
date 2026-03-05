package main

import (
	"fmt"
	"os"

	"github.com/nyosegawa/linear/cmd"
	"github.com/nyosegawa/linear/internal/errs"
)

const usage = `linear - Linear issue tracker CLI

Usage:
  linear list [status]                       list your issues
  linear get <id>                            show issue detail
  linear create "<title>" "<description>"    create an issue (description ≥ 500 chars)
  linear update <id> <status> "<comment>"    update status (comment required)
  linear edit <id> "<title>" ["<desc>"]      update title and/or description
  linear init                                select your Linear team
  linear config                              update language and ping URL

Status: todo · doing · done · cancel  (aliases: backlog, planning, blocked, review, ...)

Environment:
  LINEAR_API_KEY   required — https://linear.app/settings/api

Examples:
  linear list doing
  linear get ABC-123
  linear get 123
  linear create "Fix login bug" "Users report being unable to log in when..."
  linear update ABC-123 done "Deployed to production, smoke-tested on staging"
  linear edit ABC-123 "Improved title"
`

var commands = map[string]func([]string) error{
	"list":   cmd.List,
	"get":    cmd.Get,
	"create": cmd.Create,
	"update": cmd.Update,
	"edit":   cmd.Edit,
	"init":   cmd.Init,
	"config": cmd.Config,
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Print(usage)
		return
	}

	fn, ok := commands[args[0]]
	if !ok {
		printErr(errs.New(errs.CodeInvalidInput, fmt.Sprintf("unknown command %q", args[0])).
			WithHint("Run `linear --help` for usage"))
		os.Exit(1)
	}

	if err := fn(args[1:]); err != nil {
		printErr(err)
		os.Exit(1)
	}
}

func printErr(err error) {
	if e, ok := err.(*errs.E); ok {
		fmt.Fprint(os.Stderr, e.Format())
	} else {
		fmt.Fprintf(os.Stderr, "ERROR[UNKNOWN] %s\n", err)
	}
}
