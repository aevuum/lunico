package auth_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/core-service/internal/auth"
)

const secret = "test-secret-test-secret-test-secret"

func TestTokenManager_IssueAndParse(t *testing.T) {
	m := auth.NewTokenManager(secret, time.Hour)

	token, expiresAt, err := m.Issue("admin")
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Hour), expiresAt, 2*time.Second)

	claims, err := m.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, "admin", claims.Subject)
	assert.Equal(t, auth.RoleAdmin, claims.Role)
	assert.Equal(t, auth.Issuer, claims.Issuer)
}

func TestTokenManager_RejectsInvalidTokens(t *testing.T) {
	m := auth.NewTokenManager(secret, time.Hour)
	sign := func(method jwt.SigningMethod, key any, claims auth.Claims) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		require.NoError(t, err)
		return token
	}
	valid := func() auth.Claims {
		return auth.Claims{
			Role: auth.RoleAdmin,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "admin",
				Issuer:    auth.Issuer,
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
	}

	expired := valid()
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	wrongIssuer := valid()
	wrongIssuer.Issuer = "someone-else"
	wrongRole := valid()
	wrongRole.Role = "guest"
	noExpiry := valid()
	noExpiry.ExpiresAt = nil

	tests := map[string]string{
		"garbage":      "not-a-jwt",
		"wrong secret": sign(jwt.SigningMethodHS256, []byte("another-secret-another-secret-123"), valid()),
		"alg none":     sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid()),
		"expired":      sign(jwt.SigningMethodHS256, []byte(secret), expired),
		"wrong issuer": sign(jwt.SigningMethodHS256, []byte(secret), wrongIssuer),
		"wrong role":   sign(jwt.SigningMethodHS256, []byte(secret), wrongRole),
		"no expiry":    sign(jwt.SigningMethodHS256, []byte(secret), noExpiry),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := m.Parse(token)
			require.ErrorIs(t, err, auth.ErrInvalidToken)
		})
	}
}
