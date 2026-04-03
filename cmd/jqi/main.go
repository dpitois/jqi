package main

import (
	"fmt"
	"io"
	"os"

	"github.com/user/jqi/internal/tui"
)

const helpMessage = `jqi - Interactive JSON Processor (TUI for jq)

Usage:
  jqi <file.json>
  cat <file.json> | jqi

Description:
  jqi allows you to build and preview jq queries interactively in a terminal UI.
  It shows your source data, live query results, and provides context-aware autocomplete.

Key Bindings:
  <CTRL+B>           : Leader key
  <LEADER> 1/2/3     : Focus panels (Query, Source, Result)
  <LEADER> r         : Query History
  <LEADER> s         : Export Result to File
  <LEADER> y         : Copy Result to Clipboard
  <LEADER> ?         : Toggle Help
  <LEADER> q         : Quit
  <CTRL+J> / <ENTER> : Evaluate Query
`

func readInput(stdin *os.File, args []string) ([]byte, error) {
	if len(args) > 1 && (args[1] == "-h" || args[1] == "--help") {
		return nil, fmt.Errorf("help")
	}
	stat, err := stdin.Stat()
	if err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
		return io.ReadAll(stdin)
	}
	if len(args) > 1 {
		return os.ReadFile(args[1])
	}
	return nil, fmt.Errorf("no_input")
}

func main() {
	input, err := readInput(os.Stdin, os.Args)
	if err != nil {
		if err.Error() == "help" {
			fmt.Print(helpMessage)
			os.Exit(0)
		} else if err.Error() == "no_input" {
			fmt.Fprint(os.Stderr, helpMessage)
			fmt.Fprintln(os.Stderr, "\nError: Please provide a JSON file or use standard input (stdin).")
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "%s\nError: %v\n", helpMessage, err)
		os.Exit(1)
	}
	
	if err := tui.Run(input); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
