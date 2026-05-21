package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Lexographics/typo/history"
	"github.com/Lexographics/typo/tui"
)

func main() {
	single := false
	for _, arg := range os.Args[1:] {
		if arg == "--single" {
			single = true
		} else {
			fmt.Fprintf(os.Stderr, "typo: unknown flag %q\n", arg)
			fmt.Fprintln(os.Stderr, "usage: typo [--single]")
			os.Exit(1)
		}
	}

	info, err := history.Detect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "typo: %v\n", err)
		os.Exit(1)
	}

	entries, err := parse(info)
	if err != nil {
		fmt.Fprintf(os.Stderr, "typo: %v\n", err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Println("typo: history is empty")
		return
	}

	if single {
		runSingle(info, entries)
	} else {
		runBulk(info, entries)
	}
}

// runBulk: pick unique commands, delete ALL occurrences of each selected command.
func runBulk(info *history.ShellInfo, entries []history.Entry) {
	cmds := uniqueCommands(entries)

	indices, err := tui.Run(cmds)
	if err != nil {
		fmt.Fprintf(os.Stderr, "typo: %v\n", err)
		os.Exit(1)
	}
	if len(indices) == 0 {
		return
	}

	toDelete := make(map[string]bool, len(indices))
	for _, i := range indices {
		toDelete[cmds[i]] = true
	}

	var kept []history.Entry
	removed := 0
	for _, e := range entries {
		if toDelete[e.Command] {
			removed++
		} else {
			kept = append(kept, e)
		}
	}

	if err := write(info, kept); err != nil {
		fmt.Fprintf(os.Stderr, "typo: write history: %v\n", err)
		os.Exit(1)
	}

	for cmd := range toDelete {
		fmt.Printf("Deleted all occurrences of %q from %s\n", cmd, info.HistoryFile)
	}
	fmt.Printf("Total: %d entr%s removed\n", removed, ies(removed))
}

// runSingle: show every entry, delete only the specific ones the user picks.
func runSingle(info *history.ShellInfo, entries []history.Entry) {
	display := make([]string, len(entries))
	for i, e := range entries {
		display[i] = formatEntry(info.Shell, e)
	}

	indices, err := tui.Run(display)
	if err != nil {
		fmt.Fprintf(os.Stderr, "typo: %v\n", err)
		os.Exit(1)
	}
	if len(indices) == 0 {
		return
	}

	toDelete := make(map[int]bool, len(indices))
	for _, i := range indices {
		toDelete[i] = true
	}

	var kept []history.Entry
	for i, e := range entries {
		if !toDelete[i] {
			kept = append(kept, e)
		}
	}

	removed := len(indices)
	if err := write(info, kept); err != nil {
		fmt.Fprintf(os.Stderr, "typo: write history: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Deleted %d specific entr%s from %s\n", removed, ies(removed), info.HistoryFile)
}

func formatEntry(shell history.ShellType, e history.Entry) string {
	switch shell {
	case history.ShellZsh:
		// ": <timestamp>:<elapsed>;<command>"
		if strings.HasPrefix(e.Raw, ": ") {
			semi := strings.Index(e.Raw, ";")
			colon2 := strings.Index(e.Raw[2:], ":") + 2
			if semi > colon2 {
				ts := e.Raw[2:colon2]
				return "[" + ts + "] " + e.Command
			}
		}
	case history.ShellFish:
		// Raw is multi-line: "- cmd: <cmd>\n  when: <ts>"
		lines := strings.Split(e.Raw, "\n")
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "when: ") {
				ts := strings.TrimPrefix(l, "when: ")
				return "[" + ts + "] " + e.Command
			}
		}
	}
	return e.Command
}

func ies(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

func parse(info *history.ShellInfo) ([]history.Entry, error) {
	switch info.Shell {
	case history.ShellZsh:
		return history.ParseZsh(info.HistoryFile)
	case history.ShellBash:
		return history.ParseBash(info.HistoryFile)
	case history.ShellFish:
		return history.ParseFish(info.HistoryFile)
	default:
		return nil, fmt.Errorf("unsupported shell: %s", info.Shell)
	}
}

func write(info *history.ShellInfo, entries []history.Entry) error {
	switch info.Shell {
	case history.ShellZsh:
		return history.WriteZsh(info.HistoryFile, entries)
	case history.ShellBash:
		return history.WriteBash(info.HistoryFile, entries)
	case history.ShellFish:
		return history.WriteFish(info.HistoryFile, entries)
	default:
		return fmt.Errorf("unsupported shell: %s", info.Shell)
	}
}

func uniqueCommands(entries []history.Entry) []string {
	seen := make(map[string]bool)
	var out []string
	for i := len(entries) - 1; i >= 0; i-- {
		cmd := entries[i].Command
		if cmd == "" || seen[cmd] {
			continue
		}
		seen[cmd] = true
		out = append(out, cmd)
	}
	return out
}
