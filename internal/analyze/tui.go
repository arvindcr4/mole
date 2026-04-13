package analyze

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/dustin/go-humanize"

	"github.com/arvind/mole/internal/ui"
)

type Model struct {
	root     string
	result   *ScanResult
	scanner  *Scanner
	selected int
	offset   int
	width    int
	height   int
	scanning bool
	quitting bool
	history  []navState
}

type navState struct {
	root     string
	result   *ScanResult
	selected int
	offset   int
}

type scanDoneMsg ScanResult
type scanTickMsg time.Time

func NewModel(root string) Model {
	return Model{
		root:     root,
		scanning: true,
		scanner:  NewScanner(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.startScan(),
		m.tickCmd(),
	)
}

func (m Model) startScan() tea.Cmd {
	root := m.root
	scanner := m.scanner
	return func() tea.Msg {
		result := scanner.Scan(root)
		return scanDoneMsg(result)
	}
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return scanTickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.selected > 0 {
				m.selected--
				if m.selected < m.offset {
					m.offset = m.selected
				}
			}

		case "down", "j":
			if m.result != nil && m.selected < len(m.result.Entries)-1 {
				m.selected++
				visibleRows := m.height - 8
				if visibleRows < 5 {
					visibleRows = 20
				}
				if m.selected >= m.offset+visibleRows {
					m.offset = m.selected - visibleRows + 1
				}
			}

		case "enter", "right", "l":
			if m.result != nil && m.selected < len(m.result.Entries) {
				entry := m.result.Entries[m.selected]
				if entry.IsDir {
					m.history = append(m.history, navState{
						root:     m.root,
						result:   m.result,
						selected: m.selected,
						offset:   m.offset,
					})
					m.root = entry.Path
					m.selected = 0
					m.offset = 0
					m.scanning = true
					m.scanner = NewScanner()
					return m, tea.Batch(m.startScan(), m.tickCmd())
				}
			}

		case "backspace", "left", "h", "esc":
			if len(m.history) > 0 {
				prev := m.history[len(m.history)-1]
				m.history = m.history[:len(m.history)-1]
				m.root = prev.root
				m.result = prev.result
				m.selected = prev.selected
				m.offset = prev.offset
				m.scanning = false
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case scanDoneMsg:
		r := ScanResult(msg)
		m.result = &r
		m.scanning = false

	case scanTickMsg:
		if m.scanning {
			return m, m.tickCmd()
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	w := m.width
	if w < 40 {
		w = 80
	}

	var b strings.Builder

	// Header
	b.WriteString(ui.Title.Render("  Mole Disk Analyzer") + "\n")
	b.WriteString(ui.Muted.Render("  "+m.root) + "\n\n")

	if m.scanning {
		b.WriteString(fmt.Sprintf("  Scanning... %s files, %s dirs, %s\n",
			humanize.Comma(m.scanner.FilesScanned()),
			humanize.Comma(m.scanner.DirsScanned()),
			humanize.Bytes(uint64(m.scanner.BytesScanned()))))
		cur := m.scanner.CurrentPath()
		if len(cur) > w-6 {
			cur = "..." + cur[len(cur)-w+9:]
		}
		b.WriteString(ui.Muted.Render("  "+cur) + "\n")
		return b.String()
	}

	if m.result == nil || len(m.result.Entries) == 0 {
		b.WriteString("  Empty directory.\n")
		return b.String()
	}

	b.WriteString(fmt.Sprintf("  Total: %s (%s files)\n\n",
		humanize.Bytes(uint64(m.result.TotalSize)),
		humanize.Comma(m.result.TotalFiles)))

	// Calculate visible rows
	visibleRows := m.height - 10
	if visibleRows < 5 {
		visibleRows = 20
	}

	barWidth := 20
	entries := m.result.Entries

	end := m.offset + visibleRows
	if end > len(entries) {
		end = len(entries)
	}

	for i := m.offset; i < end; i++ {
		e := entries[i]
		name := filepath.Base(e.Path)
		if e.IsDir {
			name += "/"
		}

		bar := ui.RenderBar(e.Percent, barWidth)
		size := humanize.Bytes(uint64(e.Size))
		pct := fmt.Sprintf("%5.1f%%", e.Percent)

		line := fmt.Sprintf("  %s %s %8s  %-s", bar, pct, size, name)

		if i == m.selected {
			b.WriteString(ui.Accent.Bold(true).Render("> "+line[2:]) + "\n")
		} else {
			b.WriteString(line + "\n")
		}
	}

	b.WriteString(ui.Muted.Render("\n  j/k navigate | enter/l drill down | h/backspace back | q quit"))

	return b.String()
}

func RunTUI(path string) error {
	if path == "" {
		path = "."
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	p := tea.NewProgram(NewModel(abs), tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func PrintJSON(path string) {
	if path == "" {
		path = "."
	}
	abs, _ := filepath.Abs(path)
	scanner := NewScanner()
	result := scanner.Scan(abs)

	fmt.Printf("  Disk Usage: %s\n", abs)
	fmt.Printf("  Total: %s (%s files)\n\n", humanize.Bytes(uint64(result.TotalSize)),
		humanize.Comma(result.TotalFiles))

	for _, e := range result.Entries {
		name := filepath.Base(e.Path)
		if e.IsDir {
			name += "/"
		}
		fmt.Printf("  %5.1f%%  %8s  %s\n", e.Percent, humanize.Bytes(uint64(e.Size)), name)
	}
}
