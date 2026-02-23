package auditlog

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateAuditLog struct {
	UserID       null.Uint64
	Action       string
	ResourceType string
	ResourceID   null.Uint64
	IPAddress    null.String
	Details      map[string]any
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateAuditLog) (*domainmodels.AuditLog, error) {
	dbLog := &models.AuditLog{
		UserID:       input.UserID,
		Action:       input.Action,
		ResourceType: input.ResourceType,
		ResourceID:   input.ResourceID,
		IPAddress:    input.IPAddress,
	}

	if input.Details != nil {
		detailsJSON, err := json.Marshal(input.Details)
		if err != nil {
			return nil, fmt.Errorf("marshaling audit log details: %w", err)
		}
		dbLog.Details = null.JSONFrom(detailsJSON)
	}

	if err := dbLog.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting audit log: %w", err)
	}

	return mapAuditLog(dbLog), nil
}
