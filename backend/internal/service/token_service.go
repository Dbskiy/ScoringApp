package service

import (
	"fmt"
	"time"

	"ScoringApp/config"
	"ScoringApp/internal/types"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenService struct {
	secret             []byte
	accessTokenTTL     time.Duration
	refreshTokenTTL    time.Duration
	accessTokenIssuer  string
	refreshTokenIssuer string
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type TokenClaims struct {
	UserID string         `json:"user_id"`
	Phone  string         `json:"phone"`
	Role   types.UserRole `json:"role"`
	Type   string         `json:"type"`
	jwt.RegisteredClaims
}

func NewTokenService(cfg *config.Config) *TokenService {
	return &TokenService{
		secret:             []byte(cfg.JWT.Secret),
		accessTokenTTL:     cfg.JWT.AccessTokenTTL,
		refreshTokenTTL:    cfg.JWT.RefreshTokenTTL,
		accessTokenIssuer:  cfg.JWT.AccessTokenIssuer,
		refreshTokenIssuer: cfg.JWT.RefreshTokenIssuer,
	}
}

func (s *TokenService) GenerateTokenPair(
	userID uuid.UUID,
	phone string,
	role types.UserRole,
) (*TokenPair, error) {
	accessToken, err := s.generateAccessToken(userID, phone, role)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.generateRefreshToken(userID, phone, role)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *TokenService) Refresh(refreshToken string) (*TokenPair, error) {
	claims, err := s.ParseToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("parse refresh token: %w", err)
	}

	if claims.Type != "refresh" {
		return nil, fmt.Errorf("invalid token type")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("parse user id from token: %w", err)
	}

	return s.GenerateTokenPair(userID, claims.Phone, claims.Role)
}

func (s *TokenService) ParseToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

func (s *TokenService) generateAccessToken(
	userID uuid.UUID,
	phone string,
	role types.UserRole,
) (string, error) {
	now := time.Now()

	claims := TokenClaims{
		UserID: userID.String(),
		Phone:  phone,
		Role:   role,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.accessTokenIssuer,
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *TokenService) generateRefreshToken(
	userID uuid.UUID,
	phone string,
	role types.UserRole,
) (string, error) {
	now := time.Now()

	claims := TokenClaims{
		UserID: userID.String(),
		Phone:  phone,
		Role:   role,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.refreshTokenIssuer,
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
