package service

import (
	"app/src/model"
	"app/src/validation"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type newsService struct {
	DB *gorm.DB
}

func NewNewsService(db *gorm.DB) NewsService {
	return &newsService{DB: db}
}

func (s *newsService) GetNews(c *fiber.Ctx, q *validation.QueryNews) ([]model.NewsWithMedia, int64, error) {
	var news []model.NewsWithMedia
	var total int64

	db := s.DB.Model(&model.TemporaryNewsData{}).Preload("Media")

	// Filtering
	if len(q.MediaIDs) > 0 {
		db = db.Where("media_id IN ?", q.MediaIDs)
	}
	if q.Category != "" {
		db = db.Where("category ILIKE ?", "%"+q.Category+"%")
	}
	if q.Sentiment != "" {
		db = db.Where("sentiment ILIKE ?", "%"+q.Sentiment+"%")
	}
	if q.DateFrom != "" {
		if from, err := time.Parse("2006-01-02", q.DateFrom); err == nil {
			db = db.Where("published_at >= ?", from)
		}
	}
	if q.DateTo != "" {
		if to, err := time.Parse("2006-01-02", q.DateTo); err == nil {
			db = db.Where("published_at <= ?", to)
		}
	}
	if q.Search != "" {
		db = db.Where(`
		title ILIKE ? OR 
		summary ILIKE ? OR 
		category ILIKE ?`,
			"%"+q.Search+"%", "%"+q.Search+"%", "%"+q.Search+"%")
	}
	// Hitung total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count news data")
	}

	// Pagination
	offset := (q.Page - 1) * q.Limit
	if err := db.Order("published_at DESC").Limit(q.Limit).Offset(offset).Find(&news).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch news data")
	}

	return news, total, nil
}

func (s *newsService) GetNewsByID(c *fiber.Ctx, id int) (*model.NewsWithMedia, error) {
	var news model.NewsWithMedia

	if err := s.DB.
		Preload("Media").
		Model(&model.TemporaryNewsData{}).
		First(&news, "id = ?", id).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			return nil, fiber.NewError(fiber.StatusNotFound, "News not found")
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch news by ID")
	}

	return &news, nil
}
