package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/EdgardoAcosta/agrodata-api/internal/cache"
	"github.com/golang-jwt/jwt/v5"
)

// CredentialsInput captures login credentials.
type CredentialsInput struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// RegisterInput captures registration data.
type RegisterInput struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role,omitempty"` // Optional, defaults to 'user'
}

// TokenResponse carries the generated token.
type TokenResponse struct {
	Token string `json:"accessToken"`
	User  *User  `json:"user"`
}

// Claims represents JWT claims with user information.
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Service handles authentication business logic.
type Service struct {
	repo          *Repository
	cache         cache.Cache
	secret        string
	tokenDuration time.Duration
}

// NewService constructs a Service.
func NewService(repo *Repository, cache cache.Cache, secret string, tokenDuration time.Duration) *Service {
	return &Service{
		repo:          repo,
		cache:         cache,
		secret:        secret,
		tokenDuration: tokenDuration,
	}
}

// Register creates a new user account.
func (s *Service) Register(input RegisterInput) (*User, error) {
	// Check if username already exists
	_, err := s.repo.FindByUsername(input.Username)
	if err == nil {
		return nil, errors.New("username already taken")
	}

	// Check if email already exists
	_, err = s.repo.FindByEmail(input.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	}

	user := &User{
		Username: input.Username,
		Email:    input.Email,
		Role:     input.Role,
	}

	// Default role to 'user' if not specified
	if user.Role == "" {
		user.Role = "user"
	}

	if err := user.HashPassword(input.Password); err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.repo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// Login validates credentials and returns a signed JWT.
func (s *Service) Login(input CredentialsInput) (TokenResponse, error) {
	user, err := s.repo.FindByUsername(input.Username)
	if err != nil {
		return TokenResponse{}, errors.New("invalid credentials")
	}

	if !user.CheckPassword(input.Password) {
		return TokenResponse{}, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("failed to generate token: %w", err)
	}

	return TokenResponse{
		Token: token,
		User:  user,
	}, nil
}

// ValidateToken validates a JWT token and returns the claims.
// Also checks if the token has been blacklisted (revoked).
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Check if token is blacklisted
		blacklistKey := fmt.Sprintf("blacklist:%s", tokenString)
		isBlacklisted, err := s.cache.Exists(context.Background(), blacklistKey)
		if err != nil {
			return nil, fmt.Errorf("failed to check token blacklist: %w", err)
		}

		if isBlacklisted {
			return nil, errors.New("token has been revoked")
		}

		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// Logout revokes a token by adding it to the blacklist.
func (s *Service) Logout(tokenString string) error {
	// Parse token to get expiration time
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})

	if err != nil {
		return errors.New("invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return errors.New("invalid token claims")
	}

	// Calculate remaining TTL until token expires
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		// Token already expired, no need to blacklist
		return nil
	}

	// Add token to blacklist with TTL matching token expiration
	blacklistKey := fmt.Sprintf("blacklist:%s", tokenString)
	if err := s.cache.Set(context.Background(), blacklistKey, "revoked", ttl); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by ID.
func (s *Service) GetUserByID(id uint) (*User, error) {
	return s.repo.FindByID(id)
}

func (s *Service) generateToken(user *User) (string, error) {
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(int(user.ID)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.tokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}
