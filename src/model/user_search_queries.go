package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IntArray []int

func (a *IntArray) Scan(value interface{}) error {
	var bytes []byte

	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("failed to scan IntArray: %v", value)
	}

	return json.Unmarshal(bytes, a)
}

func (a IntArray) Value() (driver.Value, error) {
	return json.Marshal(a)
}

type UserSearchQuery struct {
	ID              uuid.UUID  `gorm:"primaryKey;not null" json:"id"`
	Name            string     `gorm:"column:name" json:"name"`
	Keyword         string     `gorm:"column:keyword" json:"keyword"`
	Languages       string     `gorm:"column:languages" json:"languages"`
	Categories      string     `gorm:"column:categories" json:"categories"`
	PublishLocation string     `gorm:"column:publish_locations" json:"publish_locations"`
	MediaIDs        IntArray   `gorm:"column:media_ids;type:text" json:"media_ids"`
	Status          string     `gorm:"column:status;default:'active'" json:"status"` // baru
	Color           string     `gorm:"column:color" json:"color"`                    // ✅ warna untuk query
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	UserID          uuid.UUID  `gorm:"column:user_id" json:"user_id" swaggerignore:"true"`
	TypeAttributes  string     `gorm:"column:type_attributes" json:"type_attributes"`
	FromDate        *time.Time `gorm:"column:from_date" json:"from_date"`
	EndDate         *time.Time `gorm:"column:end_date" json:"end_date"`

	TemplateID *uuid.UUID                 `gorm:"column:template_id;type:uuid" json:"template_id"`
	Template   *UserSearchQueriesTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
}

func (userSearchQuery *UserSearchQuery) BeforeCreate(_ *gorm.DB) error {
	userSearchQuery.ID = uuid.New()
	return nil
}

func (UserSearchQuery) TableName() string {
	return "user_search_queries_1"
}
