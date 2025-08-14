package validation

import "github.com/google/uuid"

// CreateUserSearchQueriesTemplateRequest digunakan saat membuat template baru
type CreateUserSearchQueriesTemplateRequest struct {
	TemplateName string    `json:"template_name" validate:"required,min=3"`
	Description  string    `json:"description" validate:"max=255"`
	Color        string    `json:"color" validate:"required"`
	OwnerID      uuid.UUID `json:"-"` // diisi otomatis dari token user
}

// UpdateUserSearchQueriesTemplateRequest digunakan saat update template
type UpdateUserSearchQueriesTemplateRequest struct {
	TemplateName string `json:"template_name" validate:"required,min=3"`
	Description  string `json:"description" validate:"max=255"`
	Color        string `json:"color" validate:"required"`
}
