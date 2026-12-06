package auth

import "github.com/smtdfc/nagare/core/security"

type AuthenticationManager struct {
	keyPair *security.KeyPair
}

// @Injectable
func NewAuthenticationManager() *AuthenticationManager {
	return &AuthenticationManager{}
}
