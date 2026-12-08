package errs

import (
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCStatus implements the interface grpc's status.FromError looks for, so a ServiceError
// returned from a gRPC handler reaches the client with a meaningful code instead of codes.Unknown.
//
// The code is derived from ServiceError.Code: input/* is InvalidArgument, resource/not_found is
// NotFound, functionality/not_implemented is Unimplemented and everything else is Internal. A
// property-errors ServiceError also carries an errdetails.BadRequest with one field violation per
// message. Services that must avoid some codes should map the error themselves.
func (e ServiceError) GRPCStatus() *status.Status {
	st := status.New(grpcCode(e.Code), e.Message)

	if len(e.Properties) == 0 {
		return st
	}
	br := &errdetails.BadRequest{}
	for _, p := range e.Properties {
		for _, m := range p.Messages {
			br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{
				Field:       p.Property,
				Description: m,
			})
		}
	}
	if withDetails, err := st.WithDetails(br); err == nil {
		return withDetails
	}
	return st
}

func grpcCode(code string) codes.Code {
	switch code {
	case CodeProps, CodeMalformed, CodeNoIdentifier, CodeInputEmpty, CodeOneIdentifier:
		return codes.InvalidArgument
	case CodeNotFound:
		return codes.NotFound
	case CodeNotImpl:
		return codes.Unimplemented
	default:
		return codes.Internal
	}
}
