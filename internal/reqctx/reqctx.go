// Package reqctx holds the request-context enrichment shared by the Echo
// middleware and the gRPC interceptors.
package reqctx

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	logger "github.com/sanservices/apilogger/v2"
)

// RealIPHeader is the header/metadata key holding the client IP set by a proxy.
const RealIPHeader = "x-real-ip"

// Enrich stores the apilogger request values in ctx and returns the new context
// together with the request id (generated if absent). get looks up a
// header/metadata key, returning "" if absent; peerAddr is the transport's
// remote address, used when RealIPHeader is absent.
func Enrich(ctx context.Context, get func(key string) string, peerAddr string) (context.Context, string) {
	id := get(logger.RequestIDKey)
	if id == "" {
		id = uniuri.New()
	}

	addr := get(RealIPHeader)
	if addr == "" {
		addr = peerAddr
	}

	ctx = context.WithValue(ctx, logger.APIKEY, get(logger.APIKEY))
	ctx = context.WithValue(ctx, logger.RequestIDKey, id)
	ctx = context.WithValue(ctx, logger.RemoteAddrKey, addr)
	ctx = context.WithValue(ctx, logger.SessionIDKey, get(logger.SessionIDKey))
	ctx = context.WithValue(ctx, logger.StartTime, time.Now())

	return ctx, id
}
