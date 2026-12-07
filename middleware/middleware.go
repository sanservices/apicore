package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/dchest/uniuri"
	"github.com/labstack/echo/v5"
	logger "github.com/sanservices/apilogger/v2"
)

// SetCustomHeaders sets some custom headers. The headers are written before
// calling the next handler, because they cannot be changed once the response is
// committed. The request id is only available here when EnrichContext has run
// before this middleware; otherwise EnrichContext sets the X-Request-Id header itself.
func SetCustomHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if id, ok := c.Request().Context().Value(logger.RequestIDKey).(string); ok && id != "" {
			c.Response().Header().Set("X-Request-Id", id)
		}

		return next(c)
	}
}

// EnrichContext enriches the context and sets context to request
func EnrichContext(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		r := c.Request()

		id := r.Header.Get(logger.RequestIDKey)
		key := r.Header.Get(logger.APIKEY)
		session := r.Header.Get(logger.SessionIDKey)

		if id == "" {
			id = uniuri.New()
		}

		addr := r.Header.Get("x-real-ip")
		if addr == "" {
			if r.RemoteAddr != "" {
				addr = r.RemoteAddr
			}
		}

		ctx := r.Context()

		ctx = context.WithValue(ctx, logger.APIKEY, key)
		ctx = context.WithValue(ctx, logger.RequestIDKey, id)
		ctx = context.WithValue(ctx, logger.RemoteAddrKey, addr)
		ctx = context.WithValue(ctx, logger.SessionIDKey, session)
		ctx = context.WithValue(ctx, logger.StartTime, time.Now())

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
