package validator

import (
	"errors"
	"testing"

	"github.com/sanservices/apicore/v2/errs"
)

func asServiceError(t *testing.T, err error) errs.ServiceError {
	t.Helper()
	var sErr errs.ServiceError
	if !errors.As(err, &sErr) {
		t.Fatalf("expected errs.ServiceError, got %T: %v", err, err)
	}
	return sErr
}

func TestStructMergesMessagesForSameProperty(t *testing.T) {
	type child struct {
		Name string `json:"name" validate:"required"`
	}
	type req struct {
		Name  string `json:"name" validate:"required"`
		Child child  `json:"child"`
	}

	sErr := asServiceError(t, NewValidator().Struct(req{}))
	if sErr.Code != errs.CodeProps {
		t.Fatalf("code = %q, want %q", sErr.Code, errs.CodeProps)
	}
	if len(sErr.Properties) != 1 || sErr.Properties[0].Property != "name" {
		t.Fatalf("properties = %+v, want a single \"name\" property", sErr.Properties)
	}
	if got := len(sErr.Properties[0].Messages); got != 2 {
		t.Fatalf("messages = %v, want 2", sErr.Properties[0].Messages)
	}
}

func TestStructSingleError(t *testing.T) {
	type req struct {
		Name string `json:"name" validate:"required"`
	}

	sErr := asServiceError(t, NewValidator().Struct(req{}))
	if len(sErr.Properties) != 1 || len(sErr.Properties[0].Messages) != 1 {
		t.Fatalf("properties = %+v, want one property with one message", sErr.Properties)
	}
	if sErr.Properties[0].Messages[0] != "required, cannot be empty" {
		t.Fatalf("unexpected message %q", sErr.Properties[0].Messages[0])
	}
}
