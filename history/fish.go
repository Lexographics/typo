package history

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Fish history format:
//
//	- cmd: <command>
//	  when: <timestamp>
//
// Each entry's "Raw" is all lines belonging to that entry joined by "\n".
func ParseFish(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var entries []Entry
	var currentLines []string
	var currentCmd string

	flush := func() {
		if len(currentLines) > 0 {
			entries = append(entries, Entry{
				Raw:     strings.Join(currentLines, "\n"),
				Command: currentCmd,
			})
			currentLines = nil
			currentCmd = ""
		}
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "- cmd: ") {
			flush()
			currentLines = []string{line}
			currentCmd = strings.TrimPrefix(line, "- cmd: ")
		} else {
			if len(currentLines) > 0 {
				currentLines = append(currentLines, line)
			}
		}
	}
	flush()
	return entries, scanner.Err()
}

func WriteFish(path string, entries []Entry) error {
	tmp := path + ".typo.tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}

	w := bufio.NewWriter(f)
	for i, e := range entries {
		if i > 0 {
			w.WriteByte('\n')
		}
		w.WriteString(e.Raw)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	return os.Rename(tmp, path)
}
