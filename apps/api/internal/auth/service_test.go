package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// fakeRepo is an in-memory Repository for fast, Docker-free service tests.
type fakeRepo struct {
	mu      sync.Mutex
	byID    map[string]*User
	byEmail map[string]string // normalized email -> id
	// failWith, when set, is returned by every method (simulates ErrUnavailable).
	failWith error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byID: map[string]*User{}, byEmail: map[string]string{}}
}

func (f *fakeRepo) CreateUser(_ context.Context, user *User) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	email := NormalizeEmail(user.Email)
	if _, ok := f.byEmail[email]; ok {
		return ErrDuplicateEmail
	}
	now := time.Now().UTC()
	user.Email = email
	user.ID = bson.NewObjectID()
	user.CreatedAt = now
	user.UpdatedAt = now
	stored := *user
	f.byID[user.ID.Hex()] = &stored
	f.byEmail[email] = user.ID.Hex()
	return nil
}

func (f *fakeRepo) GetUserByEmail(_ context.Context, email string) (*User, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.byEmail[NormalizeEmail(email)]
	if !ok {
		return nil, ErrUserNotFound
	}
	cp := *f.byID[id]
	return &cp, nil
}

func (f *fakeRepo) GetUserByID(_ context.Context, id string) (*User, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) DeleteUser(_ context.Context, id string) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[id]
	if !ok {
		return ErrUserNotFound
	}
	delete(f.byEmail, u.Email)
	delete(f.byID, id)
	return nil
}

func (f *fakeRepo) UpdateRefreshToken(_ context.Context, userID, hash string, exp time.Time) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[userID]
	if !ok {
		return ErrUserNotFound
	}
	u.RefreshTokenHash = hash
	u.RefreshTokenExp = exp
	return nil
}

func (f *fakeRepo) RotateRefreshToken(_ context.Context, userID, oldHash, newHash string, exp time.Time) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[userID]
	if !ok {
		return ErrUserNotFound
	}
	if u.RefreshTokenHash != oldHash || time.Now().After(u.RefreshTokenExp) {
		return ErrRefreshTokenRotated
	}
	u.RefreshTokenHash = newHash
	u.RefreshTokenExp = exp
	return nil
}

func (f *fakeRepo) ClearRefreshToken(_ context.Context, userID string) error {
	if f.failWith != nil {
		return f.failWith
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[userID]
	if !ok {
		return ErrUserNotFound
	}
	u.RefreshTokenHash = ""
	u.RefreshTokenExp = time.Time{}
	return nil
}

// setRefreshExp forces a stored user's refresh expiry (test-only helper).
func (f *fakeRepo) setRefreshExp(id string, exp time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.byID[id].RefreshTokenExp = exp
}

const testSecret = "test-secret"

func newService(repo Repository) *Service {
	return NewService(repo, testSecret, 15*time.Minute, 168*time.Hour)
}

func TestRegisterHappyPath(t *testing.T) {
	svc := newService(newFakeRepo())
	res, err := svc.Register(context.Background(), "  User@Example.com ", "Password123!", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Email != "user@example.com" {
		t.Errorf("email = %q, want normalized user@example.com", res.User.Email)
	}
	if res.User.DisplayName != "user" {
		t.Errorf("display name = %q, want default 'user'", res.User.DisplayName)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Error("expected non-empty access and refresh tokens")
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc := newService(newFakeRepo())
	if _, err := svc.Register(context.Background(), "dup@example.com", "Password123!", ""); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	_, err := svc.Register(context.Background(), "DUP@example.com", "Password123!", "")
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestRegisterInvalidPassword(t *testing.T) {
	svc := newService(newFakeRepo())
	_, err := svc.Register(context.Background(), "short@example.com", "short", "")
	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("err = %v, want ErrInvalidPassword", err)
	}
}

func TestLoginHappyPath(t *testing.T) {
	svc := newService(newFakeRepo())
	if _, err := svc.Register(context.Background(), "login@example.com", "Password123!", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	res, err := svc.Login(context.Background(), "login@example.com", "Password123!")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Error("expected tokens from login")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc := newService(newFakeRepo())
	if _, err := svc.Register(context.Background(), "wrong@example.com", "Password123!", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	_, err := svc.Login(context.Background(), "wrong@example.com", "Wrongpass123")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestRefreshRotation(t *testing.T) {
	svc := newService(newFakeRepo())
	reg, err := svc.Register(context.Background(), "rot@example.com", "Password123!", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	rotated, err := svc.Refresh(context.Background(), reg.AccessToken, reg.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if rotated.RefreshToken == reg.RefreshToken {
		t.Error("refresh token was not rotated")
	}

	// The old refresh token must no longer work (rotated → 401-class).
	if _, err := svc.Refresh(context.Background(), reg.AccessToken, reg.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused refresh err = %v, want ErrInvalidToken", err)
	}
	// The new refresh token still works.
	if _, err := svc.Refresh(context.Background(), rotated.AccessToken, rotated.RefreshToken); err != nil {
		t.Fatalf("Refresh with new token: %v", err)
	}
}

func TestRefreshExpired(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo)
	reg, err := svc.Register(context.Background(), "exp@example.com", "Password123!", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	id := repo.byEmail["exp@example.com"]
	repo.setRefreshExp(id, time.Now().Add(-time.Hour))

	_, err = svc.Refresh(context.Background(), reg.AccessToken, reg.RefreshToken)
	if !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("err = %v, want ErrTokenExpired", err)
	}
}

func TestLogoutInvalidatesRefresh(t *testing.T) {
	svc := newService(newFakeRepo())
	reg, err := svc.Register(context.Background(), "out@example.com", "Password123!", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	svc.Logout(context.Background(), reg.AccessToken)
	if _, err := svc.Refresh(context.Background(), reg.AccessToken, reg.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("post-logout refresh err = %v, want ErrInvalidToken", err)
	}
}

func TestMeHappyPath(t *testing.T) {
	svc := newService(newFakeRepo())
	reg, err := svc.Register(context.Background(), "me@example.com", "Password123!", "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	me, err := svc.Me(context.Background(), reg.AccessToken)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if me.Email != "me@example.com" {
		t.Errorf("me.Email = %q, want me@example.com", me.Email)
	}
}

func TestUnavailablePropagates(t *testing.T) {
	repo := newFakeRepo()
	repo.failWith = ErrUnavailable
	svc := newService(repo)
	_, err := svc.Register(context.Background(), "down@example.com", "Password123!", "")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
