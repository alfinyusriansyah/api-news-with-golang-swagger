package router

import (
	"app/src/controller"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func UserSearchQueriesRoutes(v1 fiber.Router, s service.UserSearchQueriesService) {
	// fmt.Println("[DEBUG] UserSearchQueriesRoutes registered")

	ctrl := controller.NewUserSearchQueriesController(s)

	r := v1.Group("/user-search-queries")
	r.Get("/", ctrl.GetAll) // match "/v1/user-search-queries"
	r.Get("", ctrl.GetAll)
	r.Get("/:id", ctrl.GetByID)
	r.Post("/", ctrl.Create)
	r.Put("/:id", ctrl.Update)
	r.Delete("/:id", ctrl.Delete)
}
