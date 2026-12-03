package routes

import (
	"goth/internal/embeded"

	"github.com/gofiber/fiber/v3/middleware/static"
)

var staticsHandler = static.New("statics", static.Config{
	FS:     embeded.Statics,
	MaxAge: 60 * 60,
})
