package helper

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/sanservices/apicore/v2/errs"
)

func TestToServiceError(t *testing.T) {
	notFound := errs.NewResourceNotFoundErr("user", "id", 1)
	ds := errs.NewDatastoreErr(errors.New("boom"))

	tests := []struct {
		name     string
		status   int
		err      error
		wantCode string
		wantMsg  string // checked only when non-empty
	}{
		{"value", http.StatusNotFound, notFound, errs.CodeNotFound, notFound.Message},
		{"pointer", http.StatusNotFound, &notFound, errs.CodeNotFound, notFound.Message},
		{"wrapped", http.StatusInternalServerError, fmt.Errorf("x: %w", ds), errs.CodeDatastore, ds.Message},
		{"plain 400", http.StatusBadRequest, errors.New("bad"), errs.CodeMalformed, ""},
		{"plain 500", http.StatusInternalServerError, errors.New("bad"), errs.CodeInternal, ""},
		{"nil 500", http.StatusInternalServerError, nil, errs.CodeInternal, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toServiceError(tt.status, tt.err)
			if got.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", got.Code, tt.wantCode)
			}
			if tt.wantMsg != "" && got.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMsg)
			}
		})
	}
}

func TestToServiceErrorDoesNotLeakRawErrors(t *testing.T) {
	raw := errors.New("ORA-00942: table SECRET_TABLE does not exist")

	got := toServiceError(http.StatusInternalServerError, raw)

	if strings.Contains(got.Message, "ORA-00942") || strings.Contains(got.Message, "SECRET_TABLE") {
		t.Errorf("message leaks the raw error: %q", got.Message)
	}
	if got.Code != errs.CodeInternal {
		t.Errorf("code = %q, want %q", got.Code, errs.CodeInternal)
	}
}
