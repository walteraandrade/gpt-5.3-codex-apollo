package storage

import (
	"context"
	"database/sql"
	"time"

	"github.com/walter/apollo/internal/models"
	_ "modernc.org/sqlite"
)

type DB struct {
	db *sql.DB
}

func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}
	return &DB{db: db}, nil
}

func (d *DB) Close() error {
	return d.db.Close()
}

func (d *DB) EnsureMigrations(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS repositories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			path TEXT NOT NULL UNIQUE,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_repos_path ON repositories(path);

		CREATE TABLE IF NOT EXISTS commits (
			hash TEXT NOT NULL,
			repo_id INTEGER NOT NULL REFERENCES repositories(id),
			author TEXT NOT NULL,
			subject TEXT NOT NULL,
			body TEXT,
			branch TEXT NOT NULL,
			committed_at TEXT NOT NULL,
			detected_at TEXT NOT NULL,
			PRIMARY KEY (hash)
		);
		CREATE INDEX IF NOT EXISTS idx_commits_repo ON commits(repo_id);
		CREATE INDEX IF NOT EXISTS idx_commits_detected ON commits(detected_at);

		CREATE TABLE IF NOT EXISTS review_state (
			commit_hash TEXT NOT NULL PRIMARY KEY REFERENCES commits(hash),
			status TEXT NOT NULL CHECK(status IN ('unreviewed','reviewed','ignored')),
			reviewed_at TEXT,
			note TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_review_status ON review_state(status);

		CREATE TABLE IF NOT EXISTS events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			commit_hash TEXT,
			created_at TEXT NOT NULL,
			payload TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_events_created ON events(created_at);
	`)
	return err
}

func (d *DB) UpsertRepo(ctx context.Context, r *models.Repository) (int64, error) {
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	}
	active := 0
	if r.Active {
		active = 1
	}
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO repositories (name, path, active, created_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(path) DO UPDATE SET name=excluded.name, active=excluded.active`,
		r.Name, r.Path, active, r.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	var id int64
	err = d.db.QueryRowContext(ctx, "SELECT id FROM repositories WHERE path = ?", r.Path).Scan(&id)
	return id, err
}

func (d *DB) InsertCommit(ctx context.Context, c *models.Commit) error {
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO commits (hash, repo_id, author, subject, body, branch, committed_at, detected_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(hash) DO NOTHING`,
		c.Hash, c.RepoID, c.Author, c.Subject, c.Body, c.Branch,
		c.CommittedAt.UTC().Format(time.RFC3339), c.DetectedAt.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	_, err = d.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO review_state (commit_hash, status) VALUES (?, ?)`,
		c.Hash, models.StatusUnreviewed)
	return err
}

func (d *DB) ListCommits(ctx context.Context, filter string) ([]models.Commit, []models.ReviewState, error) {
	q := `SELECT c.hash, c.repo_id, c.author, c.subject, c.body, c.branch, c.committed_at, c.detected_at,
	       COALESCE(r.status, 'unreviewed'), r.reviewed_at, COALESCE(r.note, '')
	      FROM commits c
	      LEFT JOIN review_state r ON r.commit_hash = c.hash
	      ORDER BY c.detected_at DESC`
	switch filter {
	case "reviewed":
		q = `SELECT c.hash, c.repo_id, c.author, c.subject, c.body, c.branch, c.committed_at, c.detected_at,
		     r.status, r.reviewed_at, COALESCE(r.note, '')
		     FROM commits c
		     INNER JOIN review_state r ON r.commit_hash = c.hash AND r.status = 'reviewed'
		     ORDER BY c.detected_at DESC`
	case "ignored":
		q = `SELECT c.hash, c.repo_id, c.author, c.subject, c.body, c.branch, c.committed_at, c.detected_at,
		     r.status, r.reviewed_at, COALESCE(r.note, '')
		     FROM commits c
		     INNER JOIN review_state r ON r.commit_hash = c.hash AND r.status = 'ignored'
		     ORDER BY c.detected_at DESC`
	case "unreviewed":
		q = `SELECT c.hash, c.repo_id, c.author, c.subject, c.body, c.branch, c.committed_at, c.detected_at,
		     COALESCE(r.status, 'unreviewed'), r.reviewed_at, COALESCE(r.note, '')
		     FROM commits c
		     LEFT JOIN review_state r ON r.commit_hash = c.hash
		     WHERE COALESCE(r.status, 'unreviewed') = 'unreviewed'
		     ORDER BY c.detected_at DESC`
	}
	rows, err := d.db.QueryContext(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var commits []models.Commit
	var reviews []models.ReviewState
	for rows.Next() {
		var c models.Commit
		var committedAt, detectedAt string
		var status string
		var reviewedAt sql.NullString
		var note string
		err := rows.Scan(&c.Hash, &c.RepoID, &c.Author, &c.Subject, &c.Body, &c.Branch, &committedAt, &detectedAt, &status, &reviewedAt, &note)
		if err != nil {
			return nil, nil, err
		}
		c.CommittedAt, _ = time.Parse(time.RFC3339, committedAt)
		c.DetectedAt, _ = time.Parse(time.RFC3339, detectedAt)
		commits = append(commits, c)
		var r models.ReviewState
		r.CommitHash = c.Hash
		r.Status = status
		r.Note = note
		if reviewedAt.Valid && reviewedAt.String != "" {
			t, _ := time.Parse(time.RFC3339, reviewedAt.String)
			r.ReviewedAt = &t
		}
		reviews = append(reviews, r)
	}
	return commits, reviews, rows.Err()
}

func (d *DB) LatestCommitHash(ctx context.Context, repoID int64) (string, error) {
	var hash string
	err := d.db.QueryRowContext(ctx, `SELECT hash FROM commits WHERE repo_id = ? ORDER BY detected_at DESC LIMIT 1`, repoID).Scan(&hash)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return hash, err
}

func (d *DB) SetReviewStatus(ctx context.Context, commitHash, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if status == models.StatusReviewed || status == models.StatusIgnored {
		_, err := d.db.ExecContext(ctx,
			`INSERT INTO review_state (commit_hash, status, reviewed_at) VALUES (?, ?, ?)
			 ON CONFLICT(commit_hash) DO UPDATE SET status=excluded.status, reviewed_at=excluded.reviewed_at`,
			commitHash, status, now)
		return err
	}
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO review_state (commit_hash, status) VALUES (?, ?)
		 ON CONFLICT(commit_hash) DO UPDATE SET status=excluded.status, reviewed_at=NULL`,
		commitHash, status)
	return err
}
