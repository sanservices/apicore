// Package interceptor provides gRPC server interceptors equivalent to the
// Echo middlewares in the middleware package. Register them in this order:
// SetCustomHeaders, EnrichContext, RequestLogger (Unary and Stream variants).
package interceptor

import (
	"context"
	"time"

	"github.com/dchest/uniuri"
	logger "github.com/sanservices/apilogger/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// wrappedStream overrides the context of a grpc.ServerStream.
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context { return w.ctx }

// SetCustomHeadersUnary sets custom response headers (the request id). They are sent
// before calling the handler because headers cannot change once sent. The
// request id is only available here when EnrichContext has run before this
// interceptor; otherwise EnrichContext sets the header itself.
func SetCustomHeadersUnary(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	if id, ok := ctx.Value(logger.RequestIDKey).(string); ok && id != "" {
		_ = grpc.SetHeader(ctx, metadata.Pairs(logger.RequestIDKey, id))
	}
	return handler(ctx, req)
}

// SetCustomHeadersStream is the streaming variant of SetCustomHeadersUnary.
func SetCustomHeadersStream(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if id, ok := ss.Context().Value(logger.RequestIDKey).(string); ok && id != "" {
		_ = ss.SetHeader(metadata.Pairs(logger.RequestIDKey, id))
	}
	return handler(srv, ss)
}

// enrich reads request metadata and returns a context carrying the apilogger
// values, plus the request id.
func enrich(ctx context.Context) (context.Context, string) {
	md, _ := metadata.FromIncomingContext(ctx)
	first := func(k string) string {
		if v := md.Get(k); len(v) > 0 {
			return v[0]
		}
		return ""
	}

	id := first(logger.RequestIDKey)
	if id == "" {
		id = uniuri.New()
	}

	addr := first("x-real-ip")
	if addr == "" {
		if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
			addr = p.Addr.String()
		}
	}

	ctx = context.WithValue(ctx, logger.APIKEY, first(logger.APIKEY))
	ctx = context.WithValue(ctx, logger.RequestIDKey, id)
	ctx = context.WithValue(ctx, logger.RemoteAddrKey, addr)
	ctx = context.WithValue(ctx, logger.SessionIDKey, first(logger.SessionIDKey))
	ctx = context.WithValue(ctx, logger.StartTime, time.Now())
	return ctx, id
}

// EnrichContextUnary puts request id (generated if absent), api key, session id,
// remote address and start time into the context under apilogger keys, and
// sets the x-request-id response header.
func EnrichContextUnary(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	ctx, id := enrich(ctx)
	_ = grpc.SetHeader(ctx, metadata.Pairs(logger.RequestIDKey, id))
	return handler(ctx, req)
}

// EnrichContextStream is the streaming variant of EnrichContextUnary.
func EnrichContextStream(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	ctx, id := enrich(ss.Context())
	_ = ss.SetHeader(metadata.Pairs(logger.RequestIDKey, id))
	return handler(srv, &wrappedStream{ServerStream: ss, ctx: ctx})
}

func logCall(ctx context.Context, method string, err error) {
	code := status.Code(err) // codes.OK for nil
	logger.InfoWF(ctx, logger.LogCatReqPath, &logger.Fields{
		"status": code.String(),
		"code":   uint32(code),
		"method": method,
	})
}

// RequestLoggerUnary logs each call with its gRPC status code and full method.
func RequestLoggerUnary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	logCall(ctx, info.FullMethod, err)
	return resp, err
}

// RequestLoggerStream is the streaming variant of RequestLoggerUnary.
func RequestLoggerStream(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	err := handler(srv, ss)
	logCall(ss.Context(), info.FullMethod, err)
	return err
}
