package doctorprofile

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapDoctorProfiles(dbProfiles models.DoctorProfileSlice) []*domainmodels.DoctorProfile {
	result := make([]*domainmodels.DoctorProfile, len(dbProfiles))
	for i, db := range dbProfiles {
		result[i] = mapDoctorProfile(db)
	}
	return result
}

func mapDoctorProfile(db *models.DoctorProfile) *domainmodels.DoctorProfile {
	return &domainmodels.DoctorProfile{
		ID:             db.ID,
		UserID:         db.UserID,
		OrganizationID: db.OrganizationID,
		Specialty:      db.Specialty,
		LicenseNumber:  db.LicenseNumber,
		NPINumber:      db.NpiNumber,
		CreatedAt:      db.CreatedAt,
		UpdatedAt:      db.UpdatedAt,
	}
}
