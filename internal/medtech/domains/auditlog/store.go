package auditlog

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type Filter struct {
	IDs          []uint64
	UserID       null.Uint64
	Action       null.String
	ResourceType null.String
	ResourceID   null.Uint64
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) AuditLogs(ctx context.Context, exec boil.ContextExecutor, filter Filter) ([]*domainmodels.AuditLog, error) {
	mods := []qm.QueryMod{}

	if len(filter.IDs) > 0 {
		ids := make([]interface{}, len(filter.IDs))
		for i, id := range filter.IDs {
			ids[i] = id
		}
		mods = append(mods, qm.WhereIn("id IN ?", ids...))
	}
	if filter.UserID.Valid {
		mods = append(mods, qm.Where("user_id = ?", filter.UserID.Uint64))
	}
	if filter.Action.Valid {
		mods = append(mods, qm.Where("action = ?", filter.Action.String))
	}
	if filter.ResourceType.Valid {
		mods = append(mods, qm.Where("resource_type = ?", filter.ResourceType.String))
	}
	if filter.ResourceID.Valid {
		mods = append(mods, qm.Where("resource_id = ?", filter.ResourceID.Uint64))
	}

	dbLogs, err := models.AuditLogs(mods...).All(ctx, exec)
	if err != nil {
		return nil, fmt.Errorf("querying audit logs: %w", err)
	}

	return mapAuditLogs(dbLogs), nil
}

func (s *Store) AuditLog(ctx context.Context, exec boil.ContextExecutor, filter Filter) (*domainmodels.AuditLog, error) {
	results, err := s.AuditLogs(ctx, exec, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no audit log found")
	}
	if len(results) > 1 {
		return nil, fmt.Errorf("expected 1 audit log, got %d", len(results))
	}

	return results[0], nil
}
