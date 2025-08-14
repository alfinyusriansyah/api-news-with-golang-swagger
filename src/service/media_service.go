package service

import (
	"app/src/model"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MediaService interface {
	GetListMedia(c *fiber.Ctx, page, limit int) ([]model.MediaList, int64, error)
	GetMediaByID(c *fiber.Ctx, id int) (*model.MediaList, error)
	GetCategoriesFromMedia(c *fiber.Ctx, mediaID int) ([]string, error)
}
type mediaService struct {
	Log *logrus.Logger
	DB  *gorm.DB
}

func NewMediaService(db *gorm.DB) MediaService {
	return &mediaService{
		Log: logrus.New(),
		DB:  db,
	}
}

func (s *mediaService) GetListMedia(c *fiber.Ctx, page, limit int) ([]model.MediaList, int64, error) {
	var mediaList []model.MediaList
	var total int64

	// Count total records
	db := s.DB.Model(&model.MediaList{})
	if err := db.Count(&total).Error; err != nil {
		s.Log.Errorf("Failed to count media: %+v", err)
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count media")
	}

	// Query paginated data
	offset := (page - 1) * limit
	if err := db.Order("id ASC").Limit(limit).Offset(offset).Find(&mediaList).Error; err != nil {
		s.Log.Errorf("Failed to fetch media: %+v", err)
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch media")
	}

	return mediaList, total, nil
}

func (s *mediaService) GetMediaByID(c *fiber.Ctx, id int) (*model.MediaList, error) {
	var media model.MediaList

	if err := s.DB.WithContext(c.Context()).Where("id = ?", id).First(&media).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fiber.NewError(fiber.StatusNotFound, "Media not found")
		}
		s.Log.Errorf("Failed to fetch media by ID: %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch media")
	}

	return &media, nil
}

func (s *mediaService) GetCategoriesFromMedia(c *fiber.Ctx, mediaID int) ([]string, error) {
	var categories []string

	err := s.DB.WithContext(c.Context()).
		Model(&model.TemporaryNewsData{}).
		Select("DISTINCT category").
		Where("media_id = ?", mediaID).
		Pluck("category", &categories).Error

	if err != nil {
		s.Log.Errorf("Failed to fetch categories for media_id=%d: %v", mediaID, err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch categories")
	}

	return categories, nil
}
