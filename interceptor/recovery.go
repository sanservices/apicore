package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	logger "github.com/sanservices/apilogger/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// recoveryMessage is the only text a client sees after a panic: the panic value can carry
// internal detail, so it is logged (with the stack) and never sent.
const recoveryMessage = "internal server error"

// RecoveryUnary recovers from a panic in a unary handler, logs it with its stack trace and
// returns codes.Internal with a generic message. Put it after EnrichContextUnary in the chain so
// the panic is logged with the request id.
func RecoveryUnary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	return NewRecoveryUnary(codes.Internal)(ctx, req, info, handler)
}

// RecoveryStream is the streaming variant of RecoveryUnary.
func RecoveryStream(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return NewRecoveryStream(codes.Internal)(srv, ss, info, handler)
}

// NewRecoveryUnary is RecoveryUnary with a caller-chosen status code, for services whose API
// contract forbids codes.Internal (for example one that maps every failure to a 4xx).
func NewRecoveryUnary(code codes.Code) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logPanic(ctx, info.FullMethod, r)
				resp, err = nil, status.Error(code, recoveryMessage)
			}
		}()
		return handler(ctx, req)
	}
}

// NewRecoveryStream is RecoveryStream with a caller-chosen status code.
func NewRecoveryStream(code codes.Code) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logPanic(ss.Context(), info.FullMethod, r)
				err = status.Error(code, recoveryMessage)
			}
		}()
		return handler(srv, ss)
	}
}

func logPanic(ctx context.Context, method string, recovered any) {
	logger.ErrorWF(ctx, logger.LogCatUncategorized, &logger.Fields{
		"panic":  fmt.Sprint(recovered),
		"method": method,
		"stack":  string(debug.Stack()),
	})
}
