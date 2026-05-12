package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
	Iat    int64  `json:"iat"`
}

type AuthService struct {
	users  UserRepository
	secret []byte
	ttl    time.Duration
	clock  func() time.Time
}

func NewAuthService(users UserRepository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{users: users, secret: []byte(secret), ttl: ttl, clock: time.Now}
}

func (s *AuthService) DummyLogin(ctx context.Context, role string) (string, domain.User, error) {
	if role != domain.RoleAdmin && role != domain.RoleUser {
		return "", domain.User{}, domain.NewError(domain.KindValidation, "role must be admin or user")
	}
	user := domain.User{
		ID:        domain.DummyUserID,
		Email:     "user@example.test",
		Role:      domain.RoleUser,
		CreatedAt: s.clock(),
	}
	if role == domain.RoleAdmin {
		user.ID = domain.DummyAdminID
		user.Email = "admin@example.test"
		user.Role = domain.RoleAdmin
	}
	if err := s.users.UpsertUser(ctx, user); err != nil {
		return "", domain.User{}, err
	}
	token, err := s.issue(user)
	return token, user, err
}

func (s *AuthService) Register(ctx context.Context, email, password string) (string, domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return "", domain.User{}, domain.NewError(domain.KindValidation, "valid email is required")
	}
	if len(password) < 8 {
		return "", domain.User{}, domain.NewError(domain.KindValidation, "password must contain at least 8 characters")
	}
	id, err := domain.NewUUID()
	if err != nil {
		return "", domain.User{}, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return "", domain.User{}, err
	}
	user := domain.User{ID: id, Email: email, PasswordHash: hash, Role: domain.RoleUser, CreatedAt: s.clock()}
	if err := s.users.CreateUser(ctx, user); err != nil {
		return "", domain.User{}, err
	}
	token, err := s.issue(user)
	return token, user, err
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		return "", domain.User{}, domain.NewError(domain.KindUnauthorized, "invalid email or password")
	}
	if user.PasswordHash == "" || !VerifyPassword(password, user.PasswordHash) {
		return "", domain.User{}, domain.NewError(domain.KindUnauthorized, "invalid email or password")
	}
	token, err := s.issue(user)
	return token, user, err
}

func (s *AuthService) ParseToken(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "invalid token")
	}
	signingInput := parts[0] + "." + parts[1]
	expected := s.sign(signingInput)
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "invalid token payload")
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "invalid token claims")
	}
	if claims.Exp <= s.clock().Unix() {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "token expired")
	}
	if claims.UserID == "" || claims.Role == "" {
		return Claims{}, domain.NewError(domain.KindUnauthorized, "invalid token claims")
	}
	return claims, nil
}

func (s *AuthService) issue(user domain.User) (string, error) {
	now := s.clock()
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	claims := Claims{UserID: user.ID, Email: user.Email, Role: user.Role, Iat: now.Unix(), Exp: now.Add(s.ttl).Unix()}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	return signingInput + "." + s.sign(signingInput), nil
}

func (s *AuthService) sign(input string) string {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (c Claims) RequireAdmin() error {
	if c.Role != domain.RoleAdmin {
		return domain.NewError(domain.KindForbidden, "admin role is required")
	}
	return nil
}

func (c Claims) String() string {
	return fmt.Sprintf("%s:%s", c.UserID, c.Role)
}
