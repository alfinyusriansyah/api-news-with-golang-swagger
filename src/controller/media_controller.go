package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"math"

	"github.com/gofiber/fiber/v2"
)

type MediaController struct {
	MediaService service.MediaService
}

func NewMediaController(s service.MediaService) *MediaController {
	return &MediaController{MediaService: s}
}

// GetListMedia godoc
// @Summary      Get paginated media list
// @Tags         Media
// @Produce      json
// @Param        page query int false "Page number"
// @Param        limit query int false "Items per page"
// @Success      200 {object} response.Common
// @Failure      401 {object} response.Common
// @Router       /media [get]
func (m *MediaController) GetListMedia(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	mediaList, total, err := m.MediaService.GetListMedia(c, page, limit)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithPaginate[model.MediaList]{
		Code:         fiber.StatusOK,
		Status:       "success",
		Message:      "Get media successfully",
		Results:      mediaList,
		Page:         page,
		Limit:        limit,
		TotalPages:   int64(math.Ceil(float64(total) / float64(limit))),
		TotalResults: total,
	})
}
