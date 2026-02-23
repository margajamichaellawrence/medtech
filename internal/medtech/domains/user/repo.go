package user

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateUser struct {
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Role         domainmodels.UserRole
	Phone        null.String
}

type UpdateUser struct {
	IDs          []uint64
	Email        null.String
	PasswordHash null.String
	FirstName    null.String
	LastName     null.String
	Role         null.String
	Phone        null.String
	Status       null.String
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

// Create inserts a new user and returns it.
func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateUser) (*domainmodels.User, error) {
	dbUser := &models.User{
		Email:        input.Email,
		PasswordHash: input.PasswordHash,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Role:         string(input.Role),
		Status:       string(domainmodels.UserStatusActive),
		Phone:        input.Phone,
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

	if input.Email.Valid {
		cols["email"] = input.Email.String
	}
	if input.PasswordHash.Valid {
		cols["password_hash"] = input.PasswordHash.String
	}
	if input.FirstName.Valid {
		cols["first_name"] = input.FirstName.String
	}
	if input.LastName.Valid {
		cols["last_name"] = input.LastName.String
	}
	if input.Role.Valid {
		cols["role"] = input.Role.String
	}
	if input.Phone.Valid {
		cols["phone"] = input.Phone.String
	}
	if input.Status.Valid {
		cols["status"] = input.Status.String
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
