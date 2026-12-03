package routes

import (
	"goth/internal/components"
	"goth/internal/controllers"

	"github.com/gofiber/fiber/v3"
)

func homeHandler(fc *controllers.FileController, cc *controllers.CopyController, c fiber.Ctx) error {
	source, err := fc.ListSource()
	if err != nil {
		return err
	}

	dest, err := fc.ListDest()
	if err != nil {
		return err
	}

	snap := cc.Snapshot()
	queued := make(map[string]bool)
	for _, job := range snap.Jobs {
		if job.Active() {
			queued[job.Name] = true
		}
	}

	return sendPage(c, components.HomePage(source, dest, snap, queued))
}

func destHandler(fc *controllers.FileController, c fiber.Ctx) error {
	dest, err := fc.ListDest()
	if err != nil {
		return err
	}

	return sendPage(c, components.DestPanel(dest))
}
