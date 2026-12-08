package helper

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/sanservices/apicore/v2/errs"
)

// httpResponse standard json response
type successResponse struct {
	Data any `json:"data"`
}

// JSON response with error
type errorResponse struct {
	Errors []errs.ServiceError `json:"errors"`
}

// RespondError sends a json error response.
//
// An error that is (or wraps) an errs.ServiceError is sent as is. Any other error is sent as a
// generic ServiceError: input/malformed (with the error text) for 400, otherwise a generic
// internal error WITHOUT the error text, so log respErr before calling this.
func RespondError(c *echo.Context, httpStatusCode int, respErr error) error {
	response := errorResponse{
		Errors: []errs.ServiceError{toServiceError(httpStatusCode, respErr)},
	}

	return c.JSON(httpStatusCode, response)
}

// toServiceError converts any error into a ServiceError. Errors that already
// are (or wrap) a ServiceError are used as-is; others are mapped by HTTP status.
func toServiceError(httpStatusCode int, err error) errs.ServiceError {
	if err == nil {
		err = errors.New(http.StatusText(httpStatusCode))
	}

	var sErr errs.ServiceError
	if errors.As(err, &sErr) {
		return sErr
	}

	var sErrPtr *errs.ServiceError
	if errors.As(err, &sErrPtr) && sErrPtr != nil {
		return *sErrPtr
	}

	if httpStatusCode == http.StatusBadRequest {
		return errs.NewInputMalformedErr(err)
	}

	// The raw error (driver, SQL, upstream text...) must not reach the client: callers are
	// expected to log it before responding.
	return errs.New("internal service error", errs.CodeInternal)
}

// RespondOk sends a json success response
func RespondOk(c *echo.Context, data any) error {
	response := &successResponse{Data: data}

	return c.JSON(http.StatusOK, response)
}

// DecodeQueryParams decodes the query params into destination interface
//
// Deprecated: Use *echo.Context.Bind or echo.BindQueryParams instead.
func DecodeQueryParams(c *echo.Context, dst any) error {
	binder := &echo.DefaultBinder{}
	return binder.Bind(c, dst)
}

// DecodePathParams decodes the path params into destination interface
//
// Deprecated: Use *echo.Context.Bind or echo.BindPathValues instead.
func DecodePathParams(c *echo.Context, dst any) error {
	binder := &echo.DefaultBinder{}
	return binder.Bind(c, dst)
}

// DecodeBody decodes the request body into destination interface
//
// Deprecated: Use *echo.Context.Bind or echo.BindBody instead.
func DecodeBody(c *echo.Context, dst any) error {
	data := c.Request().Body
	decoder := json.NewDecoder(data)
	return decoder.Decode(dst)
}
