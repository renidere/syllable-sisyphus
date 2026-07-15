package auth

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	pkgauth "syllable/api/pkg/auth"
)

// Service-level sentinels. These are the domain vocabulary the HTTP layer maps to
// status codes via errors.Is — no driver or mongo types cross into internal/api.
var (
	// ErrEmailTaken is returned when registering an already-used email.
	ErrEmailTaken = errors.New("email already registered")
	// ErrInvalidCredentials is returned when login fails; it never reveals whether
	// the email or the password was wrong.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidToken is returned for a malformed, unknown, or already-rotated token.
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired is returned when a refresh token exists but has expired.
	ErrTokenExpired = errors.New("token expired")
	// ErrInvalidEmail is returned when the supplied email fails validation.
	ErrInvalidEmail = errors.New("invalid email")
	// ErrInvalidPassword is returned when the password is not 8..72 bytes.
	ErrInvalidPassword = errors.New("password must be 8 to 72 bytes")
	// ErrInvalidDisplayName is returned when the display name exceeds the length limit.
	ErrInvalidDisplayName = errors.New("display name is too long")
)

// emailRegex is a pragmatic check: a single local part, one @, a dotted domain.
// Full RFC 5322 validation is deliberately out of scope.
var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// maxDisplayName bounds the display name in characters (runes), not bytes, so a
// Cyrillic name is judged by length, not UTF-8 byte count.
const maxDisplayName = 100

// ValidateEmail checks a (normalized) email for a plausible shape.
func ValidateEmail(email string) error {
	if email == "" || len(email) > 254 || !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePasswordBytes enforces the 8..72 BYTE bounds (72 is bcrypt's limit).
// The password is never trimmed — leading/trailing whitespace is significant.
func ValidatePasswordBytes(password string) error {
	n := len(password)
	if n < 8 || n > 72 {
		return ErrInvalidPassword
	}
	return nil
}

// ValidateDisplayName rejects an over-long display name. An empty name is allowed
// (the service defaults it from the email local part).
func ValidateDisplayName(name string) error {
	if utf8.RuneCountInString(name) > maxDisplayName {
		return ErrInvalidDisplayName
	}
	return nil
}

// UserResponse is the public user representation returned by auth endpoints.
type UserResponse struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// AuthResult is the body returned by register/login/refresh: the user plus a token pair.
type AuthResult struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
}

// Service implements the auth flows (register, login, refresh, logout, me) over a
// Repository. It holds no HTTP concerns — handlers translate its returns.
type Service struct {
	repo       Repository
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewService constructs an auth Service.
func NewService(repo Repository, jwtSecret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// Register creates a new user and issues a token pair. Email is normalized and
// validated in the domain; a duplicate email surfaces as ErrEmailTaken.
func (s *Service) Register(ctx context.Context, email, password, displayName string) (*AuthResult, error) {
	email = NormalizeEmail(email)
	if err := ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := ValidatePasswordBytes(password); err != nil {
		return nil, err
	}
	displayName = strings.TrimSpace(displayName)
	if err := ValidateDisplayName(displayName); err != nil {
		return nil, err
	}
	if displayName == "" {
		displayName = emailLocalPart(email)
	}

	hash, err := pkgauth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &User{Email: email, PasswordHash: hash, DisplayName: displayName}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return nil, ErrEmailTaken
		}
		return nil, err // ErrUnavailable and unexpected errors pass through
	}

	return s.issueTokens(ctx, user)
}

// Login verifies credentials and issues a fresh token pair. Any credential failure
// returns ErrInvalidCredentials without revealing which half was wrong.
func (s *Service) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	email = NormalizeEmail(email)
	if err := ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := ValidatePasswordBytes(password); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err // ErrUnavailable passes through
	}
	if err := pkgauth.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.issueTokens(ctx, user)
}

// Refresh rotates the token pair. It identifies the user from the (possibly
// expired) access token, then validates the refresh token against the stored hash.
func (s *Service) Refresh(ctx context.Context, accessToken, refreshToken string) (*AuthResult, error) {
	claims, err := pkgauth.ParseAccessTokenUnverifiedExpiry(accessToken, s.jwtSecret)
	if err != nil {
		return nil, ErrInvalidToken
	}

	user, err := s.repo.GetUserByID(ctx, claims.Subject)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err // ErrUnavailable passes through
	}

	if user.RefreshTokenHash == "" || !pkgauth.VerifyToken(user.RefreshTokenHash, refreshToken) {
		return nil, ErrInvalidToken
	}
	if time.Now().After(user.RefreshTokenExp) {
		return nil, ErrTokenExpired
	}

	return s.rotateTokens(ctx, user)
}

// Logout is best-effort: it clears the stored refresh hash if the access token
// identifies a user. It never fails the request.
func (s *Service) Logout(ctx context.Context, accessToken string) {
	if accessToken == "" {
		return
	}
	claims, err := pkgauth.ParseAccessTokenUnverifiedExpiry(accessToken, s.jwtSecret)
	if err != nil {
		return
	}
	if err := s.repo.ClearRefreshToken(ctx, claims.Subject); err != nil {
		slog.Warn("logout: failed to clear refresh token", "user_id", claims.Subject, "err", err)
	}
}

// Me resolves the current user from a valid (unexpired) access token.
func (s *Service) Me(ctx context.Context, accessToken string) (*UserResponse, error) {
	claims, err := pkgauth.ParseAccessToken(accessToken, s.jwtSecret)
	if err != nil {
		return nil, ErrInvalidToken
	}
	user, err := s.repo.GetUserByID(ctx, claims.Subject)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err // ErrUnavailable passes through
	}
	resp := toUserResponse(user)
	return &resp, nil
}

// --- helpers ---

// issueTokens generates a new access+refresh pair and stores the refresh hash.
func (s *Service) issueTokens(ctx context.Context, user *User) (*AuthResult, error) {
	access, refresh, hash, exp, err := s.newTokens(user)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateRefreshToken(ctx, user.ID.Hex(), hash, exp); err != nil {
		return nil, err
	}
	return s.result(user, access, refresh), nil
}

// rotateTokens generates a new pair and atomically swaps the stored refresh hash,
// so a replayed old refresh token loses the race and is rejected.
func (s *Service) rotateTokens(ctx context.Context, user *User) (*AuthResult, error) {
	access, refresh, hash, exp, err := s.newTokens(user)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RotateRefreshToken(ctx, user.ID.Hex(), user.RefreshTokenHash, hash, exp); err != nil {
		if errors.Is(err, ErrRefreshTokenRotated) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	return s.result(user, access, refresh), nil
}

func (s *Service) newTokens(user *User) (access, refresh, refreshHash string, exp time.Time, err error) {
	access, err = pkgauth.GenerateAccessToken(
		pkgauth.AccessTokenParams{UserID: user.ID.Hex(), Email: user.Email},
		s.jwtSecret, s.accessTTL)
	if err != nil {
		return "", "", "", time.Time{}, err
	}
	refresh, err = pkgauth.GenerateRefreshToken()
	if err != nil {
		return "", "", "", time.Time{}, err
	}
	return access, refresh, pkgauth.HashToken(refresh), time.Now().Add(s.refreshTTL), nil
}

func (s *Service) result(user *User, access, refresh string) *AuthResult {
	return &AuthResult{User: toUserResponse(user), AccessToken: access, RefreshToken: refresh}
}

func toUserResponse(u *User) UserResponse {
	return UserResponse{
		ID:          u.ID.Hex(),
		Email:       u.Email,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt,
	}
}

// emailLocalPart returns the part before '@', with a generic fallback, used as the
// default DisplayName when none is supplied.
func emailLocalPart(email string) string {
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return "user"
	}
	return email[:at]
}
