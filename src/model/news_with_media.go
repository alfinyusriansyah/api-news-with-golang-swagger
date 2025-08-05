package model

type NewsWithMedia struct {
	TemporaryNewsData
	Media *MediaList `json:"media"` // di-preload dari media_id
}
