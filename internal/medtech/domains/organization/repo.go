package organization

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateOrganization struct {
	Name    string
	Address null.String
	Phone   null.String
}

type UpdateOrganization struct {
	IDs     []uint64
	Name    null.String
	Address null.String
	Phone   null.String
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateOrganization) (*domainmodels.Organization, error) {
	dbOrg := &models.Organization{
		Name:    input.Name,
		Address: input.Address,
		Phone:   input.Phone,
	}

	if err := dbOrg.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting organization: %w", err)
	}

	return mapOrganization(dbOrg), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateOrganization) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no organization IDs provided")
	}

	cols := make(map[string]interface{})

	if input.Name.Valid {
		cols["name"] = input.Name.String
	}
	if input.Address.Valid {
		cols["address"] = input.Address.String
	}
	if input.Phone.Valid {
		cols["phone"] = input.Phone.String
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Organizations(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating organizations: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no organization IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Organizations(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting organizations: %w", err)
	}

	return nil
}
