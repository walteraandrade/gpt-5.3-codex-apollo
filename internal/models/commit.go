package models

import "time"

type Commit struct {
	Hash        string
	RepoID      int64
	Author      string
	Subject     string
	Body        string
	Branch      string
	CommittedAt time.Time
	DetectedAt  time.Time
}
