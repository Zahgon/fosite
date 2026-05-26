// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package rfc8628

import (
	"context"
	"time"

	"github.com/ory/fosite/handler/oauth2"

	"github.com/ory/fosite"
)

var _ fosite.TokenEndpointHandler = (*DeviceCodeTokenEndpointHandler)(nil)

// DeviceCodeTokenEndpointHandler is a token response handler for
// - the Authorize code grant using the explicit grant type as defined in https://tools.ietf.org/html/rfc6749#section-4.1
// - the Device Authorization Grant as defined in https://www.rfc-editor.org/rfc/rfc8628
type DeviceCodeTokenEndpointHandler struct {
	DeviceRateLimitStrategy DeviceRateLimitStrategy
	DeviceCodeStrategy      DeviceCodeStrategy
	UserCodeStrategy        UserCodeStrategy
	CoreStorage             RFC8628CoreStorage

	AccessTokenStrategy    oauth2.AccessTokenStrategy
	RefreshTokenStrategy   oauth2.RefreshTokenStrategy
	TokenRevocationStorage oauth2.TokenRevocationStorage
	Config                 interface {
		fosite.AccessTokenLifespanProvider
		fosite.RefreshTokenLifespanProvider
		fosite.RefreshTokenScopesProvider
	}
}

func (c *DeviceCodeTokenEndpointHandler) CanSkipClientAuth(ctx context.Context, requester fosite.AccessRequester) bool {
	_ = "STUB: not implemented"
	return false
}

func (c *DeviceCodeTokenEndpointHandler) CanHandleTokenEndpointRequest(ctx context.Context, requester fosite.AccessRequester) bool {
	_ = "STUB: not implemented"
	return false
}

func (v DeviceCodeTokenEndpointHandler) CanHandleRequest(requester fosite.AccessRequester) bool {
	_ = "STUB: not implemented"
	return false
}

func (c *DeviceCodeTokenEndpointHandler) PopulateTokenEndpointResponse(ctx context.Context, requester fosite.AccessRequester, responder fosite.AccessResponder) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *DeviceCodeTokenEndpointHandler) HandleTokenEndpointRequest(ctx context.Context, requester fosite.AccessRequester) error {
	_ = "STUB: not implemented"
	return nil
}

// Override scopes

// Override audiences

// The authorization server MUST ensure that
// the authorization code was issued to the authenticated confidential client,
// or if the client is public, ensure that the code was issued to "client_id" in the request

// Checking of POST client_id skipped, because
// if the client type is confidential or the client was issued client credentials (or assigned other authentication requirements),
// the client MUST authenticate with the authorization server as described in Section 3.2.1.

func (c *DeviceCodeTokenEndpointHandler) canIssueRefreshToken(ctx context.Context, requester fosite.Requester) bool {
	_ = "STUB: not implemented"
	return false
}

// Require one of the refresh token scopes, if set.

// Do not issue a refresh token to clients that cannot use the refresh token grant type.

func (c *DeviceCodeTokenEndpointHandler) revokeTokens(ctx context.Context, reqId string) error {
	_ = "STUB: not implemented"
	return nil
}

func (c DeviceCodeTokenEndpointHandler) deviceCode(ctx context.Context, requester fosite.AccessRequester) (code string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (c DeviceCodeTokenEndpointHandler) validateCode(ctx context.Context, requester fosite.Requester, code string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s DeviceCodeTokenEndpointHandler) session(ctx context.Context, requester fosite.AccessRequester, codeSignature string) (fosite.DeviceRequester, error) {
	_ = "STUB: not implemented"
	return *new(fosite.DeviceRequester), nil
}

func (v DeviceCodeTokenEndpointHandler) validateGrantTypes(requester fosite.AccessRequester) error {
	_ = "STUB: not implemented"
	return nil
}

func (v DeviceCodeTokenEndpointHandler) getGrantType(requester fosite.AccessRequester) fosite.GrantType {
	_ = "STUB: not implemented"
	return *new(fosite.GrantType)
}

func getExpiresIn(r fosite.Requester, key fosite.TokenType, defaultLifespan time.Duration, now time.Time) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}
