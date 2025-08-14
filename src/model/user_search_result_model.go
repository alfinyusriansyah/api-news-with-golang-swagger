package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserSearchResult struct {
	ID            uuid.UUID `gorm:"primaryKey;not null" json:"id"`
	SearchQueryID uuid.UUID `gorm:"column:search_query_id" json:"search_query_id"`
	NewsID        uuid.UUID `gorm:"column:news_id" json:"news_id"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"created_at"`
}

func (usr *UserSearchResult) BeforeCreate(_ *gorm.DB) error {
	usr.ID = uuid.New()
	usr.CreatedAt = time.Now()
	return nil
}

func (UserSearchResult) TableName() string {
	return "user_search_results"
}
