package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"math"
	"strconv"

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

// GetMediaByID godoc
// @Summary      Get media by ID
// @Tags         Media
// @Param        id path int true "Media ID"
// @Produce      json
// @Success      200 {object} response.SuccessWithData[model.MediaList]
// @Failure      400 {object} response.Common
// @Failure      404 {object} response.Common
// @Failure      500 {object} response.Common
// @Router       /media/{id} [get]
func (m *MediaController) GetMediaByID(c *fiber.Ctx) error {
	// Parsing ID dari path
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid media ID")
	}

	// Ambil data media dari service
	media, err := m.MediaService.GetMediaByID(c, id)
	if err != nil {
		return err
	}

	// Jika tidak ada media
	if media == nil {
		return fiber.NewError(fiber.StatusNotFound, "Media not found")
	}

	// Return response
	return c.Status(fiber.StatusOK).JSON(response.SuccessWithData[model.MediaList]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get media by ID successfully",
		Data:    *media,
	})
}

// GetCategoryNewFromMedia godoc
// @Summary      Get categories from a specific media
// @Tags         Media
// @Param        media_id path int true "Media ID"
// @Produce      json
// @Success      200 {object} response.SuccessWithData[[]string]
// @Failure      400 {object} response.Common
// @Failure      404 {object} response.Common
// @Failure      500 {object} response.Common
// @Router       /media/categories/{media_id} [get]
func (ctl *MediaController) GetCategoryNewFromMedia(c *fiber.Ctx) error {
	// Ambil parameter media_id dari path
	mediaID, err := strconv.Atoi(c.Params("media_id"))
	if err != nil || mediaID <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid media_id")
	}

	// Panggil service untuk mendapatkan kategori
	categories, err := ctl.MediaService.GetCategoriesFromMedia(c, mediaID)
	if err != nil {
		return err
	}

	// Kalau data kosong, kembalikan 404
	if len(categories) == 0 {
		return fiber.NewError(fiber.StatusNotFound, "No categories found for this media")
	}

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithData[[]string]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Get categories successfully",
		Data:    categories,
	})
}
