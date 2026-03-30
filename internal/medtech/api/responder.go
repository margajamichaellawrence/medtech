package api

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

type Responder struct{}

func NewResponder() *Responder {
	return &Responder{}
}

// Handle responds with 200 on success, or maps the error to an appropriate status.
func (r *Responder) Handle(ctx *fiber.Ctx, data any, err error) error {
	if err != nil {
		return r.handleError(ctx, err)
	}
	return ctx.JSON(data)
}

// HandleCreated responds with 201 on success, or maps the error to an appropriate status.
func (r *Responder) HandleCreated(ctx *fiber.Ctx, data any, err error) error {
	if err != nil {
		return r.handleError(ctx, err)
	}
	return ctx.Status(fiber.StatusCreated).JSON(data)
}

// HandleNoContent responds with 204 on success, or maps the error to an appropriate status.
func (r *Responder) HandleNoContent(ctx *fiber.Ctx, err error) error {
	if err != nil {
		return r.handleError(ctx, err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (r *Responder) handleError(ctx *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return ctx.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
	}
	return ctx.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
}
