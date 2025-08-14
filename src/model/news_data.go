package model

import (
	"github.com/google/uuid"
	"time"
)

type TemporaryNewsData struct {
	ID             uuid.UUID `gorm:"primaryKey;not null" json:"id"`
	Title          string    `gorm:"column:title" json:"title"`
	TitleEnglish   string    `gorm:"column:title_english" json:"title_english,omitempty"`
	MainURL        string    `gorm:"column:main_url" json:"main_url"`
	URL            string    `gorm:"column:url" json:"url"`
	Summary        string    `gorm:"column:summary" json:"summary"`
	SummaryEnglish string    `gorm:"column:summary_english" json:"summary_english,omitempty"`
	Content        string    `gorm:"column:content" json:"content,omitempty"`
	ContentEnglish string    `gorm:"column:content_english" json:"content_english,omitempty"`
	ImageURL       string    `gorm:"column:image_url" json:"image_url"`
	PublishedAt    time.Time `gorm:"column:published_at" json:"published_at"`
	Source         string    `gorm:"column:source" json:"source"`
	ScrapedAt      time.Time `gorm:"column:scraped_at" json:"scraped_at"`
	Category       string    `gorm:"column:category" json:"category"`
	Journalist     string    `gorm:"column:journalist" json:"journalist"`
	Sentiment      string    `gorm:"column:sentiment" json:"sentiment"`
	SpokePerson    string    `gorm:"column:spoke_person" json:"spoke_person"`
	MediaID        int       `gorm:"column:media_id" json:"media_id"`
}

func (TemporaryNewsData) TableName() string {
	return "news_data"
}
