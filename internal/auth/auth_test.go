package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("hunter2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if hash == "hunter2" {
		t.Fatal("hash should not equal plaintext password")
	}
}

func TestHashPasswordIsUnique(t *testing.T) {
	h1, _ := HashPassword("same")
	h2, _ := HashPassword("same")
	if h1 == h2 {
		t.Fatal("expected unique hashes for the same password (argon2id uses random salt)")
	}
}

func TestCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse")
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	valid, err := CheckPassword("correct-horse", hash)
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if !valid {
		t.Fatal("expected valid for correct password")
	}
}

func TestCheckPasswordWrongPassword(t *testing.T) {
	hash, _ := HashPassword("correct-horse")
	valid, err := CheckPassword("wrong-password", hash)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Fatal("expected invalid for wrong password")
	}
}

func TestCheckPasswordEmptyPassword(t *testing.T) {
	hash, _ := HashPassword("nonempty")
	valid, err := CheckPassword("", hash)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Fatal("expected invalid for empty password against non-empty hash")
	}
}

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT error: %v", err)
	}

	got, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT error: %v", err)
	}
	if got != userID {
		t.Fatalf("expected %v, got %v", userID, got)
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	token, _ := MakeJWT(uuid.New(), "secret-a", time.Hour)
	_, err := ValidateJWT(token, "secret-b")
	if err == nil {
		t.Fatal("expected error for wrong secret")
	}
}

func TestValidateJWTExpired(t *testing.T) {
	token, _ := MakeJWT(uuid.New(), "secret", -time.Second)
	_, err := ValidateJWT(token, "secret")
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestValidateJWTMalformed(t *testing.T) {
	_, err := ValidateJWT("not.a.jwt", "secret")
	if err == nil {
		t.Fatal("expected error for malformed token")
	}
}