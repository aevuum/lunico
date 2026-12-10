package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	"github.com/aevuum/lunico/backend/core-service/internal/service"
)

type authFixture struct {
	svc    *service.AuthService
	admins *adminRepoMock
	hasher *hasherMock
	tokens *tokenIssuerMock
}

func newAuthService(t *testing.T) authFixture {
	t.Helper()
	f := authFixture{admins: &adminRepoMock{}, hasher: &hasherMock{}, tokens: &tokenIssuerMock{}}
	f.svc = service.NewAuthService(f.admins, f.hasher, f.tokens, discardLogger())
	t.Cleanup(func() {
		f.admins.AssertExpectations(t)
		f.hasher.AssertExpectations(t)
		f.tokens.AssertExpectations(t)
	})
	return f
}

var storedAdmin = domain.Admin{ID: 1, Username: "admin", PasswordHash: "hash"}

func TestAuthService_Login_IssuesToken(t *testing.T) {
	f := newAuthService(t)
	expiresAt := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(storedAdmin, nil).Once()
	f.hasher.On("Compare", "hash", "secret-password").Return(nil).Once()
	f.tokens.On("Issue", "admin").Return("jwt-token", expiresAt, nil).Once()

	token, err := f.svc.Login(context.Background(), "  admin ", "secret-password")

	require.NoError(t, err)
	assert.Equal(t, service.Token{AccessToken: "jwt-token", ExpiresAt: expiresAt}, token)
}

func TestAuthService_Login_UnknownUser(t *testing.T) {
	f := newAuthService(t)
	f.admins.On("GetByUsername", mock.Anything, "ghost").Return(domain.Admin{}, domain.ErrNotFound).Once()

	_, err := f.svc.Login(context.Background(), "ghost", "whatever")

	require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	f.tokens.AssertNotCalled(t, "Issue", mock.Anything)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	f := newAuthService(t)
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(storedAdmin, nil).Once()
	f.hasher.On("Compare", "hash", "wrong").Return(errors.New("mismatch")).Once()

	_, err := f.svc.Login(context.Background(), "admin", "wrong")

	require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	f.tokens.AssertNotCalled(t, "Issue", mock.Anything)
}

func TestAuthService_Login_RequiresCredentials(t *testing.T) {
	f := newAuthService(t)

	_, err := f.svc.Login(context.Background(), " ", "")

	requireFieldError(t, err, "username")
	requireFieldError(t, err, "password")
}

func TestAuthService_Login_PropagatesRepositoryError(t *testing.T) {
	f := newAuthService(t)
	dbErr := errors.New("db down")
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(domain.Admin{}, dbErr).Once()

	_, err := f.svc.Login(context.Background(), "admin", "secret")

	require.ErrorIs(t, err, dbErr)
	assert.NotErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestAuthService_EnsureAdmin_KeepsMatchingPassword(t *testing.T) {
	f := newAuthService(t)
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(storedAdmin, nil).Once()
	f.hasher.On("Compare", "hash", "secret").Return(nil).Once()

	require.NoError(t, f.svc.EnsureAdmin(context.Background(), "admin", "secret"))
	f.admins.AssertNotCalled(t, "Upsert", mock.Anything, mock.Anything, mock.Anything)
}

func TestAuthService_EnsureAdmin_RotatesChangedPassword(t *testing.T) {
	f := newAuthService(t)
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(storedAdmin, nil).Once()
	f.hasher.On("Compare", "hash", "new-secret").Return(errors.New("mismatch")).Once()
	f.hasher.On("Hash", "new-secret").Return("new-hash", nil).Once()
	f.admins.On("Upsert", mock.Anything, "admin", "new-hash").Return(nil).Once()

	require.NoError(t, f.svc.EnsureAdmin(context.Background(), "admin", "new-secret"))
}

func TestAuthService_EnsureAdmin_CreatesMissingAdmin(t *testing.T) {
	f := newAuthService(t)
	f.admins.On("GetByUsername", mock.Anything, "admin").Return(domain.Admin{}, domain.ErrNotFound).Once()
	f.hasher.On("Hash", "secret").Return("hash", nil).Once()
	f.admins.On("Upsert", mock.Anything, "admin", "hash").Return(nil).Once()

	require.NoError(t, f.svc.EnsureAdmin(context.Background(), "admin", "secret"))
}
