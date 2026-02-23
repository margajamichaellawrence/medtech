package payment

import (
	"context"
	"fmt"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/ericlagergren/decimal"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

type CreatePayment struct {
	JobID     uint64
	MedtechID uint64
	Amount    float64
}

type UpdatePayment struct {
	IDs    []uint64
	Amount null.Float64
	Status null.String
	PaidAt null.Time
}

type Repo struct{}

func NewRepo() *Repo {
	return &Repo{}
}

func (r *Repo) Create(ctx context.Context, exec boil.ContextExecutor, input CreatePayment) (*domainmodels.Payment, error) {
	dbPayment := &models.Payment{
		JobID:     input.JobID,
		MedtechID: input.MedtechID,
		Amount:    types.NewDecimal(new(decimal.Big).SetFloat64(input.Amount)),
		Status:    string(domainmodels.PaymentStatusPending),
	}

	if err := dbPayment.Insert(ctx, exec, boil.Infer()); err != nil {
		return nil, fmt.Errorf("inserting payment: %w", err)
	}

	return mapPayment(dbPayment), nil
}

func (r *Repo) Update(ctx context.Context, exec boil.ContextExecutor, input UpdatePayment) error {
	if len(input.IDs) == 0 {
		return fmt.Errorf("no payment IDs provided")
	}

	cols := make(map[string]interface{})

	if input.Amount.Valid {
		cols["amount"] = input.Amount.Float64
	}
	if input.Status.Valid {
		cols["status"] = input.Status.String
	}
	if input.PaidAt.Valid {
		cols["paid_at"] = input.PaidAt.Time
	}

	if len(cols) == 0 {
		return nil
	}

	ids := make([]interface{}, len(input.IDs))
	for i, id := range input.IDs {
		ids[i] = id
	}

	_, err := models.Payments(
		qm.WhereIn("id IN ?", ids...),
	).UpdateAll(ctx, exec, cols)
	if err != nil {
		return fmt.Errorf("updating payments: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, exec boil.ContextExecutor, ids []uint64) error {
	if len(ids) == 0 {
		return fmt.Errorf("no payment IDs provided")
	}

	ifaces := make([]interface{}, len(ids))
	for i, id := range ids {
		ifaces[i] = id
	}

	_, err := models.Payments(
		qm.WhereIn("id IN ?", ifaces...),
	).DeleteAll(ctx, exec)
	if err != nil {
		return fmt.Errorf("deleting payments: %w", err)
	}

	return nil
}
