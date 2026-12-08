package interceptor

import (
	"context"
	"strings"
	"testing"

	logger "github.com/sanservices/apilogger/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func init() { logger.New() }

func TestRecoveryUnaryHidesThePanicValue(t *testing.T) {
	_, err := RecoveryUnary(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/x.Y/Z"},
		func(context.Context, any) (any, error) { panic("ORA-00942 SECRET") })

	st, _ := status.FromError(err)
	if st.Code() != codes.Internal {
		t.Errorf("code = %v, want Internal", st.Code())
	}
	if strings.Contains(st.Message(), "ORA-00942") || strings.Contains(st.Message(), "SECRET") {
		t.Errorf("message leaks the panic: %q", st.Message())
	}
}

func TestNewRecoveryUnaryUsesTheGivenCode(t *testing.T) {
	_, err := NewRecoveryUnary(codes.FailedPrecondition)(context.Background(), nil, &grpc.UnaryServerInfo{},
		func(context.Context, any) (any, error) { panic("boom") })
	if got := status.Code(err); got != codes.FailedPrecondition {
		t.Errorf("code = %v, want FailedPrecondition", got)
	}
}

func TestRecoveryUnaryPassesThroughWithoutPanic(t *testing.T) {
	resp, err := RecoveryUnary(context.Background(), nil, &grpc.UnaryServerInfo{},
		func(context.Context, any) (any, error) { return "ok", nil })
	if err != nil || resp != "ok" {
		t.Errorf("resp, err = %v, %v", resp, err)
	}
}

type fakeStream struct{ grpc.ServerStream }

func (fakeStream) Context() context.Context { return context.Background() }

func TestRecoveryStream(t *testing.T) {
	err := RecoveryStream(nil, fakeStream{}, &grpc.StreamServerInfo{FullMethod: "/x.Y/S"},
		func(any, grpc.ServerStream) error { panic("boom") })
	if got := status.Code(err); got != codes.Internal {
		t.Errorf("code = %v, want Internal", got)
	}
}
