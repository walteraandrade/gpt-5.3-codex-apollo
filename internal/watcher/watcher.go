package watcher

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const debounce = 150 * time.Millisecond

type Watcher struct {
	repoPath string
	ch       chan struct{}
	mu       sync.Mutex
	timer    *time.Timer
}

func New(repoPath string) *Watcher {
	return &Watcher{
		repoPath: repoPath,
		ch:      make(chan struct{}, 1),
	}
}

func (w *Watcher) Events() <-chan struct{} {
	return w.ch
}

func (w *Watcher) Run(ctx context.Context) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	for _, sub := range []string{".git", filepath.Join(".git", "refs", "heads"), filepath.Join(".git", "HEAD")} {
		p := filepath.Join(w.repoPath, sub)
		if err := watcher.Add(p); err != nil {
			continue
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case _, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			w.debouncedSend()
		case err := <-watcher.Errors:
			if err != nil {
				return err
			}
		}
	}
}

func (w *Watcher) debouncedSend() {
	w.mu.Lock()
	if w.timer != nil {
		w.timer.Stop()
	}
	w.timer = time.AfterFunc(debounce, func() {
		w.mu.Lock()
		w.timer = nil
		w.mu.Unlock()
		select {
		case w.ch <- struct{}{}:
		default:
		}
	})
	w.mu.Unlock()
}
