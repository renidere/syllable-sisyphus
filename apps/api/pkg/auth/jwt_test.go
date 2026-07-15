package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret"

func TestGenerateAndParseAccessToken(t *testing.T) {
	p := AccessTokenParams{UserID: "user-123", Email: "user@example.com"}
	tok, err := GenerateAccessToken(p, testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	claims, err := ParseAccessToken(tok, testSecret)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.Subject != p.UserID {
		t.Errorf("subject = %q, want %q", claims.Subject, p.UserID)
	}
	if claims.Email != p.Email {
		t.Errorf("email = %q, want %q", claims.Email, p.Email)
	}
}

func TestParseAccessTokenRejectsTamperedSecret(t *testing.T) {
	tok, err := GenerateAccessToken(AccessTokenParams{UserID: "u", Email: "e"}, testSecret, time.Minute)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := ParseAccessToken(tok, "wrong-secret"); err == nil {
		t.Fatal("ParseAccessToken should reject a token signed with a different secret")
	}
}

func TestParseAccessTokenUnverifiedExpiryAcceptsExpired(t *testing.T) {
	// A token that expired an hour ago but is otherwise valid.
	tok, err := GenerateAccessToken(AccessTokenParams{UserID: "u", Email: "e@x.com"}, testSecret, -time.Hour)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := ParseAccessToken(tok, testSecret); err == nil {
		t.Fatal("strict ParseAccessToken should reject an expired token")
	}
	claims, err := ParseAccessTokenUnverifiedExpiry(tok, testSecret)
	if err != nil {
		t.Fatalf("ParseAccessTokenUnverifiedExpiry should accept an expired-but-valid token: %v", err)
	}
	if claims.Email != "e@x.com" {
		t.Errorf("email = %q, want %q", claims.Email, "e@x.com")
	}
}

func TestParseAccessTokenUnverifiedExpiryRejectsWrongSecret(t *testing.T) {
	tok, err := GenerateAccessToken(AccessTokenParams{UserID: "u", Email: "e"}, testSecret, -time.Hour)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := ParseAccessTokenUnverifiedExpiry(tok, "wrong-secret"); err == nil {
		t.Fatal("ParseAccessTokenUnverifiedExpiry must reject a bad signature")
	}
}

func TestParseAccessTokenUnverifiedExpiryRejectsNonHS256(t *testing.T) {
	// Forge a token with the "none" signing method — it must be rejected.
	claims := Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: "u"}, Email: "e"}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none token: %v", err)
	}
	if _, err := ParseAccessTokenUnverifiedExpiry(tok, testSecret); err == nil {
		t.Fatal("ParseAccessTokenUnverifiedExpiry must reject a non-HS256 token")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	a, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	if len(a) != 64 {
		t.Errorf("refresh token length = %d, want 64 hex chars", len(a))
	}
	b, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	if a == b {
		t.Fatal("two refresh tokens should differ")
	}
}
