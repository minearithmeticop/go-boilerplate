package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "microservice/internal/core/errors"
)

// APISuccessResponse defines the structure for a standardized API success response.
type APISuccessResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// APIErrorResponse defines the structure for a standardized API error response.
// This matches the user's requested error format.
type APIErrorResponse struct {
	Status  int         `json:"status"`
	Error   string      `json:"error"` // e.g., "Bad Request", "Not Found"
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Send is the new standardized function for sending successful responses.
// 'data' is optional; if not provided, it defaults to an empty map.
func Send(c *gin.Context, httpStatus int, message string, data ...interface{}) {
	var responseData interface{}
	if len(data) > 0 {
		responseData = data[0]
	} else {
		responseData = gin.H{} // Default to an empty JSON object
	}

	c.JSON(httpStatus, APISuccessResponse{
		Status:  httpStatus,
		Message: message,
		Data:    responseData,
	})
}

// Success sends a successful response using the old Response struct
// DEPRECATED: Use Send for the new standardized success response.
// This function can be removed if no longer used, or kept for backward compatibility during transition.
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessWithMessage sends a successful response with a custom message structure
// DEPRECATED: Use Send for the new standardized success response.
// This function can be removed if no longer used, or kept for backward compatibility during transition.
func SuccessWithMessage(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, gin.H{
		"status":  status,
		"message": message,
		"data":    data,
	})
}

// Error sends a structured JSON error response using APIErrorResponse.
// The 'errorText' field in the response is derived from http.StatusText.
// The 'appErrorCode' (from apperrors.AppError.Code) is not part of the JSON response.
func Error(c *gin.Context, httpStatus int, message string, details interface{}, appErrorCode ...string) {
	// appErrorCode (e.g., apperrors.CodeNotFound) can be used for logging or metrics if needed.
	// log.Printf("Responding with error. HTTP Status: %d, Internal Code: %s, Message: %s", httpStatus, appErrorCode, message)

	errorPayload := APIErrorResponse{
		Status:  httpStatus,
		Error:   http.StatusText(httpStatus), // Use standard HTTP status text for "error" field
		Message: message,
	}
	if details != nil {
		errorPayload.Details = details
	}

	c.JSON(httpStatus, errorPayload)
	c.Abort() // Prevent further handlers from executing
}

// FromError converts an error to a standard APIErrorResponse
func FromError(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		// Use the Status, Message, and Details from AppError.
		// The appErr.Code (e.g., apperrors.CodeNotFound) is used internally by apperrors
		// but not directly included in the JSON response's primary fields.
		Error(c, appErr.Status, appErr.Message, appErr.Details, string(appErr.Code))
		return
	}

	// Fallback for generic errors not wrapped as AppError
	// Log the original error for debugging purposes
	// logger.Error(c, "Unhandled error", logger.Field{Key: "error", Value: err.Error()}) // Example using your logger
	Error(c, http.StatusInternalServerError, "An unexpected internal error occurred.", nil, string(apperrors.CodeInternalError))
}

// Response represents a standard API response for success cases
// This can be deprecated or removed if APISuccessResponse is used everywhere for success.
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
}
