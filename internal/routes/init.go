package routes

import (
	"goth/internal/config"
	"goth/internal/controllers"
	copysvc "goth/internal/services/copy"

	"github.com/gofiber/fiber/v3"
)

func healthzHandler(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func Init(app *fiber.App, cfg config.ServerConfigs) {
	fc := controllers.NewFileController(cfg)
	cc := controllers.NewCopyController(copysvc.New(cfg))

	app.Get("/", func(c fiber.Ctx) error { return homeHandler(fc, cc, c) })
	app.Get("/src", func(c fiber.Ctx) error { return srcHandler(fc, cc, c) })
	app.Get("/dest", func(c fiber.Ctx) error { return destHandler(fc, c) })
	app.Post("/queue", func(c fiber.Ctx) error { return enqueueHandler(cc, c) })
	app.Post("/queue/clear", func(c fiber.Ctx) error { return clearHandler(cc, c) })
	app.Post("/queue/cancel/:id", func(c fiber.Ctx) error { return cancelHandler(cc, c) })
	app.Get("/queue/ws", wsUpgrade, bindWSCtx(cc, fc, wsQueueHandler))

	app.Use("/statics", staticsHandler)
	app.Use("/healthz", healthzHandler)
	app.Use(notFoundHandler)
}
