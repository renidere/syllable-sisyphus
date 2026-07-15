package auth

import "testing"

func TestHashPasswordRoundTrip(t *testing.T) {
	const pw = "correct horse battery staple"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "" || hash == pw {
		t.Fatalf("hash should be non-empty and differ from plaintext, got %q", hash)
	}
	if err := VerifyPassword(hash, pw); err != nil {
		t.Fatalf("VerifyPassword should accept correct password: %v", err)
	}
}

func TestVerifyPasswordRejectsWrong(t *testing.T) {
	hash, err := HashPassword("right-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if err := VerifyPassword(hash, "wrong-password"); err == nil {
		t.Fatal("VerifyPassword should reject a wrong password")
	}
}
