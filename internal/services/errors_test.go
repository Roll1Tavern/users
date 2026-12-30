package services_test

import (
	"testing"

	"github.com/Roll1Tavern/users/internal/services"
)

func TestNotFoundMessageNamesTheResource(t *testing.T) {
	err := &services.NotFoundError{Resource: "user 'abc'"}

	if err.Error() != "user 'abc' not found" {
		t.Errorf("expected \"user 'abc' not found\", got %q", err.Error())
	}
}

func TestValidationMessageIsTheGivenMessage(t *testing.T) {
	err := &services.ValidationError{Message: "level must be between 0 and 9"}

	if err.Error() != "level must be between 0 and 9" {
		t.Errorf("unexpected message: %q", err.Error())
	}
}
