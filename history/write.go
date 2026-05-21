package history

import (
	"bufio"
	"fmt"
	"os"
)

func atomicWrite(path string, entries []Entry) error {
	tmp := path + ".typo.tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}

	w := bufio.NewWriter(f)
	for _, e := range entries {
		w.WriteString(e.Raw)
		w.WriteByte('\n')
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	return os.Rename(tmp, path)
}
