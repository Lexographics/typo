package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	cursorSelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	cursorStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	selStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	dimStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	headerStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))
	countStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// fixedRows: header + input + count + blank + footer
const fixedRows = 5

type model struct {
	input     textinput.Model
	items     []string     // all items (original order)
	filtered  []int        // indices into items matching current filter
	selected  map[int]bool // indices into items that are selected
	cursor    int          // index into filtered
	scrollTop int
	chosen    []int // indices into items, final result
	quit      bool
	height    int
}

func newModel(items []string) model {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.Focus()

	filtered := make([]int, len(items))
	for i := range items {
		filtered[i] = i
	}
	return model{
		input:    ti,
		items:    items,
		filtered: filtered,
		selected: make(map[int]bool),
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) listHeight() int {
	h := m.height - fixedRows
	if h < 1 {
		h = 10
	}
	return h
}

func adjustScroll(cursor, scrollTop, listH int) int {
	if cursor < scrollTop {
		return cursor
	}
	if cursor >= scrollTop+listH {
		return cursor - listH + 1
	}
	return scrollTop
}

func (m model) currentItemIdx() int {
	if len(m.filtered) == 0 {
		return -1
	}
	return m.filtered[m.cursor]
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.scrollTop = adjustScroll(m.cursor, m.scrollTop, m.listHeight())
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.quit = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.selected) > 0 {
				for idx := range m.selected {
					m.chosen = append(m.chosen, idx)
				}
			} else if idx := m.currentItemIdx(); idx >= 0 {
				m.chosen = []int{idx}
			}
			return m, tea.Quit

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
				m.scrollTop = adjustScroll(m.cursor, m.scrollTop, m.listHeight())
			}
			return m, nil

		case tea.KeyDown:
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.scrollTop = adjustScroll(m.cursor, m.scrollTop, m.listHeight())
			}
			return m, nil

		case tea.KeyTab:
			if idx := m.currentItemIdx(); idx >= 0 {
				if m.selected[idx] {
					delete(m.selected, idx)
				} else {
					m.selected[idx] = true
				}
			}
			return m, nil
		}

		// j/k navigation when filter box is empty
		// if msg.Type == tea.KeyRunes {
		// 	switch msg.String() {
		// 	case "j":
		// 		if m.input.Value() == "" {
		// 			if m.cursor < len(m.filtered)-1 {
		// 				m.cursor++
		// 				m.scrollTop = adjustScroll(m.cursor, m.scrollTop, m.listHeight())
		// 			}
		// 			return m, nil
		// 		}
		// 	case "k":
		// 		if m.input.Value() == "" {
		// 			if m.cursor > 0 {
		// 				m.cursor--
		// 				m.scrollTop = adjustScroll(m.cursor, m.scrollTop, m.listHeight())
		// 			}
		// 			return m, nil
		// 		}
		// 	}
		// }
	}

	prevQuery := strings.ToLower(m.input.Value())
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	query := strings.ToLower(m.input.Value())

	if query != prevQuery {
		m.filtered = filterItems(m.items, query)
		m.cursor = 0
		m.scrollTop = 0
	}

	return m, cmd
}

func (m model) View() string {
	var sb strings.Builder

	sb.WriteString(headerStyle.Render("typo"))
	sb.WriteString(" - select commands to delete\n")
	sb.WriteString(m.input.View())
	sb.WriteString("\n")

	status := matchLine(len(m.filtered), len(m.items))
	if len(m.selected) > 0 {
		status += "  " + selStyle.Render(itoa(len(m.selected))+" selected")
	}
	sb.WriteString(countStyle.Render(status))
	sb.WriteString("\n\n")

	listH := m.listHeight()
	end := m.scrollTop + listH
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for _, itemIdx := range m.filtered[m.scrollTop:end] {
		isCursor := m.filtered[m.cursor] == itemIdx && len(m.filtered) > 0
		isSel := m.selected[itemIdx]
		text := m.items[itemIdx]

		var prefix string
		switch {
		case isCursor && isSel:
			prefix = "▶●"
		case isCursor:
			prefix = "▶ "
		case isSel:
			prefix = " ●"
		default:
			prefix = "  "
		}

		line := prefix + " " + text
		switch {
		case isCursor && isSel:
			sb.WriteString(cursorSelStyle.Render(line))
		case isCursor:
			sb.WriteString(cursorStyle.Render(line))
		case isSel:
			sb.WriteString(selStyle.Render(line))
		default:
			sb.WriteString(dimStyle.Render(line))
		}
		sb.WriteByte('\n')
	}

	if len(m.filtered) == 0 {
		sb.WriteString(dimStyle.Render("  (no matches)"))
		sb.WriteString("\n")
	}

	footer := "↑/↓ navigate • tab select • enter confirm • esc quit"
	sb.WriteString("\n")
	sb.WriteString(dimStyle.Render(footer))
	return sb.String()
}

func filterItems(items []string, query string) []int {
	var out []int
	for i, s := range items {
		if query == "" || strings.Contains(strings.ToLower(s), query) {
			out = append(out, i)
		}
	}
	return out
}

func matchLine(matched, total int) string {
	if matched == total {
		return "(" + itoa(total) + " entries)"
	}
	return "(" + itoa(matched) + "/" + itoa(total) + " entries)"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}

// Run shows the picker and returns indices of selected items from the provided list.
// Returns nil if the user cancelled.
func Run(items []string) ([]int, error) {
	m := newModel(items)
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	final := result.(model)
	if final.quit {
		return nil, nil
	}
	return final.chosen, nil
}
