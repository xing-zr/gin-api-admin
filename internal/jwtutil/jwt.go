package jwtutil

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/xing-zr/gin-api-admin/config"
)

type Claims struct {
	UserID   uint   `json:"uid"`
	Username string `json:"username"`
	JTI      string `json:"jti"`
	jwt.RegisteredClaims
}

func secret() []byte {
	s := config.Conf.JWT.Secret
	if s == "" {
		return []byte("change-me-in-config")
	}
	return []byte(s)
}

func expireDuration() time.Duration {
	h := config.Conf.JWT.ExpireHours
	if h <= 0 {
		h = 72
	}
	return time.Duration(h) * time.Hour
}

func Sign(userID uint, username string) (token string, jti string, exp time.Time, err error) {
	jti, err = NewRandomToken(16)
	if err != nil {
		return "", "", time.Time{}, err
	}
	now := time.Now()
	exp = now.Add(expireDuration())
	claims := Claims{
		UserID:   userID,
		Username: username,
		JTI:      jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString(secret())
	if err != nil {
		return "", "", time.Time{}, err
	}
	return token, jti, exp, nil
}

func Parse(tokenStr string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return secret(), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.JTI == "" {
		claims.JTI = claims.RegisteredClaims.ID
	}
	return claims, nil
}

func ClaimsExpiry(claims *Claims) time.Time {
	if claims == nil || claims.ExpiresAt == nil {
		return time.Now()
	}
	return claims.ExpiresAt.Time
}

func ClaimsIssuedAt(claims *Claims) time.Time {
	if claims == nil || claims.IssuedAt == nil {
		return time.Time{}
	}
	return claims.IssuedAt.Time
}
