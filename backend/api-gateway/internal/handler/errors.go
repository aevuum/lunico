package handler

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type APIError struct {
	Status  int               `json:"-"`
	Message string            `json:"error"`
	Fields  map[string]string `json:"fields,omitempty"`
	cause   error
}

func (e *APIError) Error() string {
	return e.Message
}

func (e *APIError) Unwrap() error {
	return e.cause
}

func badRequest(message string) *APIError {
	return &APIError{Status: fiber.StatusBadRequest, Message: message}
}

func fieldError(field, message string) *APIError {
	return &APIError{
		Status:  fiber.StatusBadRequest,
		Message: "validation failed",
		Fields:  map[string]string{field: message},
	}
}

func fromGRPC(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.InvalidArgument:
		apiErr := &APIError{Status: fiber.StatusBadRequest, Message: "validation failed", Fields: map[string]string{}}
		for _, detail := range st.Details() {
			if br, ok := detail.(*errdetails.BadRequest); ok {
				for _, v := range br.GetFieldViolations() {
					apiErr.Fields[v.GetField()] = v.GetDescription()
				}
			}
		}
		if len(apiErr.Fields) == 0 {
			apiErr.Message, apiErr.Fields = st.Message(), nil
		}
		return apiErr
	case codes.NotFound:
		return &APIError{Status: fiber.StatusNotFound, Message: "not found"}
	case codes.AlreadyExists, codes.FailedPrecondition, codes.Aborted:
		return &APIError{Status: fiber.StatusConflict, Message: st.Message()}
	case codes.Unauthenticated:
		return &APIError{Status: fiber.StatusUnauthorized, Message: st.Message()}
	case codes.PermissionDenied:
		return &APIError{Status: fiber.StatusForbidden, Message: "forbidden"}
	case codes.DeadlineExceeded, codes.Canceled:
		return &APIError{Status: fiber.StatusGatewayTimeout, Message: "upstream timeout", cause: err}
	case codes.Unavailable:
		return &APIError{Status: fiber.StatusServiceUnavailable, Message: "service temporarily unavailable", cause: err}
	default:
		return &APIError{Status: fiber.StatusInternalServerError, Message: "internal server error", cause: err}
	}
}

func ErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var (
			apiErr   *APIError
			fiberErr *fiber.Error
		)
		switch {
		case errors.As(err, &apiErr):
		case errors.As(err, &fiberErr):
			apiErr = &APIError{Status: fiberErr.Code, Message: fiberErr.Message}
		default:
			apiErr = &APIError{Status: fiber.StatusInternalServerError, Message: "internal server error", cause: err}
		}
		if apiErr.Status >= fiber.StatusInternalServerError && apiErr.cause != nil {
			log.ErrorContext(c.Context(), "request failed", "path", c.Path(), "error", apiErr.cause)
		}
		return c.Status(apiErr.Status).JSON(apiErr)
	}
}
