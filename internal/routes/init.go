package routes

import (
	"goth/internal/config"
	"goth/internal/controllers"
	copysvc "goth/internal/services/copy"

	"github.com/gofiber/fiber/v3"
)

type pairEntry struct {
	fc  *controllers.FileController
	cfg config.PairConfig
}

func healthzHandler(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func Init(app *fiber.App, cfg config.ServerConfigs) {
	cc := controllers.NewCopyController(copysvc.New())

	pairs := make(map[string]pairEntry, len(cfg.Pairs))
	for _, pair := range cfg.Pairs {
		pairs[pair.Name] = pairEntry{
			fc:  controllers.NewFileController(pair),
			cfg: pair,
		}
	}

	app.Get("/", func(c fiber.Ctx) error { return c.Redirect().To("/p/" + cfg.Pairs[0].Name) })

	for name, entry := range pairs {
		app.Get("/p/"+name, func(c fiber.Ctx) error { return homeHandler(entry, cfg.Pairs, cc, c) })
		app.Get("/p/"+name+"/panels", func(c fiber.Ctx) error { return panelsHandler(entry, cc, c) })
		app.Post("/p/"+name+"/queue", func(c fiber.Ctx) error { return enqueueHandler(entry, cc, c) })
		app.Post("/p/"+name+"/queue/cancel/:id", func(c fiber.Ctx) error { return cancelHandler(cc, c) })
		app.Post("/p/"+name+"/status/:folder", func(c fiber.Ctx) error { return statusHandler(entry, cc, c) })
		app.Get("/p/"+name+"/queue/ws", wsUpgrade, bindWSCtx(cc, entry.fc, entry.cfg, wsQueueHandler))
	}

	app.Use("/statics", staticsHandler)
	app.Use("/healthz", healthzHandler)
	app.Use(notFoundHandler)
}
