// Package api renders HTTP errors as RFC 9457 Problem Details.
//
// Each layer has its own error and converts into the one above:
// repository error -> service error -> APIError. Internal causes are logged, never sent to the client.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/users/internal/services"
)

const problemContentType = "application/problem+json"

// APIError is an error mapped to an HTTP status code and Problem Details body.
// The detail of a 500 is never sent to the client.
type APIError struct {
	Status int
	Detail string
}

func (e APIError) Error() string {
	return e.Detail
}

type problemDetails struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// WriteError writes err as application/problem+json and aborts the request.
//
// An APIError (or an error wrapping one) is written as is. Any other error is
// treated as a service error: NotFoundError becomes 404, ValidationError 400,
// and anything else a 500 whose cause is logged but never sent to the client.
func WriteError(c *gin.Context, err error) {
	var apiErr APIError
	if !errors.As(err, &apiErr) {
		apiErr = fromServiceError(err)
	}

	detail := apiErr.Detail
	if apiErr.Status == http.StatusInternalServerError {
		detail = "An unexpected error occurred"
	}

	title := http.StatusText(apiErr.Status)
	if title == "" {
		title = "Unknown Error"
	}

	body, marshalErr := json.Marshal(problemDetails{
		Type:   "about:blank",
		Title:  title,
		Status: apiErr.Status,
		Detail: detail,
	})
	if marshalErr != nil {
		slog.Error("failed to encode problem details", "error", marshalErr)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	c.Abort()
	c.Data(apiErr.Status, problemContentType, body)
}

func fromServiceError(err error) APIError {
	var notFoundErr *services.NotFoundError
	if errors.As(err, &notFoundErr) {
		return APIError{Status: http.StatusNotFound, Detail: notFoundErr.Error()}
	}

	var validationErr *services.ValidationError
	if errors.As(err, &validationErr) {
		return APIError{Status: http.StatusBadRequest, Detail: validationErr.Error()}
	}

	slog.Error("internal error", "error", err)
	return APIError{Status: http.StatusInternalServerError}
}

// NoRoute answers requests to unknown paths with a 404 Problem Details response.
func NoRoute(c *gin.Context) {
	WriteError(c, APIError{
		Status: http.StatusNotFound,
		Detail: fmt.Sprintf("route '%s' not found", c.Request.URL.Path),
	})
}

// NoMethod answers requests with an unsupported method with a 405 Problem Details response.
func NoMethod(c *gin.Context) {
	WriteError(c, APIError{
		Status: http.StatusMethodNotAllowed,
		Detail: fmt.Sprintf("method %s not allowed on '%s'", c.Request.Method, c.Request.URL.Path),
	})
}

// Recovery turns a panic into a 500 Problem Details response and logs it with its stack trace.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		slog.Error("panic recovered",
			"error", recovered,
			"path", c.Request.URL.Path,
			"stack", string(debug.Stack()),
		)
		WriteError(c, APIError{Status: http.StatusInternalServerError})
	})
}
