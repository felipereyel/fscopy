package routes

import (
	"goth/internal/components"
	"goth/internal/config"
	"goth/internal/controllers"
	"goth/internal/models"
	"net/url"

	"github.com/gofiber/fiber/v3"
)

// queueTags builds the tag map for one pair's rows. Positions are computed
// globally over the shared queue so tags reflect the real processing order,
// but only jobs belonging to the pair are included in the map.
func queueTags(snap models.QueueSnapshot, pair string) map[string]models.QueueTag {
	tags := make(map[string]models.QueueTag)
	position := 0
	for _, job := range snap.Jobs {
		switch job.Status {
		case models.StatusQueued, models.StatusRunning:
			position++
			if job.Pair != pair {
				continue
			}
			tags[job.Name] = models.QueueTag{
				ID:          job.ID,
				Position:    position,
				Status:      job.Status,
				BytesCopied: job.BytesCopied,
				TotalBytes:  job.TotalBytes,
			}
		case models.StatusError:
			if job.Pair != pair {
				continue
			}
			tags[job.Name] = models.QueueTag{
				ID:     job.ID,
				Status: job.Status,
				Error:  job.Error,
			}
		}
	}
	return tags
}

func homeHandler(entry pairEntry, pairs []config.PairConfig, cc *controllers.CopyController, c fiber.Ctx) error {
	source, err := entry.fc.ListSource()
	if err != nil {
		return err
	}

	dest, err := entry.fc.ListDest()
	if err != nil {
		return err
	}

	return sendPage(c, components.HomePage(pairs, entry.cfg.Name, source, dest, queueTags(cc.Snapshot(), entry.cfg.Name)))
}

func panelsHandler(entry pairEntry, cc *controllers.CopyController, c fiber.Ctx) error {
	source, err := entry.fc.ListSource()
	if err != nil {
		return err
	}

	dest, err := entry.fc.ListDest()
	if err != nil {
		return err
	}

	return sendPage(c, components.PanelsGrid(entry.cfg.Name, source, dest, queueTags(cc.Snapshot(), entry.cfg.Name)))
}

// cycleStatus advances the folder marker: none -> tosave -> saved -> none.
func cycleStatus(status string) string {
	switch status {
	case models.FolderStatusToSave:
		return models.FolderStatusSaved
	case models.FolderStatusSaved:
		return ""
	default:
		return models.FolderStatusToSave
	}
}

func statusHandler(entry pairEntry, cc *controllers.CopyController, c fiber.Ctx) error {
	folder, err := url.PathUnescape(c.Params("folder"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid folder name")
	}

	current, err := entry.fc.FolderStatus(folder)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid folder name")
	}

	if err := entry.fc.SetStatus(folder, cycleStatus(current)); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	folders, err := entry.fc.ListSource()
	if err != nil {
		return err
	}

	tags := queueTags(cc.Snapshot(), entry.cfg.Name)
	for _, f := range folders {
		if f.Name == folder {
			tag, ok := tags[f.Name]
			return sendPage(c, components.SourceRowOob(entry.cfg.Name, f, ok, tag))
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "folder not found")
}
