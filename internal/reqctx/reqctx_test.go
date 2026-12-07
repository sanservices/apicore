package reqctx

import (
	"context"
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
