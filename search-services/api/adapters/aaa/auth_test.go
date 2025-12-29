package aaa_test

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"yadro.com/course/api/adapters/aaa"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		setupEnv      func()
		tokenTTL      time.Duration
		expectedError bool
		validate      func(*testing.T, aaa.AAA)
	}{
		{
			name: "successful creation",
			setupEnv: func() {
				_ = os.Setenv("ADMIN_USER", "admin")
				_ = os.Setenv("ADMIN_PASSWORD", "password123")
			},
			tokenTTL:      5 * time.Minute,
			expectedError: false,
			validate: func(t *testing.T, a aaa.AAA) {
				assert.NotNil(t, a)
			},
		},
		{
			name: "missing admin user",
			setupEnv: func() {
				_ = os.Unsetenv("ADMIN_USER")
				_ = os.Setenv("ADMIN_PASSWORD", "password123")
			},
			tokenTTL:      5 * time.Minute,
			expectedError: true,
		},
		{
			name: "missing admin password",
			setupEnv: func() {
				_ = os.Setenv("ADMIN_USER", "admin")
				_ = os.Unsetenv("ADMIN_PASSWORD")
			},
			tokenTTL:      5 * time.Minute,
			expectedError: true,
		},
		{
			name: "missing both",
			setupEnv: func() {
				_ = os.Unsetenv("ADMIN_USER")
				_ = os.Unsetenv("ADMIN_PASSWORD")
			},
			tokenTTL:      5 * time.Minute,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.setupEnv()

			a, err := aaa.New(tt.tokenTTL, nil)

			if tt.expectedError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, a)
				}
			}
		})
	}
}

func TestAAA_Login(t *testing.T) {
	t.Parallel()

	_ = os.Setenv("ADMIN_USER", "testuser")
	_ = os.Setenv("ADMIN_PASSWORD", "testpass")

	a, err := aaa.New(5*time.Minute, nil)
	require.NoError(t, err)

	tests := []struct {
		name          string
		username      string
		password      string
		expectedError bool
		validate      func(*testing.T, string)
	}{
		{
			name:          "successful login",
			username:      "testuser",
			password:      "testpass",
			expectedError: false,
			validate: func(t *testing.T, token string) {
				assert.NotEmpty(t, token)
				claims := &jwt.RegisteredClaims{}
				parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
					return []byte("something secret here"), nil
				})
				require.NoError(t, err)
				assert.True(t, parsedToken.Valid)
				assert.Equal(t, "superuser", claims.Subject)
			},
		},
		{
			name:          "invalid username",
			username:      "wronguser",
			password:      "testpass",
			expectedError: true,
		},
		{
			name:          "invalid password",
			username:      "testuser",
			password:      "wrongpass",
			expectedError: true,
		},
		{
			name:          "both invalid",
			username:      "wronguser",
			password:      "wrongpass",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			token, err := a.Login(tt.username, tt.password)

			if tt.expectedError {
				require.Error(t, err)
				assert.Empty(t, token)
				assert.Contains(t, err.Error(), "invalid credentials")
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, token)
				}
			}
		})
	}
}

func TestAAA_Verify(t *testing.T) {
	t.Parallel()

	_ = os.Setenv("ADMIN_USER", "testuser")
	_ = os.Setenv("ADMIN_PASSWORD", "testpass")

	a, err := aaa.New(5*time.Minute, nil)
	require.NoError(t, err)

	validToken, err := a.Login("testuser", "testpass")
	require.NoError(t, err)

	tests := []struct {
		name          string
		token         string
		expectedError bool
	}{
		{
			name:          "valid token",
			token:         validToken,
			expectedError: false,
		},
		{
			name:          "invalid token format",
			token:         "invalid.token.here",
			expectedError: true,
		},
		{
			name:          "empty token",
			token:         "",
			expectedError: true,
		},
		{
			name:          "token with wrong signature",
			token:         "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJzdXBlcnVzZXIiLCJpYXQiOjE2MTYyMzkwMjIsImV4cCI6MTYxNjI0MjYyMn0.wrongsignature",
			expectedError: true,
		},
		{
			name: "expired token",
			token: func() string {
				claims := jwt.RegisteredClaims{
					Subject:   "superuser",
					IssuedAt:  jwt.NewNumericDate(time.Now().Add(-10 * time.Minute)),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(-5 * time.Minute)),
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				tokenString, _ := token.SignedString([]byte("something secret here"))
				return tokenString
			}(),
			expectedError: true,
		},
		{
			name: "token with wrong subject",
			token: func() string {
				claims := jwt.RegisteredClaims{
					Subject:   "wrongsubject",
					IssuedAt:  jwt.NewNumericDate(time.Now()),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				tokenString, _ := token.SignedString([]byte("something secret here"))
				return tokenString
			}(),
			expectedError: true,
		},
		{
			name: "token with wrong signing method",
			token: func() string {
				claims := jwt.RegisteredClaims{
					Subject:   "superuser",
					IssuedAt:  jwt.NewNumericDate(time.Now()),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
				}
				token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
				tokenString, _ := token.SignedString([]byte("something secret here"))
				return tokenString
			}(),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := a.Verify(tt.token)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAAA_Login_Verify_Integration(t *testing.T) {
	_ = os.Setenv("ADMIN_USER", "admin")
	_ = os.Setenv("ADMIN_PASSWORD", "secret")
	defer func() {
		_ = os.Unsetenv("ADMIN_USER")
		_ = os.Unsetenv("ADMIN_PASSWORD")
	}()

	a, err := aaa.New(2*time.Minute, nil)
	require.NoError(t, err)

	token, err := a.Login("admin", "secret")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	err = a.Verify(token)
	assert.NoError(t, err)

	err = a.Verify(token)
	assert.NoError(t, err)
}
