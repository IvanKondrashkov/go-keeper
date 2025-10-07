package auth

import (
	"fmt"
	"time"

	"github.com/IvanKondrashkov/go-keeper/internal/config/server"
	customError "github.com/IvanKondrashkov/go-keeper/internal/storage"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	authHeader             string = "Authorization"
	tokenExpirationAccess         = 15 * time.Minute
	tokenExpirationRefresh        = 24 * time.Hour
)

// Claims представляют собой утверждения токена JWT для аутентификации пользователя
type Claims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID `json:"user_id"`
}

// ValidateToken валидация JWT access or refresh tokens
func ValidateToken(tokenString string) (*uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("validate token error: %w", customError.ErrInvalidToken)
		}
		return server.AuthKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("validate token error: %w", customError.ErrInvalidToken)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return &claims.UserID, nil
	}

	return nil, fmt.Errorf("validate token error: %w", customError.ErrInvalidToken)
}

// GenerateTokens генерирует JWT access and refresh tokens
func GenerateTokens(userID uuid.UUID) (accessTokenStr, refreshTokenStr *string, err error) {
	accessClaims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpirationAccess)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(server.AuthKey)
	if err != nil {
		return nil, nil, err
	}

	refreshClaims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpirationRefresh)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(server.AuthKey)
	if err != nil {
		return nil, nil, err
	}

	accessTokenStr = &accessTokenString
	refreshTokenStr = &refreshTokenString
	return accessTokenStr, refreshTokenStr, nil
}
