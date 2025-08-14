package service

import (
	"app/src/model"
	"app/src/utils"
	"app/src/validation"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserSearchQueriesService interface {
	GetAll(c *fiber.Ctx, q *validation.QueryNews) ([]model.UserSearchQuery, error)
	GetByID(c *fiber.Ctx, id uuid.UUID) (*model.UserSearchQuery, error)
	Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error)
	Update(c *fiber.Ctx, id uuid.UUID, data *model.UserSearchQuery) error
	Delete(c *fiber.Ctx, id uuid.UUID) error
	Preview(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) ([]model.NewsWithMedia, int64, int, int, error)
	PreviewByID(c *fiber.Ctx, id uuid.UUID, page, limit int) ([]model.NewsWithMedia, int64, int, int, error)
	PreviewByIDWithContext(ctx context.Context, id uuid.UUID, page, limit int) ([]model.NewsWithMedia, int64, int, int, error)
	SaveQueryResults(queryID uuid.UUID, news []model.NewsWithMedia) error
	GetAllWithoutPagination() ([]model.UserSearchQuery, error)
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
func (s *userSearchQueriesService) PreviewByIDWithContext(ctx context.Context, id uuid.UUID, page, limit int) ([]model.NewsWithMedia, int64, int, int, error) {
	return s.previewByIDWithContext(ctx, id, page, limit)
}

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

func (s *userSearchQueriesService) Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil || userID == uuid.Nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid user_id format")
	}

	var user model.User
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch user")
	}
	if req.TypeAttributes == "" {
		req.TypeAttributes = "title"
	}
	var parsedTemplateID *uuid.UUID
	if req.TemplateID != "" {
		tid, err := uuid.Parse(req.TemplateID)
		if err != nil {
			return nil, err
		}
		parsedTemplateID = &tid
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
		Status:          "active",
		TemplateID:      parsedTemplateID, // ✅ langsung assign hasil parsing
	}

	if err := s.DB.WithContext(c.Context()).Create(query).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to create search query")
	}

	// Pass the context directly to the background task
	go s.saveQueryResults(c.Context(), query)

	return query, nil
}

func (s *userSearchQueriesService) saveQueryResults(ctx context.Context, query *model.UserSearchQuery) {
	// Create a new context with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Get news preview using the context
	news, _, _, _, err := s.previewByIDWithContext(ctx, query.ID, 1, 100)
	if err != nil {
		s.Log.Errorf("Failed to fetch preview news: %+v", err)
		return
	}

	// Save results using the context
	if err := s.saveQueryResultsWithContext(ctx, query.ID, news); err != nil {
		s.Log.Errorf("Failed to save query results: %+v", err)
	}
}

func (s *userSearchQueriesService) previewByIDWithContext(ctx context.Context, id uuid.UUID, page, limit int) ([]model.NewsWithMedia, int64, int, int, error) {
	var query model.UserSearchQuery

	if err := s.DB.WithContext(ctx).First(&query, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, 0, 0, fiber.NewError(fiber.StatusNotFound, "Search query not found")
		}
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch search query")
	}

	req := validation.CreateUserSearchQueryRequest{
		Name:             query.Name,
		Keyword:          query.Keyword,
		Languages:        query.Languages,
		Categories:       query.Categories,
		PublishLocations: query.PublishLocation,
		MediaIDs:         []int(query.MediaIDs),
		FromDate:         query.FromDate,
		EndDate:          query.EndDate,
		UserID:           query.UserID.String(),
		TypeAttributes:   query.TypeAttributes,
	}

	return s.previewWithPaginationWithContext(ctx, &req, page, limit)
}

func (s *userSearchQueriesService) saveQueryResultsWithContext(ctx context.Context, queryID uuid.UUID, news []model.NewsWithMedia) error {
	tx := s.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, n := range news {
		result := model.UserSearchResult{
			SearchQueryID: queryID,
			NewsID:        n.ID,
			CreatedAt:     time.Now(),
		}

		if err := tx.Create(&result).Error; err != nil {
			tx.Rollback()
			s.Log.Errorf("Failed to save search result: %+v", err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to save search results")
		}
	}

	if err := tx.Commit().Error; err != nil {
		s.Log.Errorf("Failed to commit transaction: %+v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to save search results")
	}

	return nil
}

func (s *userSearchQueriesService) previewWithPaginationWithContext(ctx context.Context, req *validation.CreateUserSearchQueryRequest, page, limit int) ([]model.NewsWithMedia, int64, int, int, error) {
	var news []model.NewsWithMedia
	var total int64

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	typeAttr := strings.ToLower(strings.TrimSpace(req.TypeAttributes))
	if typeAttr == "" {
		typeAttr = "title"
	}

	db := s.DB.WithContext(ctx).Model(&model.TemporaryNewsData{}).Preload("Media")

	if len(req.MediaIDs) > 0 {
		db = db.Where("media_id IN ?", req.MediaIDs)
	}

	if req.Categories != "" {
		db = db.Where("category ILIKE ?", "%"+req.Categories+"%")
	}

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

	if !req.FromDate.IsZero() && !req.EndDate.IsZero() {
		db = db.Where("published_at BETWEEN ? AND ?", req.FromDate, req.EndDate)
	} else if !req.FromDate.IsZero() {
		db = db.Where("published_at >= ?", req.FromDate)
	} else if !req.EndDate.IsZero() {
		db = db.Where("published_at <= ?", req.EndDate)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count news data")
	}

	if err := db.Order("published_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&news).Error; err != nil {
		return nil, 0, 0, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch news data")
	}

	return news, total, page, limit, nil
}

// GetByID - ambil query berdasarkan UUID
func (s *userSearchQueriesService) GetByID(c *fiber.Ctx, id uuid.UUID) (*model.UserSearchQuery, error) {
	var query model.UserSearchQuery
	if err := s.DB.WithContext(c.Context()).First(&query, "id = ?", id).Error; err != nil {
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

// Preview - preview hasil pencarian tanpa simpan
func (s *userSearchQueriesService) Preview(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) ([]model.NewsWithMedia, int64, int, int, error) {
	return s.previewWithPagination(c, req, 1, 10)
}

// PreviewByID - preview by existing search query ID
// Untuk controller
func (s *userSearchQueriesService) PreviewByID(c *fiber.Ctx, id uuid.UUID, page, limit int) ([]model.NewsWithMedia, int64, int, int, error) {
	ctx := c.Context() // atau c.UserContext() kalau pakai Fiber v2.46+

	news, total, page, limit, err := s.previewByIDWithContext(ctx, id, page, limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	for i, n := range news {
		var interactions []model.SocialMediaInteraction
		err := s.DB.WithContext(ctx).
			Table("social_media_interactions smi").
			Joins("JOIN user_search_results usr ON usr.id = smi.user_search_results_id").
			Where("usr.search_query_id = ? AND usr.news_id = ?", id, n.ID).
			Order("smi.created_at DESC").
			Find(&interactions).Error
		if err != nil {
			return nil, 0, 0, 0, err
		}
		news[i].ContentEnglish = ""
		news[i].SummaryEnglish = ""
		news[i].Content = ""
		news[i].TitleEnglish = ""
		news[i].Interactions = interactions
	}

	return news, total, page, limit, nil
}

func (s *userSearchQueriesService) previewWithPagination(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest, page, limit int) ([]model.NewsWithMedia, int64, int, int, error) {
	return s.previewWithPaginationWithContext(c.Context(), req, page, limit)
}

func (s *userSearchQueriesService) SaveQueryResults(queryID uuid.UUID, news []model.NewsWithMedia) error {
	return s.saveQueryResultsWithContext(context.Background(), queryID, news)
}

func (s *userSearchQueriesService) GetAllWithoutPagination() ([]model.UserSearchQuery, error) {
	var queries []model.UserSearchQuery
	if err := s.DB.Order("created_at desc").Find(&queries).Error; err != nil {
		return nil, err
	}
	return queries, nil
}
