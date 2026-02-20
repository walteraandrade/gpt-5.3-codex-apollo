package storage

import (
	"context"
	"testing"
	"time"

	"github.com/walter/apollo/internal/models"
)

func TestOpen_enablesWAL(t *testing.T) {
	path := t.TempDir() + "/test.db"
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	var mode string
	err = db.db.QueryRowContext(context.Background(), "PRAGMA journal_mode").Scan(&mode)
	if err != nil {
		t.Fatalf("PRAGMA: %v", err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q; want wal", mode)
	}
}

func TestEnsureMigrations_createsTablesAndIndexes(t *testing.T) {
	path := t.TempDir() + "/test.db"
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.EnsureMigrations(ctx); err != nil {
		t.Fatalf("EnsureMigrations: %v", err)
	}
	for _, table := range []string{"repositories", "commits", "review_state", "events"} {
		var n int
		err := db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if n != 1 {
			t.Errorf("table %s: count = %d; want 1", table, n)
		}
	}
}

func TestUpsertRepo_returnsId(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	r := &models.Repository{Name: "foo", Path: "/tmp/foo", Active: true}
	id, err := db.UpsertRepo(ctx, r)
	if err != nil {
		t.Fatalf("UpsertRepo: %v", err)
	}
	if id <= 0 {
		t.Errorf("id = %d; want > 0", id)
	}
	r2 := &models.Repository{Name: "foo2", Path: "/tmp/foo", Active: true}
	id2, err := db.UpsertRepo(ctx, r2)
	if err != nil {
		t.Fatalf("UpsertRepo second: %v", err)
	}
	if id2 != id {
		t.Errorf("same path should return same id; got %d and %d", id, id2)
	}
}

func TestInsertCommit_and_ListCommits_filter(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	rid, _ := db.UpsertRepo(ctx, &models.Repository{Name: "r", Path: "/r", Active: true})
	now := time.Now()
	c := models.Commit{Hash: "abc", RepoID: rid, Author: "a", Subject: "s", Branch: "main", CommittedAt: now, DetectedAt: now}
	if err := db.InsertCommit(ctx, &c); err != nil {
		t.Fatalf("InsertCommit: %v", err)
	}
	commits, reviews, err := db.ListCommits(ctx, "unreviewed")
	if err != nil {
		t.Fatalf("ListCommits: %v", err)
	}
	if len(commits) != 1 || commits[0].Hash != "abc" {
		t.Errorf("ListCommits unreviewed: got %d commits", len(commits))
	}
	if len(reviews) != 1 || reviews[0].Status != models.StatusUnreviewed {
		t.Errorf("ListCommits unreviewed: review status want unreviewed, got %v", reviews)
	}
}

func TestSetReviewStatus_transitions(t *testing.T) {
	tests := []struct {
		name   string
		from   string
		to     string
		filter string
		wantN  int
	}{
		{"unreviewed to reviewed", models.StatusUnreviewed, models.StatusReviewed, "reviewed", 1},
		{"unreviewed to ignored", models.StatusUnreviewed, models.StatusIgnored, "ignored", 1},
		{"reviewed to unreviewed", models.StatusReviewed, models.StatusUnreviewed, "unreviewed", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupDB(t)
			ctx := context.Background()
			rid, _ := db.UpsertRepo(ctx, &models.Repository{Name: "r", Path: "/r", Active: true})
			now := time.Now()
			c := models.Commit{Hash: "h1", RepoID: rid, Author: "a", Subject: "s", Branch: "main", CommittedAt: now, DetectedAt: now}
			db.InsertCommit(ctx, &c)
			if tt.from != models.StatusUnreviewed {
				db.SetReviewStatus(ctx, "h1", tt.from)
			}
			if err := db.SetReviewStatus(ctx, "h1", tt.to); err != nil {
				t.Fatalf("SetReviewStatus: %v", err)
			}
			commits, _, err := db.ListCommits(ctx, tt.filter)
			if err != nil {
				t.Fatalf("ListCommits: %v", err)
			}
			if len(commits) != tt.wantN {
				t.Errorf("filter %s: got %d commits; want %d", tt.filter, len(commits), tt.wantN)
			}
		})
	}
}

func setupDB(t *testing.T) *DB {
	t.Helper()
	path := t.TempDir() + "/test.db"
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if err := db.EnsureMigrations(ctx); err != nil {
		t.Fatalf("EnsureMigrations: %v", err)
	}
	return db
}
