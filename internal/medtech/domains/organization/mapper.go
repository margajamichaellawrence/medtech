package organization

import (
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domainmodels"
	"github.com/lawrencemichaelmargaja/medtech/models"
)

func mapOrganizations(dbOrgs models.OrganizationSlice) []*domainmodels.Organization {
	result := make([]*domainmodels.Organization, len(dbOrgs))
	for i, db := range dbOrgs {
		result[i] = mapOrganization(db)
	}
	return result
}

func mapOrganization(db *models.Organization) *domainmodels.Organization {
	return &domainmodels.Organization{
		ID:        db.ID,
		Name:      db.Name,
		Address:   db.Address,
		Phone:     db.Phone,
		CreatedAt: db.CreatedAt,
		UpdatedAt: db.UpdatedAt,
	}
}
