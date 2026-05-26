// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oauth2

import (
	"time"

	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
)

type JWTSessionContainer interface {
	// GetJWTClaims returns the claims.
	GetJWTClaims() jwt.JWTClaimsContainer

	// GetJWTHeader returns the header.
	GetJWTHeader() *jwt.Headers

	fosite.Session
}

// JWTSession Container for the JWT session.
type JWTSession struct {
	JWTClaims *jwt.JWTClaims
	JWTHeader *jwt.Headers
	ExpiresAt map[fosite.TokenType]time.Time
	Username  string
	Subject   string
}

func (j *JWTSession) GetJWTClaims() jwt.JWTClaimsContainer {
	_ = "STUB: not implemented"
	return *new(jwt.JWTClaimsContainer)
}

func (j *JWTSession) GetJWTHeader() *jwt.Headers { _ = "STUB: not implemented"; return nil }

func (j *JWTSession) SetExpiresAt(key fosite.TokenType, exp time.Time) {
	_ = "STUB: not implemented"
	return
}

func (j *JWTSession) GetExpiresAt(key fosite.TokenType) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (j *JWTSession) GetUsername() string { _ = "STUB: not implemented"; return "" }

func (j *JWTSession) SetSubject(subject string) { _ = "STUB: not implemented"; return }

func (j *JWTSession) GetSubject() string { _ = "STUB: not implemented"; return "" }

func (j *JWTSession) Clone() fosite.Session { _ = "STUB: not implemented"; return *new(fosite.Session) }

// GetExtraClaims implements ExtraClaimsSession for JWTSession.
// The returned value is a copy of JWTSession claims.
func (s *JWTSession) GetExtraClaims() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// We make a clone so that WithScopeField does not change the original value.
