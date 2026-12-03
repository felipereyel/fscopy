package routes

import (
	"goth/internal/controllers"
	"goth/internal/repositories/store"

	"github.com/gofiber/fiber/v3"
)

func healthzHandler(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func Init(app *fiber.App) {
	tc := controllers.NewTaskController(store.New())

	app.Get("/", func(c fiber.Ctx) error { return taskList(tc, c) })
	app.Get("/new", func(c fiber.Ctx) error { return taskNew(tc, c) })
	app.Get("/edit/:id", func(c fiber.Ctx) error { return taskEdit(tc, c) })
	app.Post("/edit/:id", func(c fiber.Ctx) error { return taskSave(tc, c) })

	app.Use("/statics", staticsHandler)
	app.Use("/healthz", healthzHandler)
	app.Use(notFoundHandler)
}
