package helper

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/sanservices/apicore/errs"
)

// httpResponse standard json response
type successResponse struct {
	Data any `json:"data"`
}

// JSON response with error
type errorResponse struct {
	Errors []errs.ServiceError `json:"errors"`
}

// RespondError sends a json error response
func RespondError(c *echo.Context, httpStatusCode int, respErr error) error {
	var response errorResponse
	var sErr errs.ServiceError
	var sErrPtr *errs.ServiceError
	switch {
	case errors.As(respErr, &sErr):
		response.Errors = append(response.Errors, sErr)
	case errors.As(respErr, &sErrPtr) && sErrPtr != nil:
		response.Errors = append(response.Errors, *sErrPtr)
	default:
		switch httpStatusCode {
		case http.StatusBadRequest:
			response.Errors = append(response.Errors, errs.NewInputMalformedErr(respErr))
		default:
			response.Errors = append(response.Errors, errs.NewInternalErr(respErr))
		}
	}

	return c.JSON(httpStatusCode, response)
}

// RespondOk sends a json success response
func RespondOk(c *echo.Context, data any) error {
	response := &successResponse{Data: data}

	return c.JSON(http.StatusOK, response)
}

// DecodeQueryParams decodes the query params into destination interface
func DecodeQueryParams(c *echo.Context, dst any) error {
	binder := &echo.DefaultBinder{}
	return binder.Bind(c, dst)
}

// DecodePathParams decodes the path params into destination interface
func DecodePathParams(c *echo.Context, dst any) error {
	binder := &echo.DefaultBinder{}
	return binder.Bind(c, dst)
}

// DecodeBody decodes the request body into destination interface
func DecodeBody(c *echo.Context, dst any) error {
	data := c.Request().Body
	decoder := json.NewDecoder(data)
	return decoder.Decode(dst)
}
