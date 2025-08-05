package example

import "app/src/model"

type PaginatedNewsResponse struct {
	Code         int                       `json:"code"`
	Status       string                    `json:"status"`
	Message      string                    `json:"message"`
	Results      []model.TemporaryNewsData `json:"results"`
	Page         int                       `json:"page"`
	Limit        int                       `json:"limit"`
	TotalPages   int64                     `json:"total_pages"`
	TotalResults int64                     `json:"total_results"`
}
