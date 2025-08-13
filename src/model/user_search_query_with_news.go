package model

type UserSearchQueryWithNews struct {
	UserSearchQuery
	News *TemporaryNewsData `json:"news"` // di-preload dari news
}
