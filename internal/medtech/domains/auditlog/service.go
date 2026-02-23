package auditlog

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/aarondl/null/v8"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
)

type CreateInput struct {
	UserID       null.Uint64
	Action       string
	ResourceType string
	ResourceID   null.Uint64
	IPAddress    null.String
	Details      map[string]any
}

type Service struct {
	db    *sql.DB
	store *Store
	repo  *Repo
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db:    db,
		store: NewStore(),
		repo:  NewRepo(),
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domainmodels.AuditLog, error) {
	if input.Action == "" {
		return nil, fmt.Errorf("action is required")
	}
	if input.ResourceType == "" {
		return nil, fmt.Errorf("resource type is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback()

	result, err := s.repo.Create(ctx, tx, CreateAuditLog{
		UserID:       input.UserID,
		Action:       input.Action,
		ResourceType: input.ResourceType,
		ResourceID:   input.ResourceID,
		IPAddress:    input.IPAddress,
		Details:      input.Details,
	})
	if err != nil {
		return nil, err
	}

	return result, tx.Commit()
}

func (s *Service) Get(ctx context.Context, filter Filter) (*domainmodels.AuditLog, error) {
	if len(filter.IDs) == 0 && !filter.UserID.Valid && !filter.Action.Valid && !filter.ResourceType.Valid && !filter.ResourceID.Valid {
		return nil, fmt.Errorf("at least one filter field is required")
	}
	return s.store.AuditLog(ctx, s.db, filter)
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domainmodels.AuditLog, error) {
	return s.store.AuditLogs(ctx, s.db, filter)
}
