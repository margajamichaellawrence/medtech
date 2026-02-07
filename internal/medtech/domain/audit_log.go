package domain

import "time"

type AuditLog struct {
	ID           uint64
	UserID       *uint64
	Action       string
	ResourceType string
	ResourceID   *uint64
	IPAddress    *string
	Details      map[string]any
	CreatedAt    time.Time
}
