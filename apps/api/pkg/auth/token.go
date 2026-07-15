package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// HashToken hashes a random opaque token using SHA-256.
// Unlike bcrypt, SHA-256 is fast and appropriate for high-entropy random tokens
// where brute-force resistance is provided by the token's randomness, not the hash cost.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// VerifyToken compares a plaintext token against a SHA-256 hex hash using
// constant-time comparison.
func VerifyToken(hash, token string) bool {
	return subtle.ConstantTimeCompare([]byte(hash), []byte(HashToken(token))) == 1
}
