package model

type PaginationInfo struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	TotalPages  int   `json:"total_pages"`
}

type Response[T any] struct {
	Message    string          `json:"message"`
	Data       T               `json:"data"`
	Pagination *PaginationInfo `json:"pagination,omitempty"`
}
