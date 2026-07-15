package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"syllable/api/internal/app"
	"syllable/api/internal/auth"
	"syllable/api/pkg/config"
)

// stubRepo is a minimal in-memory auth.Repository for transport-mapping tests.
// failWith, when set, makes every method return it (used for the 503 path).
type stubRepo struct {
	mu       sync.Mutex
	byID     map[string]*auth.User
	byEmail  map[string]string
	failWith error
}

func newStubRepo() *stubRepo {
	return &stubRepo{byID: map[string]*auth.User{}, byEmail: map[string]string{}}
}

func (s *stubRepo) CreateUser(_ context.Context, u *auth.User) error {
	if s.failWith != nil {
		return s.failWith
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	email := auth.NormalizeEmail(u.Email)
	if _, ok := s.byEmail[email]; ok {
		return auth.ErrDuplicateEmail
	}
	u.Email = email
	u.ID = bson.NewObjectID()
	now := time.Now().UTC()
	u.CreatedAt, u.UpdatedAt = now, now
	cp := *u
	s.byID[u.ID.Hex()] = &cp
	s.byEmail[email] = u.ID.Hex()
	return nil
}

func (s *stubRepo) GetUserByEmail(_ context.Context, email string) (*auth.User, error) {
	if s.failWith != nil {
		return nil, s.failWith
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byEmail[auth.NormalizeEmail(email)]
	if !ok {
		return nil, auth.ErrUserNotFound
	}
	cp := *s.byID[id]
	return &cp, nil
}

func (s *stubRepo) GetUserByID(_ context.Context, id string) (*auth.User, error) {
	if s.failWith != nil {
		return nil, s.failWith
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.byID[id]
	if !ok {
		return nil, auth.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (s *stubRepo) DeleteUser(context.Context, string) error { return s.failWith }

func (s *stubRepo) UpdateRefreshToken(_ context.Context, id, hash string, exp time.Time) error {
	if s.failWith != nil {
		return s.failWith
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.byID[id]
	if !ok {
		return auth.ErrUserNotFound
	}
	u.RefreshTokenHash, u.RefreshTokenExp = hash, exp
	return nil
}

func (s *stubRepo) RotateRefreshToken(context.Context, string, string, string, time.Time) error {
	return s.failWith
}

func (s *stubRepo) ClearRefreshToken(context.Context, string) error { return s.failWith }

func newTestRouter(repo auth.Repository) http.Handler {
	svc := auth.NewService(repo, "test-secret", 15*time.Minute, 168*time.Hour)
	deps := &app.Deps{Cfg: config.Config{}}
	return NewRouter(deps, RouterDeps{Auth: svc}, Options{})
}

func do(t *testing.T, h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAuthTransportMapping(t *testing.T) {
	h := newTestRouter(newStubRepo())
	valid := `{"email":"t@example.com","password":"Password123!"}`

	// Register a baseline user for the duplicate/login cases.
	if rec := do(t, h, http.MethodPost, "/api/auth/register", valid, nil); rec.Code != http.StatusCreated {
		t.Fatalf("baseline register = %d, want 201", rec.Code)
	}

	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		headers map[string]string
		want    int
	}{
		{"register new -> 201", http.MethodPost, "/api/auth/register",
			`{"email":"new@example.com","password":"Password123!"}`, nil, http.StatusCreated},
		{"register short password -> 400", http.MethodPost, "/api/auth/register",
			`{"email":"x@example.com","password":"short"}`, nil, http.StatusBadRequest},
		{"register bad json -> 400", http.MethodPost, "/api/auth/register",
			`{`, nil, http.StatusBadRequest},
		{"register duplicate -> 409", http.MethodPost, "/api/auth/register",
			valid, nil, http.StatusConflict},
		{"login wrong password -> 401", http.MethodPost, "/api/auth/login",
			`{"email":"t@example.com","password":"Wrongpass123"}`, nil, http.StatusUnauthorized},
		{"me without header -> 401", http.MethodGet, "/api/auth/me", "", nil, http.StatusUnauthorized},
		{"me bad token -> 401", http.MethodGet, "/api/auth/me", "",
			map[string]string{"Authorization": "Bearer not.a.token"}, http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, tc.method, tc.path, tc.body, tc.headers)
			if rec.Code != tc.want {
				t.Errorf("%s = %d, want %d (body %s)", tc.name, rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestAuthUnavailableMapsTo503(t *testing.T) {
	repo := newStubRepo()
	repo.failWith = auth.ErrUnavailable
	h := newTestRouter(repo)
	rec := do(t, h, http.MethodPost, "/api/auth/register",
		`{"email":"down@example.com","password":"Password123!"}`, nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("register with unavailable repo = %d, want 503", rec.Code)
	}
}
