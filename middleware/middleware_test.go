package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	logger "github.com/sanservices/apilogger/v2"
)

func TestEnrichContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(logger.RequestIDKey, "rid-1")
	req.Header.Set(logger.APIKEY, "k")
	req.Header.Set(logger.SessionIDKey, "s")
	req.Header.Set("x-real-ip", "1.2.3.4")
	rec := httptest.NewRecorder()
	c := echo.New().NewContext(req, rec)

	err := EnrichContext(func(c *echo.Context) error {
		ctx := c.Request().Context()
		for k, want := range map[string]string{
			logger.RequestIDKey: "rid-1", logger.APIKEY: "k",
			logger.SessionIDKey: "s", logger.RemoteAddrKey: "1.2.3.4",
		} {
			if got, _ := ctx.Value(k).(string); got != want {
				t.Errorf("%s = %q, want %q", k, got, want)
			}
		}
		return nil
	})(c)
	if err != nil {
		t.Fatal(err)
	}

	if got := rec.Header().Get("X-Request-Id"); got != "rid-1" {
		t.Errorf("X-Request-Id = %q, want rid-1", got)
	}
}

func TestEnrichContextGeneratesRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := echo.New().NewContext(req, rec)

	_ = EnrichContext(func(*echo.Context) error { return nil })(c)

	if rec.Header().Get("X-Request-Id") == "" {
		t.Error("expected generated X-Request-Id header")
	}
}

func TestSetCustomHeadersIsPassthrough(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := echo.New().NewContext(req, rec)

	called := false
	_ = SetCustomHeaders(func(*echo.Context) error { called = true; return nil })(c)

	if !called {
		t.Error("next handler not called")
	}
	if got := rec.Header().Get("X-Request-Id"); got != "" {
		t.Errorf("X-Request-Id = %q, want none", got)
	}
}
