package server

import (
	"goth/internal/config"
	"goth/internal/routes"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/spf13/cobra"
)

func Serve(cmd *cobra.Command, args []string) {
	cfg := config.GetServerConfigs()

	app := fiber.New(fiber.Config{
		ErrorHandler: routes.ErrorHandler,
	})

	app.Use(cors.New())

	routes.Init(app, cfg)

	if err := app.Listen(cfg.ServerAddress); err != nil {
		panic(err.Error())
	}
}
