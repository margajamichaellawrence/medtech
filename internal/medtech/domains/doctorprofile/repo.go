package doctorprofile

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateDoctorProfile struct {
	UserID         uint64
	OrganizationID null.Uint64
	Specialty      null.String
	LicenseNumber  null.String
	NPINumber      null.String
}

type UpdateDoctorProfile struct {
	IDs            []uint64
	OrganizationID null.Uint64
	Specialty      null.String
	LicenseNumber  null.String
	NPINumber      null.String
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateDoctorProfile) (*domainmodels.DoctorProfile, error) {
	dbProfile := &models.DoctorProfile{
		UserID:         input.UserID,
		OrganizationID: input.OrganizationID,
		Specialty:      input.Specialty,
		LicenseNumber:  input.LicenseNumber,
		NpiNumber:      input.NPINumber,
	}

	if err := dbProfile.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting doctor profile: %w", err)
	}

	return mapDoctorProfile(dbProfile), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateDoctorProfile) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no doctor profile IDs provided")
	}

	cols := make(map[string]interface{})

	if input.OrganizationID.Valid {
		cols["organization_id"] = input.OrganizationID.Uint64
	}
	if input.Specialty.Valid {
		cols["specialty"] = input.Specialty.String
	}
	if input.LicenseNumber.Valid {
		cols["license_number"] = input.LicenseNumber.String
	}
	if input.NPINumber.Valid {
		cols["npi_number"] = input.NPINumber.String
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.DoctorProfiles(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating doctor profiles: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no doctor profile IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.DoctorProfiles(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting doctor profiles: %w", err)
	}

	return nil
}
