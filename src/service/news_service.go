package service

import (
	"app/src/model"
	"app/src/validation"
	"github.com/gofiber/fiber/v2"
)

type NewsService interface {
	GetNews(c *fiber.Ctx, q *validation.QueryNews) ([]model.NewsWithMedia, int64, error)
	GetNewsByID(c *fiber.Ctx, id int) (*model.NewsWithMedia, error)
}
