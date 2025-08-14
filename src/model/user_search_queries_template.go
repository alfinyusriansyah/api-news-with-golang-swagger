package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserSearchQueriesTemplate merepresentasikan template pencarian berita
// yang bisa digunakan untuk membuat banyak UserSearchQuery.
// Relasi: One-to-Many dengan UserSearchQuery (melalui TemplateID).
type UserSearchQueriesTemplate struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`                     // ID unik template
	TemplateName string    `gorm:"column:template_name;not null" json:"template_name"` // Nama template
	Description  string    `gorm:"column:description" json:"description"`              // Deskripsi template
	Color        string    `gorm:"column:color" json:"color"`                          // Warna label template
	OwnerID      uuid.UUID `gorm:"column:owner_id;type:uuid" json:"owner_id"`          // ID pemilik template
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	Queries []UserSearchQuery `gorm:"foreignKey:TemplateID" json:"queries,omitempty"` // Daftar query yang menggunakan template ini
}

// BeforeCreate mengisi ID UUID sebelum data disimpan ke database
func (u *UserSearchQueriesTemplate) BeforeCreate(tx *gorm.DB) error {
	u.ID = uuid.New()
	return nil
}

// TableName mengatur nama tabel di database
func (UserSearchQueriesTemplate) TableName() string {
	return "user_search_queries_template"
}
