package errs

import (
	"errors"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInternalAndDatastoreErrorsDoNotLeakTheCause(t *testing.T) {
	cause := errors.New("ORA-00942: table SECRET does not exist")
	for name, e := range map[string]ServiceError{
		"internal":  NewInternalErr(cause),
		"datastore": NewDatastoreErr(cause),
	} {
		if strings.Contains(e.Message, "ORA-00942") || strings.Contains(e.Message, "SECRET") {
			t.Errorf("%s message leaks the cause: %q", name, e.Message)
		}
	}
	if NewInternalErr(cause).Code != CodeInternal || NewDatastoreErr(cause).Code != CodeDatastore {
		t.Error("codes changed")
	}
}

func TestGRPCStatusCodes(t *testing.T) {
	tests := map[string]struct {
		err  error
		want codes.Code
	}{
		"malformed":   {NewInputMalformedErr(errors.New("x")), codes.InvalidArgument},
		"empty input": {NewInputEmptyErr(), codes.InvalidArgument},
		"not found":   {NewResourceNotFoundErr("user", "id", 1), codes.NotFound},
		"not impl":    {NewNotImplementedErr(), codes.Unimplemented},
		"datastore":   {NewDatastoreErr(errors.New("x")), codes.Internal},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := status.Code(tt.err); got != tt.want {
				t.Errorf("status.Code = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGRPCStatusCarriesFieldViolations(t *testing.T) {
	var err error = ServiceError{
		Message: MsgProps, Code: CodeProps,
		Properties: []PropertyError{{Property: "email", Messages: []string{"required", "invalid"}}, {Property: "age", Messages: []string{"too low"}}},
	}

	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.InvalidArgument {
		t.Fatalf("FromError = %v, %v", st, ok)
	}
	var violations []*errdetails.BadRequest_FieldViolation
	for _, d := range st.Details() {
		if br, ok := d.(*errdetails.BadRequest); ok {
			violations = br.FieldViolations
		}
	}
	if len(violations) != 3 || violations[0].Field != "email" || violations[2].Field != "age" {
		t.Errorf("violations = %v", violations)
	}
}
