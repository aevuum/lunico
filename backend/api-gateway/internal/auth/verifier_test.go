package auth_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aevuum/lunico/backend/api-gateway/internal/auth"
)

const secret = "verifier-secret-verifier-secret-1"

func sign(t *testing.T, method jwt.SigningMethod, key any, mutate func(*auth.Claims)) string {
	t.Helper()
	claims := auth.Claims{
		Role: auth.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "admin",
			Issuer:    auth.Issuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	if mutate != nil {
		mutate(&claims)
	}
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return token
}

func TestVerifier_AcceptsCoreIssuedToken(t *testing.T) {
	v := auth.NewVerifier(secret)

	claims, err := v.Verify(sign(t, jwt.SigningMethodHS256, []byte(secret), nil))

	require.NoError(t, err)
	assert.Equal(t, "admin", claims.Subject)
}

func TestVerifier_RejectsInvalidTokens(t *testing.T) {
	v := auth.NewVerifier(secret)
	tests := map[string]string{
		"wrong secret": sign(t, jwt.SigningMethodHS256, []byte("other-secret-other-secret-other-1"), nil),
		"alg none":     sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, nil),
		"expired": sign(t, jwt.SigningMethodHS256, []byte(secret), func(c *auth.Claims) {
			c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second))
		}),
		"wrong issuer":  sign(t, jwt.SigningMethodHS256, []byte(secret), func(c *auth.Claims) { c.Issuer = "attacker" }),
		"empty subject": sign(t, jwt.SigningMethodHS256, []byte(secret), func(c *auth.Claims) { c.Subject = "" }),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := v.Verify(token)
			require.ErrorIs(t, err, auth.ErrInvalidToken)
		})
	}
}
