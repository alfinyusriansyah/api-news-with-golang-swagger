package service

import (
	"app/src/model"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MediaService interface {
	GetListMedia(c *fiber.Ctx, page, limit int) ([]model.MediaList, int64, error)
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
