package tui

import (
	"testing"

	"github.com/charmbracelet/bubbletea"
	"github.com/walter/apollo/internal/models"
)

func TestUpdate_filterCycle(t *testing.T) {
	m := NewModel()
	m.Commits = []models.Commit{{Hash: "a", Subject: "x"}}
	m.Reviews = map[string]models.ReviewState{"a": {CommitHash: "a", Status: models.StatusUnreviewed}}
	tests := []struct {
		key  string
		want string
	}{
		{"f", "reviewed"},
		{"f", "ignored"},
		{"f", "all"},
		{"f", "unreviewed"},
	}
	for _, tt := range tests {
		var msg tea.Msg
		switch tt.key {
		case "f":
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")}
		}
		var cmd tea.Cmd
		m, cmd = Update(m, msg)
		_ = cmd
		if m.Filter != tt.want {
			t.Errorf("after key %q: filter = %q; want %q", tt.key, m.Filter, tt.want)
		}
	}
}

func TestUpdate_markReviewed(t *testing.T) {
	m := NewModel()
	m.Commits = []models.Commit{{Hash: "h1", Subject: "s1"}}
	m.Reviews = map[string]models.ReviewState{"h1": {CommitHash: "h1", Status: models.StatusUnreviewed}}
	m.Selected = 0
	m.OnStatusChange = func(hash, status string) error { return nil }
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")}
	newM, _ := Update(m, msg)
	if newM.Reviews["h1"].Status != models.StatusReviewed {
		t.Errorf("mark reviewed: status = %q; want reviewed", newM.Reviews["h1"].Status)
	}
}

func TestUpdate_markUnreviewed(t *testing.T) {
	m := NewModel()
	m.Commits = []models.Commit{{Hash: "h1"}}
	m.Reviews = map[string]models.ReviewState{"h1": {CommitHash: "h1", Status: models.StatusReviewed}}
	m.Selected = 0
	m.OnStatusChange = func(hash, status string) error { return nil }
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")}
	newM, _ := Update(m, msg)
	if newM.Reviews["h1"].Status != models.StatusUnreviewed {
		t.Errorf("mark unreviewed: status = %q", newM.Reviews["h1"].Status)
	}
}

func TestUpdate_emptyState(t *testing.T) {
	m := NewModel()
	m.Filter = "unreviewed"
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}
	newM, _ := Update(m, msg)
	if newM.Width != 80 || newM.Height != 24 {
		t.Errorf("WindowSizeMsg: width=%d height=%d", newM.Width, newM.Height)
	}
}

func TestFilterCycle_order(t *testing.T) {
	order := filterCycleOrder
	if len(order) < 4 {
		t.Fatal("filter cycle should have at least 4 entries")
	}
	next := make(map[string]string)
	for i := 0; i < len(order); i++ {
		next[order[i]] = order[(i+1)%len(order)]
	}
	if next["unreviewed"] != "reviewed" && next["unreviewed"] != "all" {
		t.Errorf("unreviewed next should be reviewed or all, got %s", next["unreviewed"])
	}
}
