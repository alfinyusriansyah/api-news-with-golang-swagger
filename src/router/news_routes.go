package router

import (
	"app/src/controller"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func NewsRoutes(v1 fiber.Router, newsService service.NewsService) {
	newsController := controller.NewNewsController(newsService)

	news := v1.Group("/news")

	news.Get("/", newsController.GetNews)
	news.Get("/:id", newsController.GetNewsByID)
}
