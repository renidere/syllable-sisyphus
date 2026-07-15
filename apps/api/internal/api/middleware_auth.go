package api

import (
	"context"
	"net/http"

	pkgauth "syllable/api/pkg/auth"
)

// ctxKey is an unexported type for request-context keys so no other package can
// collide with or read our context values by guessing a string.
type ctxKey int

const userIDKey ctxKey = iota

// RequireAuth returns middleware that requires a valid, unexpired Bearer access
// token. It parses the token strictly (expired tokens are rejected) and stores
// the token subject (user id) in the request context. Missing/invalid/expired
// tokens yield 401, mirroring handleMe.
func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				writeJSON(w, http.StatusUnauthorized, errorBody("missing access token"))
				return
			}
			claims, err := pkgauth.ParseAccessToken(token, secret)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, errorBody("invalid access token"))
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, claims.Subject)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// userIDFromContext returns the authenticated user id stored by RequireAuth.
// The context key is unexported so callers go through this helper only.
func userIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok
}
