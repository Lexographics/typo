package history

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ParseZsh handles both EXTENDED_HISTORY (: <ts>:<elapsed>;<cmd>) and plain lines.
func ParseZsh(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		entry := Entry{Raw: line}
		if strings.HasPrefix(line, ": ") {
			// ": <timestamp>:<elapsed>;<command>"
			semi := strings.Index(line, ";")
			if semi != -1 && semi+1 < len(line) {
				entry.Command = line[semi+1:]
			} else {
				entry.Command = line
			}
		} else {
			entry.Command = line
		}
		entries = append(entries, entry)
	}
	return entries, scanner.Err()
}

func WriteZsh(path string, entries []Entry) error {
	return atomicWrite(path, entries)
}
