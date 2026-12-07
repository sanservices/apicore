package middleware

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/sanservices/apicore/v2/internal/reqctx"
	logger "github.com/sanservices/apilogger/v2"
)

// SetCustomHeaders is a no-op kept for backwards compatibility.
//
// Deprecated: EnrichContext sets the X-Request-Id response header itself; remove this middleware.
func SetCustomHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return next
}

// EnrichContext enriches the context and sets context to request
func EnrichContext(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		r := c.Request()

		ctx, id := reqctx.Enrich(r.Context(), r.Header.Get, r.RemoteAddr)

		c.Response().Header().Set("X-Request-Id", id)

		c.SetRequest(r.WithContext(ctx)) // set context to request and request to echo context

		return next(c)
	}
}

// RequestLogger logs requests
func RequestLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		r := c.Request()

		// Call next handler
		err := next(c)
		errCode := http.StatusOK

		if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
			errCode = resp.Status
		}

		if httpErr, ok := errors.AsType[*echo.HTTPError](err); ok {
			errCode = httpErr.Code
		}

		logger.InfoWF(r.Context(), logger.LogCatReqPath, &logger.Fields{
			"status": errCode,
			"url":    r.URL,
			"method": r.Method,
		})

		return err
	}
}
