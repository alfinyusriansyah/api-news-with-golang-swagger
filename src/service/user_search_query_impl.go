package service

import (
	"app/src/model"
	"app/src/utils"
	"app/src/validation"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserSearchQueriesService interface {
	GetAll(c *fiber.Ctx, q *validation.QueryNews) ([]model.UserSearchQuery, error)
	GetByID(c *fiber.Ctx, id int) (*model.UserSearchQuery, error)
	Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error)
	Update(c *fiber.Ctx, id int, data *model.UserSearchQuery) error
	Delete(c *fiber.Ctx, id int) error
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

func (s *userSearchQueriesService) GetAll(c *fiber.Ctx, q *validation.QueryNews) ([]model.UserSearchQuery, error) {
	var queries []model.UserSearchQuery

	if err := s.Validate.Struct(q); err != nil {
		return nil, err
	}

	offset := (q.Page - 1) * q.Limit
	db := s.DB.WithContext(c.Context()).Order("created_at desc").Offset(offset).Limit(q.Limit)

	if q.Search != "" {
		db = db.Where("name ILIKE ? OR keyword ILIKE ?", "%"+q.Search+"%", "%"+q.Search+"%")
	}

	if err := db.Find(&queries).Error; err != nil {
		s.Log.Errorf("Failed to fetch user search queries: %+v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch user search queries")
	}

	return queries, nil
}

func (s *userSearchQueriesService) GetByID(c *fiber.Ctx, id int) (*model.UserSearchQuery, error) {
	var query model.UserSearchQuery
	if err := s.DB.First(&query, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fiber.NewError(fiber.StatusNotFound, "Data not found")
		}
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch data")
	}
	return &query, nil
}

func (s *userSearchQueriesService) Create(c *fiber.Ctx, req *validation.CreateUserSearchQueryRequest) (*model.UserSearchQuery, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Invalid user_id format")
	}

	query := &model.UserSearchQuery{
		Name:            req.Name,
		Keyword:         req.Keyword,
		Languages:       req.Languages,
		Categories:      req.Categories,
		PublishLocation: req.PublishLocations,
		MediaIDs:        model.IntArray(req.MediaIDs),
		UserID:          userID,
		TypeAttributes:  req.TypeAtributes,
	}

	result := s.DB.WithContext(c.Context()).Create(query)
	if result.Error != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to create search query")
	}

	return query, nil
}

func (s *userSearchQueriesService) Update(c *fiber.Ctx, id int, data *model.UserSearchQuery) error {
	if err := s.DB.Model(&model.UserSearchQuery{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to update data")
	}
	return nil
}

func (s *userSearchQueriesService) Delete(c *fiber.Ctx, id int) error {
	if err := s.DB.Delete(&model.UserSearchQuery{}, id).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete data")
	}
	return nil
}
