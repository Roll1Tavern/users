// Package services holds business logic and service-level errors.
//
// Services translate repository errors themselves: repositories.ErrNotFound becomes a
// NotFoundError that names the resource, and any other error is wrapped with context
// using fmt.Errorf("...: %w", err).
package services

import "fmt"

// NotFoundError reports that a domain resource does not exist.
// Its message is sent to the client.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

// ValidationError reports invalid input or a broken business rule.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
