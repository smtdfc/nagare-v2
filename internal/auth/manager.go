package auth

import (
	"crypto"
	"time"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/security"
	"github.com/smtdfc/nagare/pkgs/jwt"
	"github.com/smtdfc/nagare/pkgs/logger"
)

const (
	authKeyName  = "nagare:authentication"
	tokenSubject = "user-123"
	tokenIssuer  = "nagare"
	tokenTTL     = 15 * time.Minute
)

type AuthenticationManager struct {
	privateKey crypto.PrivateKey
	publicKey  crypto.PublicKey
	logger     *logger.Logger
}

func (a *AuthenticationManager) GenerateToken() (string, error) {
	token, err := jwt.Sign(a.privateKey, tokenSubject, tokenIssuer, tokenTTL)
	if err != nil {
		if a.logger != nil {
			a.logger.Error("failed to generate token", "err", err)
		}
		return "", apperrors.ErrGenerateTokenFailed
	}

	return token, nil
}

func (a *AuthenticationManager) Verify(tokenString string) error {
	if err := jwt.Verify(a.publicKey, tokenString); err != nil {
		return apperrors.ErrTokenInvalid
	}

	return nil
}

// @Injectable
func NewAuthenticationManager(keyMgr *security.KeyManager, logger *logger.Logger) (*AuthenticationManager, error) {
	pair, err := keyMgr.EnsureKey(authKeyName)
	if err != nil {
		return nil, err
	}

	privateKey, err := jwt.ParsePrivateKey(pair.Private)
	if err != nil {
		return nil, err
	}

	publicKey, err := jwt.ParsePublicKey(pair.Public)
	if err != nil {
		return nil, err
	}

	return &AuthenticationManager{
		privateKey: privateKey,
		publicKey:  publicKey,
		logger:     logger,
	}, nil
}
