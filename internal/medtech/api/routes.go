package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/auth"
)

// Route paths for auth.
var (
	PathLogin     = Path + "/login"
	PathRefresh   = Path + "/refresh"
	PathLogout    = Path + "/logout"
	PathLogoutAll = Path + "/logout-all"
)

// Role constants for readability.
const (
	roleAdmin   = "admin"
	roleDoctor  = "doctor"
	roleMedtech = "medtech"
)

// routes registers all API routes.
func (m *Mux) routes() error {
	authn := auth.Middleware(m.jwt)

	// Role shortcuts — these run AFTER authn, so claims are available.
	adminOnly := auth.RequireRole(roleAdmin)
	adminOrDoctor := auth.RequireRole(roleAdmin, roleDoctor)
	adminOrMedtech := auth.RequireRole(roleAdmin, roleMedtech)
	anyRole := auth.RequireRole(roleAdmin, roleDoctor, roleMedtech)

	// =========================================================================
	// PUBLIC ROUTES
	// =========================================================================

	m.get(PathHealth, m.health)
	m.post(PathLogin, m.login)
	m.post(PathRefresh, m.refresh)
	m.post(PathLogout, m.logout)
	m.post(PathLogoutAll, m.logoutAll, authn)

	// =========================================================================
	// ADMIN ONLY — Users, Organizations, Payments, Audit Logs
	// =========================================================================

	// Users (admin manages all users)
	m.get(PathUser, m.listUsers, authn, adminOnly)
	m.post(PathUser, m.createUser, authn, adminOnly)
	m.get(PathUserID, m.getUser, authn, anyRole)          // all roles can view (handler enforces "own only")
	m.patch(PathUserID, m.updateUser, authn, adminOnly)
	m.delete(PathUserID, m.deleteUser, authn, adminOnly)

	// Organizations (admin manages, everyone can view)
	m.get(PathOrganization, m.listOrganizations, authn, anyRole)
	m.get(PathOrganizationID, m.getOrganization, authn, anyRole)
	m.post(PathOrganization, m.createOrganization, authn, adminOnly)
	m.patch(PathOrganizationID, m.updateOrganization, authn, adminOnly)
	m.delete(PathOrganizationID, m.deleteOrganization, authn, adminOnly)

	// Payments (admin manages, doctor/medtech view own — handler enforces)
	m.get(PathPayment, m.listPayments, authn, anyRole)
	m.get(PathPaymentID, m.getPayment, authn, anyRole)
	m.post(PathPayment, m.createPayment, authn, adminOnly)
	m.patch(PathPaymentID, m.updatePayment, authn, adminOnly)
	m.delete(PathPaymentID, m.deletePayment, authn, adminOnly)

	// Audit Logs (admin only — append-only, no update or delete)
	m.get(PathAuditLog, m.listAuditLogs, authn, adminOnly)
	m.get(PathAuditLogID, m.getAuditLog, authn, adminOnly)
	m.post(PathAuditLog, m.createAuditLog, authn, adminOnly)

	// =========================================================================
	// JOBS — admin + doctor create, medtech works on assigned
	// =========================================================================

	m.get(PathJob, m.listJobs, authn, anyRole)
	m.get(PathJobID, m.getJob, authn, anyRole)
	m.post(PathJob, m.createJob, authn, adminOrDoctor)
	m.patch(PathJobID, m.updateJob, authn, anyRole)        // all roles can update (handler enforces what fields)
	m.delete(PathJobID, m.deleteJob, authn, adminOrDoctor)

	// =========================================================================
	// PROFILES — each role manages their own
	// =========================================================================

	// Doctor Profiles (admin + doctor create/update, everyone can view)
	m.get(PathDoctorProfile, m.listDoctorProfiles, authn, anyRole)
	m.get(PathDoctorProfileID, m.getDoctorProfile, authn, anyRole)
	m.post(PathDoctorProfile, m.createDoctorProfile, authn, adminOrDoctor)
	m.patch(PathDoctorProfileID, m.updateDoctorProfile, authn, adminOrDoctor)
	m.delete(PathDoctorProfileID, m.deleteDoctorProfile, authn, adminOnly)

	// Medtech Profiles (admin + medtech create/update, everyone can view)
	m.get(PathMedtechProfile, m.listMedtechProfiles, authn, anyRole)
	m.get(PathMedtechProfileID, m.getMedtechProfile, authn, anyRole)
	m.post(PathMedtechProfile, m.createMedtechProfile, authn, adminOrMedtech)
	m.patch(PathMedtechProfileID, m.updateMedtechProfile, authn, adminOrMedtech)
	m.delete(PathMedtechProfileID, m.deleteMedtechProfile, authn, adminOnly)

	// =========================================================================
	// TRANSCRIPTIONS — medtech creates, doctor/admin view
	// =========================================================================

	m.get(PathTranscription, m.listTranscriptions, authn, anyRole)
	m.get(PathTranscriptionID, m.getTranscription, authn, anyRole)
	m.post(PathTranscription, m.createTranscription, authn, adminOrMedtech)
	m.patch(PathTranscriptionID, m.updateTranscription, authn, adminOrMedtech)
	m.delete(PathTranscriptionID, m.deleteTranscription, authn, adminOnly)

	// =========================================================================
	// JOB REVIEWS — doctor reviews, admin manages
	// =========================================================================

	m.get(PathJobReview, m.listJobReviews, authn, anyRole)
	m.get(PathJobReviewID, m.getJobReview, authn, anyRole)
	m.post(PathJobReview, m.createJobReview, authn, adminOrDoctor)
	m.patch(PathJobReviewID, m.updateJobReview, authn, adminOrDoctor)
	m.delete(PathJobReviewID, m.deleteJobReview, authn, adminOnly)

	// =========================================================================
	// MESSAGES — everyone sends/views (handler enforces own conversations)
	// =========================================================================

	m.get(PathMessage, m.listMessages, authn, anyRole)
	m.get(PathMessageID, m.getMessage, authn, anyRole)
	m.post(PathMessage, m.createMessage, authn, anyRole)
	m.patch(PathMessageID, m.updateMessage, authn, anyRole)
	m.delete(PathMessageID, m.deleteMessage, authn, adminOnly)

	return nil
}

// health is a simple health check endpoint.
func (m *Mux) health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}
