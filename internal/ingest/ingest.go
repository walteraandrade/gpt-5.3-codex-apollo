package ingest

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/walter/apollo/internal/models"
)

type Committer interface {
	UpsertRepo(ctx context.Context, r *models.Repository) (int64, error)
	InsertCommit(ctx context.Context, c *models.Commit) error
	LatestCommitHash(ctx context.Context, repoID int64) (string, error)
}

type Ingest struct {
	repoPath  string
	seedLastN int
	db        Committer
}

func New(repoPath string, seedLastN int, db Committer) *Ingest {
	return &Ingest{repoPath: repoPath, seedLastN: seedLastN, db: db}
}

func (i *Ingest) Run(ctx context.Context, repoID int64) ([]models.Commit, error) {
	latest, err := i.db.LatestCommitHash(ctx, repoID)
	if err != nil {
		return nil, err
	}
	var rev string
	if latest == "" {
		rev = "HEAD"
	} else {
		rev = latest + "..HEAD"
	}
	branch, err := i.branch(ctx)
	if err != nil {
		branch = "main"
	}
	out, err := i.gitLog(ctx, rev)
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	now := time.Now().UTC()
	var newCommits []models.Commit
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		c, err := parseLogLine(line, branch, repoID, now)
		if err != nil {
			continue
		}
		if err := i.db.InsertCommit(ctx, &c); err != nil {
			return nil, err
		}
		newCommits = append(newCommits, c)
	}
	return newCommits, scanner.Err()
}

func (i *Ingest) branch(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = i.repoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w\n%s", err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

func (i *Ingest) gitLog(ctx context.Context, rev string) (string, error) {
	n := i.seedLastN
	if rev != "HEAD" {
		n = 0
	}
	args := []string{"log", "--format=%H\t%an\t%s\t%ci"}
	if n > 0 {
		args = append(args, "-n", fmt.Sprintf("%d", n))
	}
	args = append(args, rev)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = i.repoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		if rev == "HEAD" {
			var ee *exec.ExitError
			if errors.As(err, &ee) && ee.ExitCode() == 128 {
				msg := strings.ToLower(string(out))
				if strings.Contains(msg, "does not have any commits") ||
					strings.Contains(msg, "bad default revision") ||
					strings.Contains(msg, "unknown revision") {
					return "", nil
				}
			}
		}
		return "", fmt.Errorf("%w\n%s", err, out)
	}
	return string(out), nil
}

func parseLogLine(line, branch string, repoID int64, detectedAt time.Time) (models.Commit, error) {
	parts := strings.SplitN(line, "\t", 4)
	if len(parts) < 4 {
		return models.Commit{}, fmt.Errorf("invalid line: %q", line)
	}
	hash, author, subject, dateStr := parts[0], parts[1], parts[2], parts[3]
	committedAt, err := time.Parse("2006-01-02 15:04:05 -0700", strings.TrimSpace(dateStr))
	if err != nil {
		committedAt = detectedAt
	}
	return models.Commit{
		Hash:        hash,
		RepoID:      repoID,
		Author:      author,
		Subject:     subject,
		Branch:      branch,
		CommittedAt: committedAt,
		DetectedAt:  detectedAt,
	}, nil
}
