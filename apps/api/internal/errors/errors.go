package errors

import (
	"encoding/json"
	"net/http"
)

// AppError represents a structured, user-safe API error.
type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
	Fields     map[string]string
	Details    map[string]any
	Cause      error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Message + " (" + e.Cause.Error() + ")"
	}
	return e.Code + ": " + e.Message
}

func BadRequest(message string) *AppError {
	return &AppError{HTTPStatus: http.StatusBadRequest, Code: "BAD_REQUEST", Message: message}
}

func Validation(message string, fields map[string]string) *AppError {
	return &AppError{HTTPStatus: http.StatusUnprocessableEntity, Code: "VALIDATION_ERROR", Message: message, Fields: fields}
}

func Unauthorized(message string) *AppError {
	return &AppError{HTTPStatus: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: message}
}

func Forbidden(message string) *AppError {
	return &AppError{HTTPStatus: http.StatusForbidden, Code: "FORBIDDEN", Message: message}
}

func NotFound(message string) *AppError {
	return &AppError{HTTPStatus: http.StatusNotFound, Code: "NOT_FOUND", Message: message}
}

func Conflict(code, message string, details map[string]any) *AppError {
	return &AppError{HTTPStatus: http.StatusConflict, Code: code, Message: message, Details: details}
}

func Internal(cause error) *AppError {
	return &AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "INTERNAL_ERROR",
		Message:    "An unexpected error occurred. Please retry with the request ID if the issue persists.",
		Cause:      cause,
	}
}

// Meta is included on every API envelope.
type Meta struct {
	RequestID string `json:"requestId"`
	Page      *int   `json:"page,omitempty"`
	PageSize  *int   `json:"pageSize,omitempty"`
	Total     *int   `json:"total,omitempty"`
	HasMore   *bool  `json:"hasMore,omitempty"`
	Cached    *bool  `json:"cached,omitempty"`
}

// WriteJSON writes a successful response envelope.
func WriteJSON(w http.ResponseWriter, status int, data any, meta Meta) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": data,
		"meta": meta,
	})
}

// WriteError writes a user-safe error envelope (never leaking SQL or stack traces).
func WriteError(w http.ResponseWriter, err *AppError, requestID string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(err.HTTPStatus)
	body := map[string]any{
		"code":    err.Code,
		"message": err.Message,
	}
	if len(err.Fields) > 0 {
		body["fields"] = err.Fields
	}
	if len(err.Details) > 0 {
		body["details"] = err.Details
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": body,
		"meta":  Meta{RequestID: requestID},
	})
}
