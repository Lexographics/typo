package history

import (
	"bufio"
	"fmt"
	"os"
)

func ParseBash(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		entries = append(entries, Entry{Raw: line, Command: line})
	}
	return entries, scanner.Err()
}

func WriteBash(path string, entries []Entry) error {
	return atomicWrite(path, entries)
}
