package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

// captureLog runs fn with apilogger writing to a temp file and returns what it logged.
func captureLog(t *testing.T, fn func()) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = f
	logger.New() // binds the default logger's output to the file
	defer func() { os.Stdout = orig }()

	fn()

	out, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestRequestLoggerStatus(t *testing.T) {
	tests := []struct {
		name       string
		handler    echo.HandlerFunc
		wantStatus string
		wantError  string // substring expected in the log, "" for none
	}{
		{"ok", func(c *echo.Context) error { return c.String(http.StatusOK, "ok") }, "200", ""},
		{"committed 404", func(c *echo.Context) error { return c.String(http.StatusNotFound, "no") }, "404", ""},
		{"plain error is a 500", func(*echo.Context) error { return errors.New("db down") }, "500", "db down"},
		{"http error keeps its code", func(*echo.Context) error { return echo.NewHTTPError(http.StatusTeapot, "tea") }, "418", "tea"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/x", nil), httptest.NewRecorder())

			var gotErr error
			out := captureLog(t, func() { gotErr = RequestLogger(tt.handler)(c) })

			if !strings.Contains(out, `status="`+tt.wantStatus+`"`) {
				t.Errorf("log %q does not contain status=%q", out, tt.wantStatus)
			}
			if tt.wantError == "" && strings.Contains(out, "error=") {
				t.Errorf("log %q has an error field, want none", out)
			}
			if tt.wantError != "" && !strings.Contains(out, tt.wantError) {
				t.Errorf("log %q does not contain %q", out, tt.wantError)
			}
			if (tt.wantError != "") != (gotErr != nil) {
				t.Errorf("returned error = %v", gotErr)
			}
		})
	}
}

func TestEnrichContextWritesTheFinalIDBackToTheRequest(t *testing.T) {
	for name, sent := range map[string]string{"none": "", "invalid": "bad id\nx", "valid": "rid-9"} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if sent != "" {
				req.Header.Set(logger.RequestIDKey, sent)
			}
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)

			var seen string
			_ = EnrichContext(func(c *echo.Context) error {
				seen = c.Request().Header.Get("X-Request-Id")
				return nil
			})(c)

			if seen == "" || seen != rec.Header().Get("X-Request-Id") {
				t.Errorf("request header %q does not match response header %q", seen, rec.Header().Get("X-Request-Id"))
			}
			if sent == "rid-9" && seen != "rid-9" {
				t.Errorf("valid client id replaced: %q", seen)
			}
			if name == "invalid" && seen == sent {
				t.Error("invalid client id was forwarded")
			}
		})
	}
}
