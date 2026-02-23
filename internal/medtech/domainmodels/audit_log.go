package domainmodels

import (
	"time"

	"github.com/aarondl/null/v8"
)

type AuditLog struct {
	ID           uint64
	UserID       null.Uint64
	Action       string
	ResourceType string
	ResourceID   null.Uint64
	IPAddress    null.String
	Details      map[string]any
	CreatedAt    time.Time
}
