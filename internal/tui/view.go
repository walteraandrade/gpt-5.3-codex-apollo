package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/walter/apollo/internal/models"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Reverse(true)
)

func (m Model) View() string {
	return renderView(m)
}

func renderView(m Model) string {
	if m.Width <= 0 {
		m.Width = 80
	}
	if m.Height <= 0 {
		m.Height = 24
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("Apollo — commit review triage"))
	b.WriteString("  filter: ")
	b.WriteString(m.Filter)
	b.WriteString("\n\n")
	if len(m.Commits) == 0 {
		b.WriteString(emptyMessage(m.Filter))
		return b.String()
	}
	for i, c := range m.Commits {
		st := statusFor(m.Reviews[c.Hash])
		hashShort := c.Hash
		if len(hashShort) > 7 {
			hashShort = hashShort[:7]
		}
		line := fmt.Sprintf(" %s %s  %s", st, hashShort, truncate(c.Subject, 50))
		if i == m.Selected {
			line = selectedStyle.Render(line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n  j/k: move  f: filter  r: reviewed  u: unreviewed  i: ignored  q: quit")
	return b.String()
}

func View(m Model) string {
	return m.View()
}

func statusFor(r models.ReviewState) string {
	s := r.Status
	if s == "" {
		s = models.StatusUnreviewed
	}
	switch s {
	case models.StatusReviewed:
		return "[R]"
	case models.StatusIgnored:
		return "[I]"
	default:
		return "[ ]"
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func emptyMessage(filter string) string {
	switch filter {
	case "unreviewed":
		return "No unreviewed commits.\n"
	case "reviewed":
		return "No reviewed commits.\n"
	case "ignored":
		return "No ignored commits.\n"
	default:
		return "No commits.\n"
	}
}

func Run(m Model) (Model, error) {
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return Model{}, err
	}
	return final.(Model), nil
}
