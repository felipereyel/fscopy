package routes

import (
	"errors"
	"time"

	"goth/internal/components"
	"goth/internal/controllers"
	copysvc "goth/internal/services/copy"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

func enqueueHandler(cc *controllers.CopyController, c fiber.Ctx) error {
	for _, value := range c.Request().PostArgs().PeekMulti("paths") {
		name := string(value)
		if name == "" {
			continue
		}
		if err := cc.Enqueue(name); err != nil && !errors.Is(err, copysvc.ErrAlreadyQueued) {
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

func clearHandler(cc *controllers.CopyController, c fiber.Ctx) error {
	cc.Clear()
	return c.SendStatus(fiber.StatusOK)
}

func wsQueueHandler(cc *controllers.CopyController, fc *controllers.FileController, conn *websocket.Conn) {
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

	for {
		var snap = cc.Snapshot()
		select {
		case <-closed:
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			snap = update
		case <-ticker.C:
			if snap.Current == nil {
				continue
			}
		}

		source, err := fc.ListSource()
		if err != nil {
			return
		}
		dest, err := fc.ListDest()
		if err != nil {
			return
		}

		if err := sendPageWS(conn, components.QueueUpdate(snap, source, dest, queuedNames(snap))); err != nil {
			return
		}
	}
}
