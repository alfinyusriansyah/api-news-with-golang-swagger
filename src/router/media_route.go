package router

import (
	"app/src/controller"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func MediaRoutes(v1 fiber.Router, u service.UserService, mediaService service.MediaService) {
	ctrl := controller.NewMediaController(mediaService)

	r := v1.Group("/media")
	// r.Use(m.Auth(u, "manageMedia")) // middleware auth, permission "manageMedia"

	r.Get("/", ctrl.GetListMedia)
	r.Get("", ctrl.GetListMedia) // optional kalau mau support tanpa slash
	r.Get("/:id", ctrl.GetMediaByID)
	r.Get("/categories/:media_id", ctrl.GetCategoryNewFromMedia)
}
