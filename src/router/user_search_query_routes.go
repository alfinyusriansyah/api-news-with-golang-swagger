package router

import (
	"app/src/controller"
	m "app/src/middleware"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func UserSearchQueriesRoutes(v1 fiber.Router, u service.UserService, s service.UserSearchQueriesService) {
	ctrl := controller.NewUserSearchQueriesController(s)

	r := v1.Group("/user-search-queries")
	r.Use(m.Auth(u, "manageUserSearchQueries"))

	r.Get("/", ctrl.GetAll)
	r.Get("", ctrl.GetAll)
	r.Get("/:id", ctrl.GetByID)
	r.Post("/", ctrl.Create)
	r.Put("/:id", ctrl.Update)
	r.Delete("/:id", ctrl.Delete)
	r.Get("/:id/preview", ctrl.PreviewByID)
	r.Post("/preview", ctrl.Preview)
}
