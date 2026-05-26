// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package rfc7523

import (
	"context"

	"github.com/ory/fosite/handler/oauth2"

	"github.com/go-jose/go-jose/v3"
	"github.com/go-jose/go-jose/v3/jwt"

	"github.com/ory/fosite"
)

// #nosec:gosec G101 - False Positive
const grantTypeJWTBearer = "urn:ietf:params:oauth:grant-type:jwt-bearer"

type Handler struct {
	Storage RFC7523KeyStorage

	Config interface {
		fosite.AccessTokenLifespanProvider
		fosite.TokenURLProvider
		fosite.GrantTypeJWTBearerCanSkipClientAuthProvider
		fosite.GrantTypeJWTBearerIDOptionalProvider
		fosite.GrantTypeJWTBearerIssuedDateOptionalProvider
		fosite.GetJWTMaxDurationProvider
		fosite.AudienceStrategyProvider
		fosite.ScopeStrategyProvider
	}

	*oauth2.HandleHelper
}

var _ fosite.TokenEndpointHandler = (*Handler)(nil)

// HandleTokenEndpointRequest implements https://tools.ietf.org/html/rfc6749#section-4.1.3 (everything) and
// https://tools.ietf.org/html/rfc7523#section-2.1 (everything)
func (c *Handler) HandleTokenEndpointRequest(ctx context.Context, request fosite.AccessRequester) error {
	_ = "STUB: not implemented"
	return nil
}

// Check fo required claims in token, so we can later find public key based on them.

func (c *Handler) PopulateTokenEndpointResponse(ctx context.Context, request fosite.AccessRequester, response fosite.AccessResponder) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Handler) CanSkipClientAuth(ctx context.Context, requester fosite.AccessRequester) bool {
	_ = "STUB: not implemented"
	return false
}

func (c *Handler) CanHandleTokenEndpointRequest(ctx context.Context, requester fosite.AccessRequester) bool {
	_ = "STUB: not implemented"
	// grant_type REQUIRED.
	// Value MUST be set to "urn:ietf:params:oauth:grant-type:jwt-bearer"
	return false
}

func (c *Handler) CheckRequest(ctx context.Context, request fosite.AccessRequester) error {
	_ = "STUB: not implemented"
	return nil
}

// Client Authentication is optional:
//
// Authentication of the client is optional, as described in
//   Section 3.2.1 of OAuth 2.0 [RFC6749] and consequently, the
//   "client_id" is only needed when a form of client authentication that
//   relies on the parameter is used.

// if client is authenticated, check grant types

func (c *Handler) validateTokenPreRequisites(token *jwt.JSONWebToken) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Handler) findPublicKeyForToken(ctx context.Context, token *jwt.JSONWebToken) (*jose.JSONWebKey, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Handler) validateTokenClaims(ctx context.Context, claims jwt.Claims, key *jose.JSONWebKey) error {
	_ = "STUB: not implemented"
	return nil
}

func audienceMatchesTokenURLs(claims jwt.Claims, tokenURLs []string) bool {
	_ = "STUB: not implemented"
	return false
}

type extendedSession interface {
	Session
	fosite.Session
}

func (c *Handler) getSessionFromRequest(requester fosite.AccessRequester) (extendedSession, error) {
	_ = "STUB: not implemented"
	return *new(extendedSession), nil
}
