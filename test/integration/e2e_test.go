//go:build integration

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/walter/apollo/internal/ingest"
	"github.com/walter/apollo/internal/models"
	"github.com/walter/apollo/internal/notifier"
	"github.com/walter/apollo/internal/storage"
)

func TestE2E_detectIngestNotifyAndStatusUpdate(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "db.sqlite")
	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.EnsureMigrations(ctx); err != nil {
		t.Fatalf("EnsureMigrations: %v", err)
	}
	repoPath := createTempRepo(t)
	rid, err := db.UpsertRepo(ctx, &models.Repository{Name: "e2e", Path: repoPath, Active: true})
	if err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	ing := ingest.New(repoPath, 10, db)
	newCommits, err := ing.Run(ctx, rid)
	if err != nil {
		t.Fatalf("Run ingest: %v", err)
	}
	if len(newCommits) == 0 {
		t.Fatal("expected at least one commit from seed")
	}
	var buf []byte
	not := notifier.New(false, true)
	not.FallbackWriter = &byteWriter{&buf}
	for _, c := range newCommits {
		if err := not.Notify(c); err != nil {
			t.Fatalf("Notify: %v", err)
		}
	}
	if len(buf) == 0 {
		t.Error("expected fallback notification output")
	}
	commits, reviews, err := db.ListCommits(ctx, "unreviewed")
	if err != nil {
		t.Fatalf("ListCommits: %v", err)
	}
	if len(commits) < 1 || len(reviews) < 1 {
		t.Errorf("unreviewed: commits=%d reviews=%d", len(commits), len(reviews))
	}
	hash := commits[0].Hash
	if err := db.SetReviewStatus(ctx, hash, models.StatusReviewed); err != nil {
		t.Fatalf("SetReviewStatus: %v", err)
	}
	commits2, _, _ := db.ListCommits(ctx, "reviewed")
	if len(commits2) != 1 || commits2[0].Hash != hash {
		t.Errorf("after mark reviewed: got %d commits", len(commits2))
	}
}

func TestE2E_noArgRunCreatesDBInWorkingRepo(t *testing.T) {
	repoPath := createTempRepo(t)
	binPath := filepath.Join(t.TempDir(), "apollo")

	build := exec.Command("go", "build", "-o", binPath, "./cmd/apollo")
	build.Dir = repoRoot(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build apollo: %v\n%s", err, out)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	run := exec.CommandContext(ctx, binPath)
	run.Dir = repoPath
	run.Env = append(os.Environ(), "TERM=dumb")
	_, _ = run.CombinedOutput()

	dbPath := filepath.Join(repoPath, ".apollo.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected db at %s: %v", dbPath, err)
	}
}

type byteWriter struct{ b *[]byte }

func (w *byteWriter) Write(p []byte) (n int, err error) {
	*w.b = append(*w.b, p...)
	return len(p), nil
}

func createTempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "e2e@test")
	runGit(t, dir, "config", "user.name", "E2E")
	f := filepath.Join(dir, "f")
	if err := os.WriteFile(f, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "f")
	runGit(t, dir, "commit", "-m", "e2e first")
	time.Sleep(50 * time.Millisecond)
	f2 := filepath.Join(dir, "g")
	os.WriteFile(f2, []byte("y"), 0644)
	runGit(t, dir, "add", "g")
	runGit(t, dir, "commit", "-m", "e2e second")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", ".."))
}
