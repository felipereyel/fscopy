package routes

import (
	"goth/internal/components"
	"goth/internal/controllers"
	"goth/internal/models"

	"github.com/gofiber/fiber/v3"
)

func queueTags(snap models.QueueSnapshot) map[string]models.QueueTag {
	tags := make(map[string]models.QueueTag)
	position := 0
	for _, job := range snap.Jobs {
		switch job.Status {
		case models.StatusQueued, models.StatusRunning:
			position++
			tags[job.Name] = models.QueueTag{
				ID:          job.ID,
				Position:    position,
				Status:      job.Status,
				BytesCopied: job.BytesCopied,
				TotalBytes:  job.TotalBytes,
			}
		case models.StatusError:
			tags[job.Name] = models.QueueTag{
				ID:     job.ID,
				Status: job.Status,
				Error:  job.Error,
			}
		}
	}
	return tags
}

func homeHandler(fc *controllers.FileController, cc *controllers.CopyController, c fiber.Ctx) error {
	source, err := fc.ListSource()
	if err != nil {
		return err
	}

	dest, err := fc.ListDest()
	if err != nil {
		return err
	}

	return sendPage(c, components.HomePage(source, dest, queueTags(cc.Snapshot())))
}

func srcHandler(fc *controllers.FileController, cc *controllers.CopyController, c fiber.Ctx) error {
	source, err := fc.ListSource()
	if err != nil {
		return err
	}

	return sendPage(c, components.SourcePanel(source, queueTags(cc.Snapshot())))
}

func destHandler(fc *controllers.FileController, c fiber.Ctx) error {
	dest, err := fc.ListDest()
	if err != nil {
		return err
	}

	return sendPage(c, components.DestPanel(dest))
}
