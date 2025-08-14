package router

import (
	"app/src/controller"
	m "app/src/middleware"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func UserSearchQueriesTemplateRoutes(v1 fiber.Router, u service.UserService, s service.UserSearchQueriesTemplateService) {
	ctrl := controller.NewUserSearchQueriesTemplateController(s)

	r := v1.Group("/user-search-queries-template")
	r.Use(m.Auth(u, "manageUserSearchQueriesTemplate"))

	r.Get("/", ctrl.GetAll)
	r.Get("", ctrl.GetAll) // optional duplicate route seperti di example kamu
	r.Get("/:id", ctrl.GetByID)
	r.Post("/", ctrl.Create)
	r.Put("/:id", ctrl.Update)
	r.Delete("/:id", ctrl.Delete)
}
