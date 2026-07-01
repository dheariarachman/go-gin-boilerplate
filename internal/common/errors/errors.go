package errors

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Code    int
	Message string
	Details string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Details)
}

func NewAPIError(code int, message, details string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

func BadRequest(message, details string) *APIError {
	return NewAPIError(http.StatusBadRequest, message, details)
}

func Unauthorized(message, details string) *APIError {
	return NewAPIError(http.StatusUnauthorized, message, details)
}

func NotFound(message, details string) *APIError {
	return NewAPIError(http.StatusNotFound, message, details)
}

func Conflict(message, details string) *APIError {
	return NewAPIError(http.StatusConflict, message, details)
}

func InternalError(message, details string) *APIError {
	return NewAPIError(http.StatusInternalServerError, message, details)
}