package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTRoundtrip(t *testing.T) {
	j := NewJWT("test-secret-that-is-long-enough-for-hs256", time.Minute)
	uid := uuid.New()
	tok, err := j.GenerateAccessToken(uid, "alice@example.com")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	claims, err := j.Parse(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Email != "alice@example.com" {
		t.Errorf("wrong email: %q", claims.Email)
	}
	got, err := claims.UserID()
	if err != nil {
		t.Fatalf("user id: %v", err)
	}
	if got != uid {
		t.Errorf("wrong sub: %s != %s", got, uid)
	}
}

func TestJWTRejectsBadToken(t *testing.T) {
	j := NewJWT("test-secret-that-is-long-enough-for-hs256", time.Minute)
	if _, err := j.Parse("not-a-jwt"); err == nil {
		t.Error("expected error for malformed token")
	}
}
