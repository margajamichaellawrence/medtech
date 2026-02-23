package medtechprofile

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/ericlagergren/decimal"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreateMedtechProfile struct {
	UserID        uint64
	RatePerMinute float64
	Specialties   []string
	Availability  domainmodels.Availability
}

type UpdateMedtechProfile struct {
	IDs           []uint64
	RatePerMinute null.Float64
	Specialties   []string
	Availability  null.String
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreateMedtechProfile) (*domainmodels.MedtechProfile, error) {
	specialtiesJSON, err := json.Marshal(input.Specialties)
	if err != nil {
		return nil, fmt.Errorf("marshaling specialties: %w", err)
	}

	dbProfile := &models.MedtechProfile{
		UserID:        input.UserID,
		RatePerMinute: types.NewDecimal(new(decimal.Big).SetFloat64(input.RatePerMinute)),
		Specialties:   null.JSONFrom(specialtiesJSON),
		Availability:  string(input.Availability),
	}

	if err := dbProfile.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting medtech profile: %w", err)
	}

	return mapMedtechProfile(dbProfile), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdateMedtechProfile) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no medtech profile IDs provided")
	}

	cols := make(map[string]interface{})

	if input.RatePerMinute.Valid {
		cols["rate_per_minute"] = input.RatePerMinute.Float64
	}
	if input.Specialties != nil {
		specialtiesJSON, err := json.Marshal(input.Specialties)
		if err != nil {
			return fmt.Errorf("marshaling specialties: %w", err)
		}
		cols["specialties"] = specialtiesJSON
	}
	if input.Availability.Valid {
		cols["availability"] = input.Availability.String
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.MedtechProfiles(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating medtech profiles: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no medtech profile IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.MedtechProfiles(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting medtech profiles: %w", err)
	}

	return nil
}
