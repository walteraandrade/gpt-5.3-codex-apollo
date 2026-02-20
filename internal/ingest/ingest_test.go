package ingest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/walter/apollo/internal/models"
	"github.com/walter/apollo/internal/storage"
)

func TestParseLogLine(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		want    models.Commit
		wantErr bool
	}{
		{
			name: "valid",
			line: "abc123\tAuthor Name\tsubject line\t2024-01-15 10:00:00 +0000",
			want: models.Commit{
				Hash: "abc123", Author: "Author Name", Subject: "subject line",
				CommittedAt: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			},
		},
		{
			name:    "too few fields",
			line:    "abc\tAuthor",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLogLine(tt.line, "main", 1, time.Now())
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseLogLine err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.Hash != tt.want.Hash || got.Author != tt.want.Author || got.Subject != tt.want.Subject {
				t.Errorf("got %+v; want %+v", got, tt.want)
			}
		})
	}
}

func TestRun_seedLastN(t *testing.T) {
	repo := createTempRepo(t)
	db := setupStorage(t)
	ctx := context.Background()
	rid, err := db.UpsertRepo(ctx, &models.Repository{Name: "t", Path: repo, Active: true})
	if err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	ing := New(repo, 10, db)
	list, err := ing.Run(ctx, rid)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("got %d commits; want 1", len(list))
	}
	commits, _, _ := db.ListCommits(ctx, "all")
	if len(commits) != 1 {
		t.Errorf("DB has %d commits; want 1", len(commits))
	}
}

func TestRun_incremental_noNewCommits(t *testing.T) {
	repo := createTempRepo(t)
	db := setupStorage(t)
	ctx := context.Background()
	rid, _ := db.UpsertRepo(ctx, &models.Repository{Name: "t", Path: repo, Active: true})
	ing := New(repo, 10, db)
	ing.Run(ctx, rid)
	list, err := ing.Run(ctx, rid)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("second run got %d new commits; want 0", len(list))
	}
}

func setupStorage(t *testing.T) *storage.DB {
	t.Helper()
	path := t.TempDir() + "/db.sqlite"
	db, err := storage.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.EnsureMigrations(context.Background()); err != nil {
		t.Fatalf("EnsureMigrations: %v", err)
	}
	return db
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func createTempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "t@t.com")
	runGit(t, dir, "config", "user.name", "Test")
	writeFile(t, filepath.Join(dir, "f"), "x")
	runGit(t, dir, "add", "f")
	runGit(t, dir, "commit", "-m", "first")
	return dir
}
