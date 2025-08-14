package model

import (
	"github.com/google/uuid"
	"time"
)

type SocialMediaInteraction struct {
	InteractionsID      uuid.UUID `gorm:"primaryKey;not null" json:"interactions_id"`
	UserSearchResultsID uuid.UUID `gorm:"column:user_search_results_id" json:"user_search_results_id"`
	Total               int       `json:"total"`
	Facebook            int       `json:"facebook"`
	Pinterest           int       `json:"pinterest"`
	Reddit              int       `json:"reddit"`
	Tumblr              int       `json:"tumblr"`
	Vk                  int       `json:"vk"`
	CreatedAt           time.Time `gorm:"column:created_at" json:"created_at"`
}

func (SocialMediaInteraction) TableName() string {
	return "social_media_interactions"
}
