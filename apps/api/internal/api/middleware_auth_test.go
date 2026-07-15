package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	pkgauth "syllable/api/pkg/auth"
)

// mintToken signs an access token with the given secret, mirroring the auth
// service's token minting used elsewhere in these tests.
func mintToken(t *testing.T, secret string, ttl time.Duration) string {
	t.Helper()
	tok, err := pkgauth.GenerateAccessToken(
		pkgauth.AccessTokenParams{UserID: "user-123", Email: "t@example.com"},
		secret, ttl,
	)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	return tok
}

func TestRequireAuth(t *testing.T) {
	const secret = "test-secret"

	// A dummy protected handler that only runs when auth passes; it also asserts
	// the user id is available from the context.
	protected := RequireAuth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := userIDFromContext(r.Context()); !ok || id != "user-123" {
			t.Errorf("userIDFromContext = %q, %v; want %q, true", id, ok, "user-123")
		}
		w.WriteHeader(http.StatusOK)
	}))

	tests := []struct {
		name  string
		token string // raw token; "" means no Authorization header
		want  int
	}{
		{"valid token -> 200", mintToken(t, secret, 15*time.Minute), http.StatusOK},
		{"no header -> 401", "", http.StatusUnauthorized},
		{"malformed token -> 401", "not.a.token", http.StatusUnauthorized},
		{"wrong secret -> 401", mintToken(t, "other-secret", 15*time.Minute), http.StatusUnauthorized},
		{"expired token -> 401", mintToken(t, secret, -1*time.Minute), http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			protected.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("%s = %d, want %d (body %s)", tc.name, rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
