package api

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/auth"
	"github.com/lawrencemichaelmargaja/medtech/internal/medtech/domains/user"
)

// --- Request / Response types ---

type ReqLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ReqRefresh struct {
	RefreshToken string `json:"refresh_token"`
}

type ReqLogout struct {
	RefreshToken string `json:"refresh_token"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// --- Handlers ---

func (m *Mux) login(c *fiber.Ctx) error {
	var req ReqLogin
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "email and password are required",
		})
	}

	// 1. Verify credentials.
	result, err := m.bizUser.Login(c.Context(), user.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid email or password",
		})
	}

	// 2. Generate access token (short-lived JWT).
	accessToken, err := m.jwt.GenerateToken(result.ID, string(result.Role))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate access token",
		})
	}

	// 3. Generate refresh token (random string, stored in DB).
	refreshToken, err := m.jwt.GenerateRefreshToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate refresh token",
		})
	}

	// 4. Store refresh token in DB.
	expiresAt := time.Now().Add(m.jwt.RefreshExpiration())
	if err := m.bizRefreshToken.Create(c.Context(), result.ID, refreshToken, expiresAt); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to store refresh token",
		})
	}

	return c.JSON(LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         toUserResponse(result),
	})
}

func (m *Mux) refresh(c *fiber.Ctx) error {
	var req ReqRefresh
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "refresh_token is required",
		})
	}

	// 1. Validate the refresh token (check DB, check expiry).
	userID, err := m.bizRefreshToken.Validate(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired refresh token",
		})
	}

	// 2. Revoke the old refresh token (rotate).
	m.bizRefreshToken.Revoke(c.Context(), req.RefreshToken)

	// 3. Get the user to include their role in the new access token.
	u, err := m.bizUser.Get(c.Context(), user.Filter{IDs: []uint64{userID}})
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "user not found",
		})
	}

	// 4. Generate new access token.
	accessToken, err := m.jwt.GenerateToken(u.ID, string(u.Role))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate access token",
		})
	}

	// 5. Generate new refresh token.
	newRefreshToken, err := m.jwt.GenerateRefreshToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate refresh token",
		})
	}

	// 6. Store new refresh token.
	expiresAt := time.Now().Add(m.jwt.RefreshExpiration())
	if err := m.bizRefreshToken.Create(c.Context(), u.ID, newRefreshToken, expiresAt); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to store refresh token",
		})
	}

	return c.JSON(RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	})
}

func (m *Mux) logout(c *fiber.Ctx) error {
	var req ReqLogout
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "refresh_token is required",
		})
	}

	// Revoke the refresh token — even if it doesn't exist, return success.
	m.bizRefreshToken.Revoke(c.Context(), req.RefreshToken)

	return c.JSON(fiber.Map{"message": "logged out"})
}

func (m *Mux) logoutAll(c *fiber.Ctx) error {
	claims := auth.GetClaims(c)
	if claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	m.bizRefreshToken.RevokeAllForUser(c.Context(), claims.UserID)

	return c.JSON(fiber.Map{"message": "logged out from all devices"})
}
