package service

import (
	"app/src/model"
	"app/src/utils"
	"app/src/validation"
	"errors"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

type UserSearchQueriesService interface {
	GetAll(c *fiber.Ctx, q *validation.QueryNews) ([]model.UserSearchQuery, error)
	GetByID(c *fiber.Ctx, id uuid.UUID) (*model.UserSearchQuery, error)
	Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error)
	Update(c *fiber.Ctx, id uuid.UUID, data *model.UserSearchQuery) error
	Delete(c *fiber.Ctx, id uuid.UUID) error
	Preview(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) ([]model.NewsWithMedia, int64, int, int, error)
}

type userSearchQueriesService struct {
	Log      *logrus.Logger
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewUserSearchQueriesService(db *gorm.DB, validate *validator.Validate) UserSearchQueriesService {
	return &userSearchQueriesService{
		Log:      utils.Log,
		DB:       db,
		Validate: validate,
	}
}

// GetAll - list semua query user
func (s *userSearchQueriesService) GetAll(c *fiber.Ctx, q *validation.QueryNews) ([]model.UserSearchQuery, error) {
	var queries []model.UserSearchQuery

	if err := s.Validate.Struct(q); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	offset := (q.Page - 1) * q.Limit
	db := s.DB.WithContext(c.Context()).
		Order("created_at desc").
		Offset(offset).
		Limit(q.Limit)

	if q.Search != "" {
		searchPattern := "%" + q.Search + "%"
		db = db.Where("name ILIKE ? OR keyword ILIKE ?", searchPattern, searchPattern)
	}

	if err := db.Find(&queries).Error; err != nil {
		s.Log.Errorf("Failed to fetch user search queries: %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch user search queries")
	}

	return queries, nil
}

// Preview - preview hasil pencarian tanpa simpan
func (s *userSearchQueriesService) Preview(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) ([]model.NewsWithMedia, int64, int, int, error) {
	var news []model.NewsWithMedia
	var total int64

	// Validasi body
	if err := s.Validate.Struct(req); err != nil {
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Ambil pagination dari query param
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Default type_attributes
	typeAttr := strings.ToLower(strings.TrimSpace(req.TypeAttributes))
	if typeAttr == "" {
		typeAttr = "title"
	}

	db := s.DB.WithContext(c.Context()).
		Model(&model.TemporaryNewsData{}).
		Preload("Media")

	// Filter media_ids (opsional)
	if len(req.MediaIDs) > 0 {
		db = db.Where("media_id IN ?", req.MediaIDs)
	}

	// Filter category (opsional)
	if req.Categories != "" {
		db = db.Where("category ILIKE ?", "%"+req.Categories+"%")
	}

	// Filter keyword (opsional)
	if req.Keyword != "" {
		likePattern := "%" + req.Keyword + "%"
		switch typeAttr {
		case "title":
			db = db.Where("title ILIKE ?", likePattern)
		case "title summary":
			db = db.Where("(title ILIKE ? OR summary ILIKE ?)", likePattern, likePattern)
		case "full article":
			db = db.Where("(title ILIKE ? OR summary ILIKE ? OR content ILIKE ?)", likePattern, likePattern, likePattern)
		default:
			db = db.Where("title ILIKE ?", likePattern)
		}
	}

	// Filter tanggal (opsional)
	if !req.FromDate.IsZero() && !req.EndDate.IsZero() {
		db = db.Where("published_at BETWEEN ? AND ?", req.FromDate, req.EndDate)
	} else if !req.FromDate.IsZero() {
		db = db.Where("published_at >= ?", req.FromDate)
	} else if !req.EndDate.IsZero() {
		db = db.Where("published_at <= ?", req.EndDate)
	}

	// Hitung total data
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count news data")
	}

	// Ambil data dengan pagination
	if err := db.Order("published_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&news).Error; err != nil {
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch news data")
	}

	return news, total, page, limit, nil
}

// Create - simpan query pencarian user
func (s *userSearchQueriesService) Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil || userID == uuid.Nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid user_id format")
	}

	// Cek user
	var user model.User
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch user")
	}

	query := &model.UserSearchQuery{
		Name:            req.Name,
		Keyword:         req.Keyword,
		Languages:       req.Languages,
		Categories:      req.Categories,
		PublishLocation: req.PublishLocations,
		MediaIDs:        model.IntArray(req.MediaIDs),
		FromDate:        req.FromDate,
		EndDate:         req.EndDate,
		UserID:          userID,
		TypeAttributes:  req.TypeAttributes,
	}

	if err := s.DB.WithContext(c.Context()).Create(query).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to create search query")
	}

	return query, nil
}

// GetByID - ambil query berdasarkan UUID
func (s *userSearchQueriesService) GetByID(c *fiber.Ctx, id uuid.UUID) (*model.UserSearchQuery, error) {
	var query model.UserSearchQuery

	if err := s.DB.WithContext(c.Context()).
		First(&query, "id = ?", id).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Data not found")
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch data")
	}

	return &query, nil
}

// Update - update query berdasarkan UUID
func (s *userSearchQueriesService) Update(c *fiber.Ctx, id uuid.UUID, data *model.UserSearchQuery) error {
	if err := s.DB.Model(&model.UserSearchQuery{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to update data")
	}
	return nil
}

// Delete - hapus query berdasarkan UUID
func (s *userSearchQueriesService) Delete(c *fiber.Ctx, id uuid.UUID) error {
	if err := s.DB.Delete(&model.UserSearchQuery{}, "id = ?", id).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete data")
	}
	return nil
}
