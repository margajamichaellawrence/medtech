package user

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapUsers(dbUsers models.UserSlice) []*domainmodels.User {
	result := make([]*domainmodels.User, len(dbUsers))
	for i, db := range dbUsers {
		result[i] = mapUser(db)
	}
	return result
}

func mapUser(db *models.User) *domainmodels.User {
	return &domainmodels.User{
		ID:           db.ID,
		Email:        db.Email,
		PasswordHash: db.PasswordHash,
		FirstName:    db.FirstName,
		LastName:     db.LastName,
		Role:         domainmodels.UserRole(db.Role),
		Phone:        db.Phone,
		Status:       domainmodels.UserStatus(db.Status),
		CreatedAt:    db.CreatedAt,
		UpdatedAt:    db.UpdatedAt,
	}
}
