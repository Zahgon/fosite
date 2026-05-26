// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package openid

import (
	"context"
	"time"

	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
)

const defaultExpiryTime = time.Hour

type Session interface {
	// IDTokenClaims returns a pointer to claims which will be modified in-place by handlers.
	// Session should store this pointer and return always the same pointer.
	IDTokenClaims() *jwt.IDTokenClaims
	// IDTokenHeaders returns a pointer to header values which will be modified in-place by handlers.
	// Session should store this pointer and return always the same pointer.
	IDTokenHeaders() *jwt.Headers

	fosite.Session
}

// IDTokenSession is a session container for the id token
type DefaultSession struct {
	Claims    *jwt.IDTokenClaims             `json:"id_token_claims"`
	Headers   *jwt.Headers                   `json:"headers"`
	ExpiresAt map[fosite.TokenType]time.Time `json:"expires_at"`
	Username  string                         `json:"username,omitempty"`
	Subject   string                         `json:"subject,omitempty"`
}

func NewDefaultSession() *DefaultSession { _ = "STUB: not implemented"; return nil }

func (s *DefaultSession) Clone() fosite.Session {
	_ = "STUB: not implemented"
	return *new(fosite.Session)
}

func (s *DefaultSession) SetExpiresAt(key fosite.TokenType, exp time.Time) {
	_ = "STUB: not implemented"
	return
}

func (s *DefaultSession) GetExpiresAt(key fosite.TokenType) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (s *DefaultSession) GetUsername() string { _ = "STUB: not implemented"; return "" }

func (s *DefaultSession) SetSubject(subject string) { _ = "STUB: not implemented"; return }

func (s *DefaultSession) GetSubject() string { _ = "STUB: not implemented"; return "" }

func (s *DefaultSession) IDTokenHeaders() *jwt.Headers { _ = "STUB: not implemented"; return nil }

func (s *DefaultSession) IDTokenClaims() *jwt.IDTokenClaims { _ = "STUB: not implemented"; return nil }

type DefaultStrategy struct {
	jwt.Signer

	Config interface {
		fosite.IDTokenIssuerProvider
		fosite.IDTokenLifespanProvider
		fosite.MinParameterEntropyProvider
	}
}

// GenerateIDToken returns a JWT string.
//
// lifespan is ignored if requester.GetSession().IDTokenClaims().ExpiresAt is not zero.
func (h DefaultStrategy) GenerateIDToken(ctx context.Context, lifespan time.Duration, requester fosite.Requester) (token string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Adds a bit of wiggle room for timing issues

// If acr_values was requested but no acr value was provided in the ID token, fall back to level 0 which means least
// confidence in authentication.

// Expired ID Tokens are allowed as values to id_token_hint

// OPTIONAL. String value used to associate a Client session with an ID Token, and to mitigate replay attacks.

// We're assuming that using less then, by default, 8 characters for the state can not be considered "unguessable"
