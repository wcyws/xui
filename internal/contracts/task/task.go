// Package task defines the public Controller task persistence record.
package task

import (
	"encoding/json"
	"time"
)

// Status identifies the lifecycle state of a Task.
type Status string

const (
	// StatusQueued is the only state accepted when a Task is first created.
	StatusQueued Status = "queued"
)

// Task is the caller-visible Controller task persistence record. Payload is
// opaque JSON; task consumers own its interpretation.
type Task struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	NodeID    *string         `json:"node_id"`
	Payload   json.RawMessage `json:"payload"`
	Status    Status          `json:"status"`
	Phase     string          `json:"phase"`
	Progress  int             `json:"progress"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
