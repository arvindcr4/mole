package status

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/arvind/mole/internal/ui"
)

type Model struct {
	snapshot  Snapshot
	prevNetRx uint64
	prevNetTx uint64
	netRxRate uint64
	netTxRate uint64
	width     int
	height    int
	quitting  bool
}

type tickMsg time.Time
type metricsMsg Snapshot

func NewModel() Model {
	s := Collect()
	return Model{
		snapshot:  s,
		prevNetRx: s.NetRx,
		prevNetTx: s.NetTx,
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func collectCmd() tea.Msg {
	return metricsMsg(Collect())
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), collectCmd)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		return m, tea.Batch(tickCmd(), collectCmd)

	case metricsMsg:
		s := Snapshot(msg)
		m.netRxRate = s.NetRx - m.prevNetRx
		m.netTxRate = s.NetTx - m.prevNetTx
		m.prevNetRx = s.NetRx
		m.prevNetTx = s.NetTx
		m.snapshot = s
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	s := m.snapshot
	w := m.width
	if w < 40 {
		w = 80
	}

	var b strings.Builder

	// Header
	healthColor := "#2ECC71"
	if s.HealthScore < 50 {
		healthColor = "#E74C3C"
	} else if s.HealthScore < 75 {
		healthColor = "#F39C12"
	}

	title := ui.Title.Render("  Mole System Status")
	healthBadge := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(healthColor)).
		Render(fmt.Sprintf("Health: %d/100", s.HealthScore))

	b.WriteString(title + "  " + healthBadge + "\n")
	b.WriteString(ui.Muted.Render(fmt.Sprintf("  %s | %s | Kernel %s | Up %s",
		s.Hostname, s.OS, s.Kernel, FormatUptime(s.Uptime))) + "\n\n")

	cardWidth := (w - 6) / 2
	if cardWidth < 35 {
		cardWidth = w - 4
	}

	cardStyle := ui.Card.Width(cardWidth)

	// CPU Card
	cpuCard := renderCard("CPU", cardWidth-4, []cardLine{
		{Label: "Model", Value: truncate(s.CPUModel, cardWidth-20)},
		{Label: "Usage", Value: fmt.Sprintf("%.1f%%", s.CPUPercent), Bar: s.CPUPercent},
		{Label: "Load",  Value: fmt.Sprintf("%.2f %.2f %.2f", s.LoadAvg[0], s.LoadAvg[1], s.LoadAvg[2])},
		{Label: "Cores", Value: fmt.Sprintf("%d (%s)", s.CPUCores, s.Arch)},
	})

	// Memory Card
	memCard := renderCard("Memory", cardWidth-4, []cardLine{
		{Label: "RAM", Value: fmt.Sprintf("%s / %s (%.1f%%)", FormatBytes(s.MemUsed), FormatBytes(s.MemTotal), s.MemPercent), Bar: s.MemPercent},
		{Label: "Swap", Value: fmt.Sprintf("%s / %s", FormatBytes(s.SwapUsed), FormatBytes(s.SwapTotal)), Bar: s.SwapPercent},
	})

	// Disk Card
	var diskLines []cardLine
	for _, d := range s.Disks {
		diskLines = append(diskLines, cardLine{
			Label: d.Mount,
			Value: fmt.Sprintf("%s / %s (%.1f%%)", FormatBytes(d.Used), FormatBytes(d.Total), d.Percent),
			Bar:   d.Percent,
		})
	}
	diskCard := renderCard("Disk", cardWidth-4, diskLines)

	// Network Card
	netCard := renderCard("Network", cardWidth-4, []cardLine{
		{Label: "RX Rate", Value: FormatBytes(m.netRxRate) + "/s"},
		{Label: "TX Rate", Value: FormatBytes(m.netTxRate) + "/s"},
		{Label: "Total RX", Value: FormatBytes(s.NetRx)},
		{Label: "Total TX", Value: FormatBytes(s.NetTx)},
	})

	// Layout
	if cardWidth < w-4 {
		// Two columns
		row1 := lipgloss.JoinHorizontal(lipgloss.Top,
			cardStyle.Render(cpuCard), "  ", cardStyle.Render(memCard))
		row2 := lipgloss.JoinHorizontal(lipgloss.Top,
			cardStyle.Render(diskCard), "  ", cardStyle.Render(netCard))
		b.WriteString(row1 + "\n")
		b.WriteString(row2 + "\n")
	} else {
		// Single column
		b.WriteString(cardStyle.Render(cpuCard) + "\n")
		b.WriteString(cardStyle.Render(memCard) + "\n")
		b.WriteString(cardStyle.Render(diskCard) + "\n")
		b.WriteString(cardStyle.Render(netCard) + "\n")
	}

	b.WriteString(ui.Muted.Render("\n  Press q to quit"))

	return b.String()
}

type cardLine struct {
	Label string
	Value string
	Bar   float64
}

func renderCard(title string, width int, lines []cardLine) string {
	var b strings.Builder
	b.WriteString(ui.Subtitle.Render(title) + "\n")

	barWidth := width / 3
	if barWidth > 20 {
		barWidth = 20
	}

	for _, l := range lines {
		label := ui.Muted.Render(fmt.Sprintf("%-10s", l.Label))
		if l.Bar > 0 {
			bar := ui.RenderBar(l.Bar, barWidth)
			b.WriteString(fmt.Sprintf("%s %s %s\n", label, bar, l.Value))
		} else {
			b.WriteString(fmt.Sprintf("%s %s\n", label, l.Value))
		}
	}

	return b.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max < 4 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func RunTUI() error {
	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func PrintSnapshot() {
	s := Collect()
	healthColor := "\033[32m"
	if s.HealthScore < 50 {
		healthColor = "\033[31m"
	} else if s.HealthScore < 75 {
		healthColor = "\033[33m"
	}

	fmt.Printf("\n  Mole System Status  %sHealth: %d/100\033[0m\n", healthColor, s.HealthScore)
	fmt.Printf("  %s | %s | Kernel %s | Up %s\n\n", s.Hostname, s.OS, s.Kernel, FormatUptime(s.Uptime))

	fmt.Printf("  CPU\n")
	fmt.Printf("    Model:  %s\n", s.CPUModel)
	fmt.Printf("    Usage:  %.1f%%\n", s.CPUPercent)
	fmt.Printf("    Load:   %.2f %.2f %.2f\n", s.LoadAvg[0], s.LoadAvg[1], s.LoadAvg[2])
	fmt.Printf("    Cores:  %d (%s)\n\n", s.CPUCores, s.Arch)

	fmt.Printf("  Memory\n")
	fmt.Printf("    RAM:    %s / %s (%.1f%%)\n", FormatBytes(s.MemUsed), FormatBytes(s.MemTotal), s.MemPercent)
	fmt.Printf("    Swap:   %s / %s\n\n", FormatBytes(s.SwapUsed), FormatBytes(s.SwapTotal))

	fmt.Printf("  Disks\n")
	for _, d := range s.Disks {
		fmt.Printf("    %-20s %s / %s (%.1f%%) [%s]\n", d.Mount, FormatBytes(d.Used), FormatBytes(d.Total), d.Percent, d.FSType)
	}
	fmt.Println()
}
