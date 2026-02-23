package medtechprofile

import (
	"encoding/json"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapMedtechProfiles(dbProfiles models.MedtechProfileSlice) []*domainmodels.MedtechProfile {
	result := make([]*domainmodels.MedtechProfile, len(dbProfiles))
	for i, db := range dbProfiles {
		result[i] = mapMedtechProfile(db)
	}
	return result
}

func mapMedtechProfile(db *models.MedtechProfile) *domainmodels.MedtechProfile {
	rate, _ := db.RatePerMinute.Float64()

	var specialties []string
	if db.Specialties.Valid {
		_ = json.Unmarshal(db.Specialties.JSON, &specialties)
	}

	return &domainmodels.MedtechProfile{
		ID:            db.ID,
		UserID:        db.UserID,
		RatePerMinute: rate,
		Specialties:   specialties,
		Availability:  domainmodels.Availability(db.Availability),
		CreatedAt:     db.CreatedAt,
		UpdatedAt:     db.UpdatedAt,
	}
}
