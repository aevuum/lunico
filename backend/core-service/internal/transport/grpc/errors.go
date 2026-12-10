package grpctransport

import (
	"context"
	"errors"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

func toStatus(err error) error {
	var verr *domain.ValidationError
	switch {
	case errors.As(err, &verr):
		return validationStatus(verr)
	case errors.Is(err, domain.ErrUnknownCategory):
		v := &domain.ValidationError{}
		v.Add("category_id", err.Error())
		return validationStatus(v)
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrCategoryNotEmpty), errors.Is(err, domain.ErrInvalidStatusTransition):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func validationStatus(verr *domain.ValidationError) error {
	st := status.New(codes.InvalidArgument, verr.Error())
	details := &errdetails.BadRequest{}
	for _, f := range verr.Fields {
		details.FieldViolations = append(details.FieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       f.Field,
			Description: f.Message,
		})
	}
	withDetails, err := st.WithDetails(details)
	if err != nil {
		return st.Err()
	}
	return withDetails.Err()
}

func requiredField(field string) error {
	v := &domain.ValidationError{}
	v.Add(field, "is required")
	return validationStatus(v)
}
