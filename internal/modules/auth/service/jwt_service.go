package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"microservice/internal/modules/auth/dto"
)

// Errors
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// JWTService provides JWT operations
type JWTService interface {
	GenerateTokens(userInfo *dto.UserInfo) (*dto.TokenResponse, error)
	ValidateAccessToken(tokenString string) (*jwt.MapClaims, error)
	ValidateRefreshToken(tokenString string) (*jwt.MapClaims, error)
	RefreshAccessToken(refreshToken string) (*dto.TokenResponse, error)
}

// JWTConfig holds the configuration for JWT service
type JWTConfig struct {
	SecretKey       string
	RefreshKey      string
	AccessDuration  time.Duration
	RefreshDuration time.Duration
}

// DefaultJWTService implements JWTService
type DefaultJWTService struct {
	config *JWTConfig
}

// NewJWTService creates a new JWT service
func NewJWTService(secretKey string, refreshKey string, accessDuration, refreshDuration time.Duration) JWTService {
	return &DefaultJWTService{
		config: &JWTConfig{
			SecretKey:       secretKey,
			RefreshKey:      refreshKey,
			AccessDuration:  accessDuration,
			RefreshDuration: refreshDuration,
		},
	}
}

// GenerateTokens generates access and refresh tokens
func (s *DefaultJWTService) GenerateTokens(userInfo *dto.UserInfo) (*dto.TokenResponse, error) {
	// Create the claims for access token
	accessExpiration := time.Now().Add(s.config.AccessDuration)
	accessClaims := jwt.MapClaims{
		"username": userInfo.Username,
		"email":    userInfo.Email,
		"groups":   userInfo.Groups,
		"exp":      accessExpiration.Unix(),
		"iat":      time.Now().Unix(),
		"type":     "access",
	}

	// Create the access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.config.SecretKey))
	if err != nil {
		return nil, err
	}

	// Create the claims for refresh token
	refreshExpiration := time.Now().Add(s.config.RefreshDuration)
	refreshClaims := jwt.MapClaims{
		"username": userInfo.Username,
		"exp":      refreshExpiration.Unix(),
		"iat":      time.Now().Unix(),
		"type":     "refresh",
	}

	// Create the refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.config.RefreshKey))
	if err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    accessExpiration.Unix() - time.Now().Unix(),
	}, nil
}

// ValidateAccessToken validates an access JWT token and returns the claims
func (s *DefaultJWTService) ValidateAccessToken(tokenString string) (*jwt.MapClaims, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	// Validate the token
	if !token.Valid {
		return nil, ErrInvalidToken
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return &claims, nil
}

// ValidateRefreshToken validates a refresh token
func (s *DefaultJWTService) ValidateRefreshToken(tokenString string) (*jwt.MapClaims, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.RefreshKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	// Validate the token
	if !token.Valid {
		return nil, ErrInvalidToken
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	// Check token type
	if claims["type"] != "refresh" {
		return nil, ErrInvalidToken
	}

	return &claims, nil
}

// RefreshAccessToken generates a new access token from a refresh token
func (s *DefaultJWTService) RefreshAccessToken(refreshTokenString string) (*dto.TokenResponse, error) {
	// Validate the refresh token
	claims, err := s.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, err
	}

	// Create a user info object from the refresh token claims
	username, _ := (*claims)["username"].(string)

	// Create a new user info with minimal data for the access token
	userInfo := &dto.UserInfo{
		Username: username,
		Email:    username + "@example.com", // Default email
		Groups:   []string{"users"},         // Default group
	}

	// Generate new tokens
	return s.GenerateTokens(userInfo)
}
