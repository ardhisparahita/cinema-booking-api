package jwt_test

import (
	"strings"
	"testing"
	"time"

	appjwt "github.com/ardhisparahita/cinema-booking-api/pkg/jwt"
	golangjwt "github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "test-secret-at-least-32-characters-long"
	testIssuer = "cinema-booking-api"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	m := appjwt.NewManager(testSecret, testIssuer)

	token, err := m.GenerateAccessToken(42, "admin", time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Role != "admin" {
		t.Errorf("Role = %q, want admin", claims.Role)
	}
	if claims.Issuer != testIssuer {
		t.Errorf("Issuer = %q, want %q", claims.Issuer, testIssuer)
	}
	if claims.Subject != "access_token" {
		t.Errorf("Subject = %q, want access_token", claims.Subject)
	}
}

func TestParseAccessToken_Invalid(t *testing.T) {
	m := appjwt.NewManager(testSecret, testIssuer)

	valid, err := m.GenerateAccessToken(1, "user", time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	expired, err := m.GenerateAccessToken(1, "user", -time.Minute)
	if err != nil {
		t.Fatalf("generate expired token: %v", err)
	}

	otherSecret, err := appjwt.NewManager("another-secret-another-secret-123456", testIssuer).
		GenerateAccessToken(1, "user", time.Minute)
	if err != nil {
		t.Fatalf("generate token with other secret: %v", err)
	}

	otherIssuer, err := appjwt.NewManager(testSecret, "someone-else").
		GenerateAccessToken(1, "user", time.Minute)
	if err != nil {
		t.Fatalf("generate token with other issuer: %v", err)
	}

	wrongMethod, err := golangjwt.NewWithClaims(
		golangjwt.SigningMethodHS512,
		appjwt.Claims{
			UserID: 1,
			Role:   "user",
			RegisteredClaims: golangjwt.RegisteredClaims{
				Issuer:    testIssuer,
				Subject:   "access_token",
				ExpiresAt: golangjwt.NewNumericDate(time.Now().Add(time.Minute)),
			},
		},
	).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("generate HS512 token: %v", err)
	}

	wrongSubject, err := golangjwt.NewWithClaims(
		golangjwt.SigningMethodHS256,
		appjwt.Claims{
			UserID: 1,
			Role:   "user",
			RegisteredClaims: golangjwt.RegisteredClaims{
				Issuer:    testIssuer,
				Subject:   "refresh_token",
				ExpiresAt: golangjwt.NewNumericDate(time.Now().Add(time.Minute)),
			},
		},
	).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("generate wrong subject token: %v", err)
	}

	// Ubah satu karakter di bagian signature supaya token menjadi rusak.
	tampered := valid[:len(valid)-2] + "xx"
	if tampered == valid {
		tampered = valid[:len(valid)-2] + "yy"
	}

	tests := []struct {
		name  string
		token string
	}{
		{"empty token", ""},
		{"garbage string", "not-a-jwt"},
		{"expired", expired},
		{"signed with another secret", otherSecret},
		{"different issuer", otherIssuer},
		{"unexpected signing method", wrongMethod},
		{"wrong subject", wrongSubject},
		{"tampered signature", tampered},
		{"only two segments", strings.Join(strings.Split(valid, ".")[:2], ".")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := m.ParseAccessToken(tt.token)
			if err == nil {
				t.Fatalf("expected error, got claims %+v", claims)
			}
		})
	}
}
