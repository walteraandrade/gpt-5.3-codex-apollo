package config

import "testing"

func TestDefault_locksBriefDecisions(t *testing.T) {
	c := Default()
	if !c.FallbackToTerminal {
		t.Error("v1: notifier must fallback to terminal when desktop unavailable")
	}
	if !c.UseDesktopNotify {
		t.Error("v1: notifier uses desktop first")
	}
	if !c.IncludeMergeBot {
		t.Error("v1: include merge/bot commits by default")
	}
	if c.SeedLastN != SeedLastNDefault {
		t.Errorf("seed last N default: want %d got %d", SeedLastNDefault, c.SeedLastN)
	}
}
