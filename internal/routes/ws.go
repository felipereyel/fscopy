package routes

import (
	"bytes"
	"context"

	"goth/internal/config"
	"goth/internal/controllers"

	"github.com/a-h/templ"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

type wsRouteHandler func(*controllers.CopyController, *controllers.FileController, config.PairConfig, *websocket.Conn)

func sendPartsWS(conn *websocket.Conn, parts []templ.Component) error {
	buf := new(bytes.Buffer)
	for _, part := range parts {
		if err := part.Render(context.Background(), buf); err != nil {
			return err
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return conn.WriteMessage(websocket.TextMessage, buf.Bytes())
}

func bindWSCtx(cc *controllers.CopyController, fc *controllers.FileController, pair config.PairConfig, handler wsRouteHandler) fiber.Handler {
	return websocket.New(func(conn *websocket.Conn) {
		handler(cc, fc, pair, conn)
	})
}

func wsUpgrade(c fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(c) {
		c.Locals("allowed", true)
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}
