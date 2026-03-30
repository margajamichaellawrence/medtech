package api

import "fmt"

var (
	Path = ""

	// Health
	PathHealth = fmt.Sprintf("%s/health", Path)

	// Users
	PathUser   = fmt.Sprintf("%s/users", Path)
	PathUserID = fmt.Sprintf("%s/:id", PathUser)

	// Organizations
	PathOrganization   = fmt.Sprintf("%s/organizations", Path)
	PathOrganizationID = fmt.Sprintf("%s/:id", PathOrganization)

	// Jobs
	PathJob   = fmt.Sprintf("%s/jobs", Path)
	PathJobID = fmt.Sprintf("%s/:id", PathJob)

	// Doctor Profiles
	PathDoctorProfile   = fmt.Sprintf("%s/doctor-profiles", Path)
	PathDoctorProfileID = fmt.Sprintf("%s/:id", PathDoctorProfile)

	// Medtech Profiles
	PathMedtechProfile   = fmt.Sprintf("%s/medtech-profiles", Path)
	PathMedtechProfileID = fmt.Sprintf("%s/:id", PathMedtechProfile)

	// Job Reviews
	PathJobReview   = fmt.Sprintf("%s/job-reviews", Path)
	PathJobReviewID = fmt.Sprintf("%s/:id", PathJobReview)

	// Messages
	PathMessage   = fmt.Sprintf("%s/messages", Path)
	PathMessageID = fmt.Sprintf("%s/:id", PathMessage)

	// Payments
	PathPayment   = fmt.Sprintf("%s/payments", Path)
	PathPaymentID = fmt.Sprintf("%s/:id", PathPayment)

	// Transcriptions
	PathTranscription   = fmt.Sprintf("%s/transcriptions", Path)
	PathTranscriptionID = fmt.Sprintf("%s/:id", PathTranscription)

	// Audit Logs
	PathAuditLog   = fmt.Sprintf("%s/audit-logs", Path)
	PathAuditLogID = fmt.Sprintf("%s/:id", PathAuditLog)
)
