package models

import "time"

type Repository struct {
	ID        int64
	Name      string
	Path      string
	Active    bool
	CreatedAt time.Time
}
