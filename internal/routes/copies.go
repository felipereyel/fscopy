package routes

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"goth/internal/components"
	"goth/internal/config"
	"goth/internal/controllers"
	"goth/internal/models"
	repo "goth/internal/repositories/fs"
	copysvc "goth/internal/services/copy"

	"github.com/a-h/templ"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

func enqueueHandler(entry pairEntry, cc *controllers.CopyController, c fiber.Ctx) error {
	paths := c.Request().PostArgs().PeekMulti("paths")
	if len(paths) > 100 {
		return fiber.NewError(fiber.StatusBadRequest, "too many paths")
	}

	for _, value := range paths {
		name := string(value)
		if name == "" || repo.ValidateName(name) != nil {
			continue
		}
		if err := cc.Enqueue(entry.cfg, name); err != nil && !errors.Is(err, copysvc.ErrAlreadyQueued) {
			return err
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func cancelHandler(cc *controllers.CopyController, c fiber.Ctx) error {
	if err := cc.Cancel(c.Params("id")); err != nil {
		if errors.Is(err, copysvc.ErrNotFound) {
			return c.SendStatus(fiber.StatusNotFound)
		}
		return err
	}

	return c.SendStatus(fiber.StatusOK)
}

func wsQueueHandler(cc *controllers.CopyController, fc *controllers.FileController, pair config.PairConfig, conn *websocket.Conn) {
	defer conn.Close()

	updates, unsubscribe := cc.Subscribe()
	defer unsubscribe()

	closed := make(chan struct{})
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				close(closed)
				return
			}
		}
	}()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	diff := newWSDiff()
	var (
		source, dest []models.Folder
		haveListings bool
		lastList     time.Time
	)

	for {
		woke := false
		select {
		case <-closed:
			return
		case _, ok := <-updates:
			if !ok {
				return
			}
			woke = true
		case <-ticker.C:
		}

		// Coalesce the backlog: queued snapshots are superseded by the fresh
		// one taken below, which reflects every publish so far and keeps the
		// byte stream monotonic even when this handler falls behind.
	Drain:
		for {
			select {
			case _, ok := <-updates:
				if !ok {
					return
				}
				woke = true
			default:
				break Drain
			}
		}

		snap := cc.Snapshot()
		if snap.Current == nil && !woke {
			continue
		}

		// Queue events while idle (enqueue, completion, cancel) always carry
		// visible changes, so bypass the listing throttle for them.
		if !haveListings || time.Since(lastList) >= 500*time.Millisecond || (woke && snap.Current == nil) {
			var err error
			source, err = fc.ListSource()
			if err != nil {
				return
			}
			dest, err = fc.ListDest()
			if err != nil {
				return
			}
			haveListings = true
			lastList = time.Now()
		}

		if err := sendPartsWS(conn, diff.apply(snap, pair.Name, source, dest)); err != nil {
			return
		}
	}
}

type wsDiff struct {
	rows     map[string]string
	bars     map[string][2]int64
	srcKeys  string
	destKeys string
}

func newWSDiff() *wsDiff {
	return &wsDiff{
		rows: make(map[string]string),
		bars: make(map[string][2]int64),
	}
}

func rowSignature(hasTag bool, tag models.QueueTag, folder models.Folder) string {
	synced := "no"
	if folder.Synced {
		synced = "yes"
	}
	if !hasTag {
		return "none|" + folder.Status + "|" + synced
	}
	return fmt.Sprintf("%s|%d|%s|%s|%s|%s", tag.Status, tag.Position, tag.Error, tag.ID, folder.Status, synced)
}

func folderKeys(folders []models.Folder) string {
	names := make([]string, 0, len(folders))
	for _, folder := range folders {
		names = append(names, folder.Name)
	}
	return strings.Join(names, "\x00")
}

func (d *wsDiff) apply(snap models.QueueSnapshot, pair string, source, dest []models.Folder) []templ.Component {
	tags := queueTags(snap, pair)
	parts := make([]templ.Component, 0, len(source)+2)

	if srcKeys := folderKeys(source); srcKeys != d.srcKeys {
		parts = append(parts, components.SourcePanelOob(pair, source, tags))
		d.srcKeys = srcKeys
		d.rows = make(map[string]string)
		d.bars = make(map[string][2]int64)
		for _, folder := range source {
			tag, ok := tags[folder.Name]
			d.rows[folder.Name] = rowSignature(ok, tag, folder)
			if ok && tag.Status == models.StatusRunning {
				d.bars[folder.Name] = [2]int64{tag.BytesCopied, tag.TotalBytes}
			}
		}
	} else {
		for _, folder := range source {
			tag, ok := tags[folder.Name]
			sig := rowSignature(ok, tag, folder)
			if d.rows[folder.Name] != sig {
				parts = append(parts, components.SourceRowOob(pair, folder, ok, tag))
				d.rows[folder.Name] = sig
			}
			if ok && tag.Status == models.StatusRunning {
				progress := [2]int64{tag.BytesCopied, tag.TotalBytes}
				if d.bars[folder.Name] != progress {
					parts = append(parts, components.SourceBarOob(folder.Name, tag))
					d.bars[folder.Name] = progress
				}
			} else {
				delete(d.bars, folder.Name)
			}
		}
	}

	if destKeys := folderKeys(dest); destKeys != d.destKeys {
		parts = append(parts, components.DestPanelOob(dest))
		d.destKeys = destKeys
	}

	return parts
}
