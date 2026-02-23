package payment

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapPayments(dbPayments models.PaymentSlice) []*domainmodels.Payment {
	result := make([]*domainmodels.Payment, len(dbPayments))
	for i, db := range dbPayments {
		result[i] = mapPayment(db)
	}
	return result
}

func mapPayment(db *models.Payment) *domainmodels.Payment {
	amount, _ := db.Amount.Float64()

	return &domainmodels.Payment{
		ID:        db.ID,
		JobID:     db.JobID,
		MedtechID: db.MedtechID,
		Amount:    amount,
		Status:    domainmodels.PaymentStatus(db.Status),
		PaidAt:    db.PaidAt,
		CreatedAt: db.CreatedAt,
		UpdatedAt: db.UpdatedAt,
	}
}
