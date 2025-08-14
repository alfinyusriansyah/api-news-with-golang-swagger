package model

type NewsWithMedia struct {
	TemporaryNewsData
	Media        *MediaList               `json:"media"` // di-preload dari media_id
	Interactions []SocialMediaInteraction `json:"interactions" gorm:"-"`
}
