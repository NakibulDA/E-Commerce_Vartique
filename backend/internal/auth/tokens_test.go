package auth

import (
	"testing"
	"time"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	tk := NewTokens("test-secret-test-secret-test-secret-12", time.Minute)
	s, _, err := tk.Access(42, "ADMIN")
	if err != nil {
		t.Fatal(err)
	}
	c, err := tk.Parse(s)
	if err != nil || c.Subject != "42" || c.Role != "ADMIN" {
		t.Fatalf("parse failed: %v %+v", err, c)
	}
	if _, err := NewTokens("another-secret-another-secret-123456", time.Minute).Parse(s); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}
	exp := NewTokens("test-secret-test-secret-test-secret-12", -time.Minute)
	s2, _, _ := exp.Access(1, "CUSTOMER")
	if _, err := tk.Parse(s2); err == nil {
		t.Fatal("expired token must be rejected")
	}
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("Secret#123")
	if err != nil || !CheckPassword(h, "Secret#123") || CheckPassword(h, "wrong") {
		t.Fatal("bcrypt hash/check failed")
	}
}
