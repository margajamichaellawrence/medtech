package user

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domain"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateUser struct {
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Role         domain.UserRole
	Phone        *string
}

type UpdateUser struct {
	IDs          []uint64
	Email        *string
	PasswordHash *string
	FirstName    *string
	LastName     *string
	Role         *domain.UserRole
	Phone        *string
	Status       *domain.UserStatus
}

type Repo struct{}

func New() *Repo {
	return &Repo{}
}

// Create inserts a new user and returns it.
func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateUser) (*domain.User, error) {
	dbUser := &models.User{
		Email:        input.Email,
		PasswordHash: input.PasswordHash,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Role:         string(input.Role),
		Status:       string(domain.UserStatusActive),
	}

	if input.Phone != nil {
		dbUser.Phone = null.StringFrom(*input.Phone)
	}

	if err := dbUser.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting user: %w", err)
	}

	return mapUser(dbUser), nil
}

// Update performs a partial update on users matching the given IDs.
func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateUser) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no user IDs provided")
	}

	cols := make(map[string]interface{})

	if input.Email != nil {
		cols["email"] = *input.Email
	}
	if input.PasswordHash != nil {
		cols["password_hash"] = *input.PasswordHash
	}
	if input.FirstName != nil {
		cols["first_name"] = *input.FirstName
	}
	if input.LastName != nil {
		cols["last_name"] = *input.LastName
	}
	if input.Role != nil {
		cols["role"] = string(*input.Role)
	}
	if input.Phone != nil {
		cols["phone"] = *input.Phone
	}
	if input.Status != nil {
		cols["status"] = string(*input.Status)
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Users(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating users: %w", err)
	}

	return nil
}

// Delete removes users matching the given IDs.
func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no user IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Users(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting users: %w", err)
	}

	return nil
}

func mapUser(db *models.User) *domain.User {
	var phone *string
	if db.Phone.Valid {
		phone = &db.Phone.String
	}

	return &domain.User{
		ID:           db.ID,
		Email:        db.Email,
		PasswordHash: db.PasswordHash,
		FirstName:    db.FirstName,
		LastName:     db.LastName,
		Role:         domain.UserRole(db.Role),
		Phone:        phone,
		Status:       domain.UserStatus(db.Status),
		CreatedAt:    db.CreatedAt,
		UpdatedAt:    db.UpdatedAt,
	}
}
