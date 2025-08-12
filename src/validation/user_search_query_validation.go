package validation

// CreateUserSearchQueryRequest represents the request body for creating a new search query
type CreateUserSearchQueryRequest struct {
	Name             string `json:"name" validate:"required" example:"search name"`
	Keyword          string `json:"keyword" validate:"required" example:"berita"`
	Languages        string `json:"languages" example:"indonesia"`
	Categories       string `json:"categories" example:"hiburan"`
	Sources          string `json:"sources" example:"https://www.antaranews.com,https://www.cnnindonesia.com"`
	PublishLocations string `json:"publish_locations" example:"jakarta"`
	MediaIDs         []int  `json:"media_ids" validate:"omitempty,dive,number" example:"[1,2,3]"`
	UserID           string `json:"user_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	TypeAtributes    string `json:"type_attributes" example:"{\"key\":\"value\"}"`
}
