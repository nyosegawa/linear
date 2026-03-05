package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/linear"
	"github.com/nyosegawa/linear/internal/resolve"
)

// Init selects the Linear team and saves it to global config.
func Init(_ []string) error {
	client, err := linear.NewClient()
	if err != nil {
		return err
	}

	teams, err := client.Teams()
	if err != nil {
		return err
	}
	if len(teams) == 0 {
		return errs.New(errs.CodeTeamNotFound, "no teams found in your Linear workspace")
	}

	// -- Team selection --
	fmt.Println("Available teams:")
	for i, t := range teams {
		fmt.Printf("  %d) %s (%s)\n", i+1, t.Name, t.Key)
	}
	fmt.Println()

	selected := (*linear.Team)(nil)
	if len(teams) == 1 {
		fmt.Printf("Only one team: %s (%s)\n", teams[0].Name, teams[0].Key)
		selected = &teams[0]
	} else {
		fmt.Print("Select team number: ")
		n, err := strconv.Atoi(readline())
		if err != nil || n < 1 || n > len(teams) {
			return errs.New(errs.CodeInvalidInput, "invalid selection")
		}
		selected = &teams[n-1]
	}

	// -- Save to global config --
	gc := resolve.LoadGlobalConfig()
	gc.TeamID = selected.ID
	gc.TeamKey = selected.Key
	gc.TeamName = selected.Name
	if err := resolve.SaveGlobalConfig(gc); err != nil {
		return errs.Wrap(errs.CodeAPIError, "failed to save config", err)
	}

	fmt.Printf("\n✓ Team: %s (%s)\n", selected.Name, selected.Key)
	fmt.Println("✓ Saved to ~/.config/linear/config.json")

	if gc.Language == "" {
		fmt.Println("\nTip: run `linear config` to set language and ping URL preferences.")
	}
	return nil
}

func readline() string {
	s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(s)
}
