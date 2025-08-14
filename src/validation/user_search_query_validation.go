package validation

import "time"

// CreateUserSearchQueryRequest represents the request body for creating a new search query
type CreateUserSearchQueryRequest struct {
	Name             string     `json:"name" validate:"required" example:"search name"`
	Keyword          string     `json:"keyword" validate:"required" example:"berita"`
	Languages        string     `json:"languages" example:"indonesia"`
	Categories       string     `json:"categories" example:"hiburan"`
	PublishLocations string     `json:"publish_locations" example:"jakarta"`
	MediaIDs         []int      `json:"media_ids" validate:"omitempty,dive,number" example:"1,2,3"`
	UserID           string     `json:"user_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000" swaggerignore:"true"`
	TypeAttributes   string     `json:"type_attributes" example:"{\"key\":\"value\"}"`
	FromDate         *time.Time `json:"from_date" example:"2025-01-01T00:00:00Z"`
	EndDate          *time.Time `json:"end_date" example:"2025-01-31T23:59:59Z"`
}

type NewsPreviewDTO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Summary   string `json:"summary,omitempty"`
	Content   string `json:"content,omitempty"`
	Category  string `json:"category,omitempty"`
	Sentiment string `json:"sentiment,omitempty"`
	Language  string `json:"language,omitempty"`
}
