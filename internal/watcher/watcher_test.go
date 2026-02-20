package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcher_emitsOnGitChange(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git", "refs", "heads")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}
	head := filepath.Join(gitDir, "main")
	if err := os.WriteFile(head, []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	w := New(dir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := w.Events()
	go func() { _ = w.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(head, []byte("def"), 0644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("no event received")
	}
}

func TestWatcher_debouncesRapidWrites(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git", "refs", "heads")
	os.MkdirAll(gitDir, 0755)
	head := filepath.Join(gitDir, "main")
	os.WriteFile(head, []byte("x"), 0644)
	w := New(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ch := w.Events()
	go func() { _ = w.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	for i := 0; i < 5; i++ {
		os.WriteFile(head, []byte{byte('0' + i)}, 0644)
	}
	got := 0
	for {
		select {
		case <-ch:
			got++
			if got > 1 {
				t.Errorf("expected at most 1 event (debounced), got %d", got)
			}
		case <-ctx.Done():
			if got != 1 {
				t.Errorf("expected 1 event, got %d", got)
			}
			return
		}
	}
}
