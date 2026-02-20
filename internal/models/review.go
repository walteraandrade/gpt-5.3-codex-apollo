package models

import "time"

const (
	StatusUnreviewed = "unreviewed"
	StatusReviewed   = "reviewed"
	StatusIgnored    = "ignored"
)

type ReviewState struct {
	CommitHash  string
	Status      string
	ReviewedAt  *time.Time
	Note        string
}
