package auth

import (
	"strings"
	"testing"
	"time"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "pbkdf2$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}
	if !VerifyPassword("correct horse battery staple", hash) {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword("wrong password", hash) {
		t.Fatal("wrong password accepted")
	}
	if VerifyPassword("x", "not-a-hash") || VerifyPassword("x", "pbkdf2$1$zz$zz") {
		t.Fatal("malformed hash accepted")
	}
}

func TestIssueAndVerifyToken(t *testing.T) {
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}

	token, err := IssueToken(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyToken(secret, token, time.Now()) {
		t.Fatal("valid token rejected")
	}
	if VerifyToken(secret, token, time.Now().Add(8*24*time.Hour)) {
		t.Fatal("expired token accepted")
	}
	if VerifyToken(secret, "garbage", time.Now()) {
		t.Fatal("garbage token accepted")
	}
	// Tampered payload
	parts := strings.SplitN(token, ".", 2)
	tampered := parts[0] + "AAAA" + parts[1]
	if VerifyToken(secret, tampered, time.Now()) {
		t.Fatal("tampered token accepted")
	}
	// Different secret must not validate
	other, _ := NewSecret()
	if VerifyToken(other, token, time.Now()) {
		t.Fatal("token signed with wrong secret accepted")
	}
}

func TestMaskAPIKey(t *testing.T) {
	if got := MaskAPIKey("sk-abc12345"); got != "****2345" {
		t.Errorf("MaskAPIKey = %q", got)
	}
	if got := MaskAPIKey("abc"); got != "***" {
		t.Errorf("MaskAPIKey short = %q", got)
	}
	if !IsMaskedAPIKey("****2345") {
		t.Error("masked key not detected")
	}
	if IsMaskedAPIKey("sk-real-key-123456") {
		t.Error("real key flagged as masked")
	}
}
