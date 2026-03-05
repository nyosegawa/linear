package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nyosegawa/linear/internal/errs"
	"github.com/nyosegawa/linear/internal/resolve"
)

var knownLanguages = []string{
	"English", "Japanese", "Chinese", "Korean",
	"Spanish", "French", "German", "Portuguese",
}

// Config lets the user update global preferences (language, ping URL).
func Config(_ []string) error {
	gc := resolve.LoadGlobalConfig()

	// -- Language --
	currentLang := gc.Language
	if currentLang == "" {
		currentLang = "(not set)"
	}
	fmt.Printf("Language preference [current: %s]:\n", currentLang)
	for i, l := range knownLanguages {
		fmt.Printf("  %d) %s\n", i+1, l)
	}
	fmt.Printf("  %d) Other (type manually)\n", len(knownLanguages)+1)
	fmt.Printf("\nSelect language [enter to keep]: ")

	lang := gc.Language
	if input := readline(); input != "" {
		n, err := strconv.Atoi(input)
		switch {
		case err == nil && n >= 1 && n <= len(knownLanguages):
			lang = knownLanguages[n-1]
		case err == nil && n == len(knownLanguages)+1:
			fmt.Print("Enter language: ")
			if custom := readline(); custom != "" {
				lang = custom
			}
		default:
			lang = input
		}
	}

	// -- Ping URL --
	currentPing := gc.PingURL
	if currentPing == "" {
		currentPing = "(not set)"
	}
	fmt.Printf("\nLocal ping URL [current: %s]\n", currentPing)
	fmt.Printf("Enter URL, or enter to keep: ")

	pingURL := gc.PingURL
	if input := readline(); input != "" {
		pingURL = strings.TrimSpace(input)
	}

	// -- Save --
	gc.Language = lang
	gc.PingURL = pingURL
	if err := resolve.SaveGlobalConfig(gc); err != nil {
		return errs.Wrap(errs.CodeAPIError, "failed to save global config", err)
	}

	fmt.Println()
	if lang != "" {
		fmt.Printf("✓ Language: %s\n", lang)
	} else {
		fmt.Println("✓ Language: (not set)")
	}
	if pingURL != "" {
		fmt.Printf("✓ Ping URL: %s\n", pingURL)
	} else {
		fmt.Println("✓ Ping URL: (not set)")
	}
	fmt.Println("✓ Saved to ~/.config/linear/config.json")
	return nil
}
