package middleware

import (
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

		// Write the final id back to the request header as well: the client may have sent none (or
		// an invalid one), and anything that forwards the request headers (a gRPC gateway, a
		// reverse proxy) must carry the same id as the logs and the response header.
		r.Header.Set("X-Request-Id", id)
		c.Response().Header().Set("X-Request-Id", id)

		c.SetRequest(r.WithContext(ctx)) // set context to request and request to echo context

		return next(c)
	}
}

// RequestLogger logs requests with the status the client will receive and, when the handler
// returned an error, its text. A returned error is only turned into a response by Echo's error
// handler after the middleware chain unwinds, so the status is resolved with
// echo.ResolveResponseStatus instead of read from the (still uncommitted) response.
func RequestLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		r := c.Request()

		// Call next handler
		err := next(c)

		_, status := echo.ResolveResponseStatus(c.Response(), err)

		fields := logger.Fields{
			"status": status,
			"url":    r.URL,
			"method": r.Method,
		}
		if err != nil {
			fields["error"] = err.Error()
		}
		logger.InfoWF(r.Context(), logger.LogCatReqPath, &fields)

		return err
	}
}
