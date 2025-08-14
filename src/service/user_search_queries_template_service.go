package service

import (
	"app/src/model"
	"app/src/validation"
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserSearchQueriesTemplateService interface {
	GetAll(ctx context.Context) ([]model.UserSearchQueriesTemplate, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.UserSearchQueriesTemplate, error)
	Create(ctx context.Context, req *validation.CreateUserSearchQueriesTemplateRequest) (*model.UserSearchQueriesTemplate, error)
	Update(ctx context.Context, id uuid.UUID, req *validation.UpdateUserSearchQueriesTemplateRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type userSearchQueriesTemplateService struct {
	db       *gorm.DB
	validate *validator.Validate
}

func NewUserSearchQueriesTemplateService(db *gorm.DB, validate *validator.Validate) UserSearchQueriesTemplateService {
	return &userSearchQueriesTemplateService{db: db, validate: validate}
}

func (s *userSearchQueriesTemplateService) GetAll(ctx context.Context) ([]model.UserSearchQueriesTemplate, error) {
	var templates []model.UserSearchQueriesTemplate
	if err := s.db.WithContext(ctx).
		Preload("Queries").
		Find(&templates).Debug().Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (s *userSearchQueriesTemplateService) GetByID(ctx context.Context, id uuid.UUID) (*model.UserSearchQueriesTemplate, error) {
	var template model.UserSearchQueriesTemplate
	if err := s.db.WithContext(ctx).
		Preload("Queries"). // ambil juga queries-nya
		First(&template, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

func (s *userSearchQueriesTemplateService) Create(ctx context.Context, req *validation.CreateUserSearchQueriesTemplateRequest) (*model.UserSearchQueriesTemplate, error) {
	if err := s.validate.Struct(req); err != nil {
		return nil, err
	}
	template := model.UserSearchQueriesTemplate{
		TemplateName: req.TemplateName,
		Description:  req.Description,
		Color:        req.Color,
		OwnerID:      req.OwnerID,
	}
	if err := s.db.WithContext(ctx).Create(&template).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

func (s *userSearchQueriesTemplateService) Update(ctx context.Context, id uuid.UUID, req *validation.UpdateUserSearchQueriesTemplateRequest) error {
	if err := s.validate.Struct(req); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.UserSearchQueriesTemplate{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"template_name": req.TemplateName,
			"description":   req.Description,
			"color":         req.Color,
		}).Error
}

func (s *userSearchQueriesTemplateService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.db.WithContext(ctx).Delete(&model.UserSearchQueriesTemplate{}, "id = ?", id).Error
}
