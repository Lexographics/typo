package history

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ShellType string

const (
	ShellZsh  ShellType = "zsh"
	ShellBash ShellType = "bash"
	ShellFish ShellType = "fish"
)

type ShellInfo struct {
	Shell       ShellType
	HistoryFile string
}

func Detect() (*ShellInfo, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return nil, fmt.Errorf("$SHELL not set")
	}

	base := strings.ToLower(filepath.Base(shell))

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot get home dir: %w", err)
	}

	switch {
	case strings.Contains(base, "zsh"):
		histFile := os.Getenv("HISTFILE")
		if histFile == "" {
			histFile = filepath.Join(home, ".zsh_history")
		}
		return &ShellInfo{Shell: ShellZsh, HistoryFile: histFile}, nil

	case strings.Contains(base, "bash"):
		histFile := os.Getenv("HISTFILE")
		if histFile == "" {
			histFile = filepath.Join(home, ".bash_history")
		}
		return &ShellInfo{Shell: ShellBash, HistoryFile: histFile}, nil

	case strings.Contains(base, "fish"):
		histFile := filepath.Join(home, ".local", "share", "fish", "fish_history")
		return &ShellInfo{Shell: ShellFish, HistoryFile: histFile}, nil

	default:
		return nil, fmt.Errorf("unsupported shell: %s", shell)
	}
}
