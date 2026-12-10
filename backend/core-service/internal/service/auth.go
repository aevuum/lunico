package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
)

type AdminRepository interface {
	GetByUsername(ctx context.Context, username string) (domain.Admin, error)
	Upsert(ctx context.Context, username, passwordHash string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(subject string) (string, time.Time, error)
}

type Token struct {
	AccessToken string
	ExpiresAt   time.Time
}

type AuthService struct {
	admins AdminRepository
	hasher PasswordHasher
	tokens TokenIssuer
	log    *slog.Logger
}

func NewAuthService(admins AdminRepository, hasher PasswordHasher, tokens TokenIssuer, log *slog.Logger) *AuthService {
	return &AuthService{admins: admins, hasher: hasher, tokens: tokens, log: log}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (Token, error) {
	username = strings.TrimSpace(username)
	verr := &domain.ValidationError{}
	if username == "" {
		verr.Add("username", "is required")
	}
	if password == "" {
		verr.Add("password", "is required")
	}
	if err := verr.Err(); err != nil {
		return Token{}, err
	}

	admin, err := s.admins.GetByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		s.log.WarnContext(ctx, "login failed: unknown user", "username", username)
		return Token{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return Token{}, err
	}
	if err := s.hasher.Compare(admin.PasswordHash, password); err != nil {
		s.log.WarnContext(ctx, "login failed: wrong password", "username", username)
		return Token{}, domain.ErrInvalidCredentials
	}

	token, expiresAt, err := s.tokens.Issue(admin.Username)
	if err != nil {
		return Token{}, err
	}
	s.log.InfoContext(ctx, "admin logged in", "username", admin.Username)
	return Token{AccessToken: token, ExpiresAt: expiresAt}, nil
}

func (s *AuthService) EnsureAdmin(ctx context.Context, username, password string) error {
	admin, err := s.admins.GetByUsername(ctx, username)
	switch {
	case err == nil:
		if s.hasher.Compare(admin.PasswordHash, password) == nil {
			return nil
		}
	case !errors.Is(err, domain.ErrNotFound):
		return err
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}
	if err := s.admins.Upsert(ctx, username, hash); err != nil {
		return err
	}
	s.log.InfoContext(ctx, "admin account provisioned", "username", username)
	return nil
}
