package models

import "time"

const (
	EventDetected      = "detected"
	EventNotified      = "notified"
	EventStatusChanged = "status_changed"
	EventError         = "error"
)

type Event struct {
	Type       string
	CommitHash *string
	CreatedAt  time.Time
	Payload    string
}
