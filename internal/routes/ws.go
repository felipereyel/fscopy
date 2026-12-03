package routes

import (
	"bytes"
	"context"

	"goth/internal/controllers"

	"github.com/a-h/templ"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

type wsRouteHandler func(*controllers.CopyController, *controllers.FileController, *websocket.Conn)

func sendPageWS(conn *websocket.Conn, page templ.Component) error {
	buf := new(bytes.Buffer)
	if err := page.Render(context.Background(), buf); err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, buf.Bytes())
}

func bindWSCtx(cc *controllers.CopyController, fc *controllers.FileController, handler wsRouteHandler) fiber.Handler {
	return websocket.New(func(conn *websocket.Conn) {
		handler(cc, fc, conn)
	})
}

func wsUpgrade(c fiber.Ctx) error {
	if websocket.IsWebSocketUpgrade(c) {
		c.Locals("allowed", true)
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}
