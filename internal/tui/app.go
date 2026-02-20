package tui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/walter/apollo/internal/models"
)

type Model struct {
	Commits       []models.Commit
	Reviews       map[string]models.ReviewState
	Filter        string
	Selected      int
	Width         int
	Height        int
	OnStatusChange func(hash, status string) error
}

var filterCycleOrder = []string{"unreviewed", "reviewed", "ignored", "all"}

func NewModel() Model {
	return Model{
		Filter:  "unreviewed",
		Reviews: make(map[string]models.ReviewState),
	}
}

func (m Model) VisibleCommits() []models.Commit {
	return m.Commits
}

func (m Model) SelectedCommit() (models.Commit, bool) {
	if m.Selected < 0 || m.Selected >= len(m.Commits) {
		return models.Commit{}, false
	}
	return m.Commits[m.Selected], true
}

func (m Model) Init() tea.Cmd {
	return nil
}
