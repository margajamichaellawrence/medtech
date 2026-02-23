package auditlog

import (
	"encoding/json"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapAuditLogs(dbLogs models.AuditLogSlice) []*domainmodels.AuditLog {
	result := make([]*domainmodels.AuditLog, len(dbLogs))
	for i, db := range dbLogs {
		result[i] = mapAuditLog(db)
	}
	return result
}

func mapAuditLog(db *models.AuditLog) *domainmodels.AuditLog {
	var details map[string]any
	if db.Details.Valid {
		_ = json.Unmarshal(db.Details.JSON, &details)
	}

	return &domainmodels.AuditLog{
		ID:           db.ID,
		UserID:       db.UserID,
		Action:       db.Action,
		ResourceType: db.ResourceType,
		ResourceID:   db.ResourceID,
		IPAddress:    db.IPAddress,
		Details:      details,
		CreatedAt:    db.CreatedAt,
	}
}
