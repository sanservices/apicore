package reqctx

import (
	"context"
	"strings"
	"testing"
	"time"

	logger "github.com/sanservices/apilogger/v2"
)

func getter(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func str(ctx context.Context, k string) string {
	s, _ := ctx.Value(k).(string)
	return s
}

func TestEnrichCopiesValues(t *testing.T) {
	ctx, id := Enrich(context.Background(), getter(map[string]string{
		logger.RequestIDKey: "rid", logger.APIKEY: "key", logger.SessionIDKey: "sess", RealIPHeader: "1.2.3.4",
	}), "9.9.9.9")

	if id != "rid" {
		t.Errorf("id = %q, want rid", id)
	}
	for k, want := range map[string]string{
		logger.RequestIDKey: "rid", logger.APIKEY: "key",
		logger.SessionIDKey: "sess", logger.RemoteAddrKey: "1.2.3.4",
	} {
		if got := str(ctx, k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if _, ok := ctx.Value(logger.StartTime).(time.Time); !ok {
		t.Error("StartTime not set")
	}
}

func TestEnrichGeneratesRequestID(t *testing.T) {
	ctx, id := Enrich(context.Background(), getter(nil), "")
	if id == "" || str(ctx, logger.RequestIDKey) != id {
		t.Errorf("expected generated id in ctx, got id=%q ctx=%q", id, str(ctx, logger.RequestIDKey))
	}
}

func TestEnrichPeerAddrFallback(t *testing.T) {
	ctx, _ := Enrich(context.Background(), getter(nil), "9.9.9.9")
	if got := str(ctx, logger.RemoteAddrKey); got != "9.9.9.9" {
		t.Errorf("addr = %q, want 9.9.9.9", got)
	}
}

func TestEnrichRejectsUnsafeRequestIDs(t *testing.T) {
	tooLong := strings.Repeat("a", MaxRequestIDLength+1)
	for name, bad := range map[string]string{
		"newline":    "abc\nINFO forged",
		"space":      "abc def",
		"quote":      `abc"def`,
		"too long":   tooLong,
		"non-ascii":  "idé",
		"semicolon":  "a;b",
		"whitespace": " ",
	} {
		t.Run(name, func(t *testing.T) {
			_, id := Enrich(context.Background(), getter(map[string]string{logger.RequestIDKey: bad}), "")
			if id == bad || !validRequestID(id) {
				t.Errorf("unsafe id %q was adopted (got %q)", bad, id)
			}
		})
	}
}

func TestEnrichAcceptsSafeRequestIDs(t *testing.T) {
	for _, ok := range []string{"rid", "ios-okhttp.4-3f1c2d9e-aaaa-bbbb", "a:b_c.d-e", strings.Repeat("a", MaxRequestIDLength)} {
		if _, id := Enrich(context.Background(), getter(map[string]string{logger.RequestIDKey: ok}), ""); id != ok {
			t.Errorf("safe id %q was replaced by %q", ok, id)
		}
	}
}

func TestEnrichIgnoresInvalidRealIP(t *testing.T) {
	for _, bad := range []string{"not-an-ip", "1.2.3.4\nforged", "1.2.3.4, 5.6.7.8", "<script>"} {
		ctx, _ := Enrich(context.Background(), getter(map[string]string{RealIPHeader: bad}), "9.9.9.9")
		if got := str(ctx, logger.RemoteAddrKey); got != "9.9.9.9" {
			t.Errorf("x-real-ip %q: addr = %q, want peer fallback", bad, got)
		}
	}
	ctx, _ := Enrich(context.Background(), getter(map[string]string{RealIPHeader: " 2001:db8::1 "}), "9.9.9.9")
	if got := str(ctx, logger.RemoteAddrKey); got != "2001:db8::1" {
		t.Errorf("valid IPv6 addr = %q", got)
	}
}
