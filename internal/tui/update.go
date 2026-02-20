package tui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/walter/apollo/internal/models"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			if m.Selected < len(m.Commits)-1 {
				m.Selected++
			}
			return m, nil
		case "k", "up":
			if m.Selected > 0 {
				m.Selected--
			}
			return m, nil
		case "f":
			for i, f := range filterCycleOrder {
				if f == m.Filter {
					m.Filter = filterCycleOrder[(i+1)%len(filterCycleOrder)]
					break
				}
			}
			return m, nil
		case "r":
			return markStatus(m, models.StatusReviewed), nil
		case "u":
			return markStatus(m, models.StatusUnreviewed), nil
		case "i":
			return markStatus(m, models.StatusIgnored), nil
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func Update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	mod, cmd := m.Update(msg)
	return mod.(Model), cmd
}

func markStatus(m Model, status string) Model {
	c, ok := m.SelectedCommit()
	if !ok || m.OnStatusChange == nil {
		return m
	}
	_ = m.OnStatusChange(c.Hash, status)
	if m.Reviews == nil {
		m.Reviews = make(map[string]models.ReviewState)
	}
	m.Reviews[c.Hash] = models.ReviewState{CommitHash: c.Hash, Status: status}
	return m
}
