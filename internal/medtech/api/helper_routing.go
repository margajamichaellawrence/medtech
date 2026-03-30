package api

import (
	"github.com/gofiber/fiber/v2"
)

func (m *Mux) get(path string, handler fiber.Handler, middlewares ...fiber.Handler) fiber.Router {
	return m.app.Get(path, append(middlewares, handler)...)
}

func (m *Mux) post(path string, handler fiber.Handler, middlewares ...fiber.Handler) fiber.Router {
	return m.app.Post(path, append(middlewares, handler)...)
}

func (m *Mux) patch(path string, handler fiber.Handler, middlewares ...fiber.Handler) fiber.Router {
	return m.app.Patch(path, append(middlewares, handler)...)
}

func (m *Mux) delete(path string, handler fiber.Handler, middlewares ...fiber.Handler) fiber.Router {
	return m.app.Delete(path, append(middlewares, handler)...)
}
