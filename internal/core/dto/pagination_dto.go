package dto

// PaginationRequest defines the common structure for pagination query parameters.
type PaginationRequest struct {
	Page     int `json:"Page" form:"page" validate:"omitempty,gt=0"`
	PageSize int `json:"PageSize" form:"pageSize" validate:"omitempty,gt=0"`
}

// GetPage returns the current page number, defaulting to 1 if not set or invalid.
func (p *PaginationRequest) GetPage() int {
	if p.Page <= 0 {
		return 1
	}
	return p.Page
}

// GetPageSize returns the page size, defaulting to a reasonable value (e.g., 10) if not set or invalid.
// Consider making the default configurable.
func (p *PaginationRequest) GetPageSize(defaultSize int) int {
	if p.PageSize <= 0 {
		if defaultSize <= 0 {
			return 10 // Fallback default
		}
		return defaultSize
	}
	return p.PageSize
}

// PaginatedResponse defines the structure for paginated API responses.
type PaginatedResponse struct {
	Data       interface{} `json:"Data"` // Can be any type of data slice
	Page       int         `json:"Page"`
	PageSize   int         `json:"PageSize"`
	TotalPages int         `json:"TotalPages"`
	TotalItems int         `json:"TotalItems"`
}
