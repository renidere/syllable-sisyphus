package auth

import "testing"

func TestHashTokenRoundTrip(t *testing.T) {
	const tok = "an-opaque-refresh-token"
	hash := HashToken(tok)
	if hash == "" || hash == tok {
		t.Fatalf("hash should be non-empty and differ from token, got %q", hash)
	}
	if !VerifyToken(hash, tok) {
		t.Fatal("VerifyToken should accept the matching token")
	}
}

func TestVerifyTokenRejectsWrong(t *testing.T) {
	hash := HashToken("real-token")
	if VerifyToken(hash, "other-token") {
		t.Fatal("VerifyToken should reject a non-matching token")
	}
}
