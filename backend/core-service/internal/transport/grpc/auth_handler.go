package grpctransport

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aevuum/lunico/backend/core-service/internal/service"
	authv1 "github.com/aevuum/lunico/proto/gen/go/auth/v1"
)

type AuthService interface {
	Login(ctx context.Context, username, password string) (service.Token, error)
}

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer
	svc AuthService
}

func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	token, err := h.svc.Login(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, toStatus(err)
	}
	return &authv1.LoginResponse{
		AccessToken: token.AccessToken,
		ExpiresAt:   timestamppb.New(token.ExpiresAt),
	}, nil
}
