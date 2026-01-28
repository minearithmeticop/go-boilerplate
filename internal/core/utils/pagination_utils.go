package utils

import (
	"math"

	coreDto "microservice/internal/core/dto"
)

const DefaultPageSize = 20

// CalculateOffset calculates the offset for database queries based on page and page size.
func CalculateOffset(page, pageSize int) int {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	return (page - 1) * pageSize
}

// CalculateTotalPages calculates the total number of pages.
func CalculateTotalPages(totalItems, pageSize int) int {
	if pageSize <= 0 {
		pageSize = DefaultPageSize // Should not happen if validated, but as a safeguard
	}
	if totalItems <= 0 {
		return 0
	}
	return int(math.Ceil(float64(totalItems) / float64(pageSize)))
}

// NewPaginatedResponse creates a new PaginatedResponse.
func NewPaginatedResponse(data interface{}, page, pageSize, totalItems int) *coreDto.PaginatedResponse {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(pageSize)))
	}

	return &coreDto.PaginatedResponse{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		TotalItems: totalItems,
	}
}

// StringPtr returns a pointer to a string value.
func StringPtr(s string) *string {
	return &s
}

// IntPtr returns a pointer to an int value.
func IntPtr(i int) *int {
	return &i
}
