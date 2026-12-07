package interceptor

import (
	"context"
	"testing"

	logger "github.com/sanservices/apilogger/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestEnrichContextUnary(t *testing.T) {
	md := metadata.Pairs(logger.RequestIDKey, "rid-1", logger.APIKEY, "k", logger.SessionIDKey, "s", "x-real-ip", "1.2.3.4")
	ctx := metadata.NewIncomingContext(context.Background(), md)

	_, err := EnrichContextUnary(ctx, nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (any, error) {
		for k, want := range map[string]string{
			logger.RequestIDKey: "rid-1", logger.APIKEY: "k",
			logger.SessionIDKey: "s", logger.RemoteAddrKey: "1.2.3.4",
		} {
			if got, _ := ctx.Value(k).(string); got != want {
				t.Errorf("%s = %q, want %q", k, got, want)
			}
		}
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEnrichContextGeneratesRequestID(t *testing.T) {
	_, _ = EnrichContextUnary(context.Background(), nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (any, error) {
		if id, _ := ctx.Value(logger.RequestIDKey).(string); id == "" {
			t.Error("expected generated request id")
		}
		return nil, nil
	})
}
