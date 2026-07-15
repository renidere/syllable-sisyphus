package auth

import "strings"

// NormalizeEmail lowercases and trims an email so that lookups and the unique
// index treat "User@Email.com" and "user@email.com" as the same account.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
