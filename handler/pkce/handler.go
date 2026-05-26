// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package pkce

import (
	"context"
	"regexp"

	"github.com/ory/fosite"
	"github.com/ory/fosite/handler/oauth2"
)

var _ fosite.TokenEndpointHandler = (*Handler)(nil)

type Handler struct {
	AuthorizeCodeStrategy oauth2.AuthorizeCodeStrategy
	Storage               PKCERequestStorage
	Config                interface {
		fosite.EnforcePKCEProvider
		fosite.EnforcePKCEForPublicClientsProvider
		fosite.EnablePKCEPlainChallengeMethodProvider
	}
}

var _ fosite.TokenEndpointHandler = (*Handler)(nil)

var verifierWrongFormat = regexp.MustCompile("[^\\w\\.\\-~]")

func (c *Handler) HandleAuthorizeEndpointRequest(ctx context.Context, ar fosite.AuthorizeRequester, resp fosite.AuthorizeResponder) error {
	_ = "STUB: not implemented"
	// This let's us define multiple response types, for example open id connect's id_token
	return nil
}

// We don't need a session if it's not enforced and the PKCE parameters are not provided by the client.

func (c *Handler) validate(ctx context.Context, challenge, method string, client fosite.Client) error {
	_ = "STUB: not implemented"
	return nil

	// If the server requires Proof Key for Code Exchange (PKCE) by OAuth
	// clients and the client does not send the "code_challenge" in
	// the request, the authorization endpoint MUST return the authorization
	// error response with the "error" value set to "invalid_request".  The
	// "error_description" or the response of "error_uri" SHOULD explain the
	// nature of error, e.g., code challenge required.
}

// If the server supporting PKCE does not support the requested
// transformation, the authorization endpoint MUST return the
// authorization error response with "error" value set to
// "invalid_request".  The "error_description" or the response of
// "error_uri" SHOULD explain the nature of error, e.g., transform
// algorithm not supported.

func (c *Handler) validateNoPKCE(ctx context.Context, client fosite.Client) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Handler) HandleTokenEndpointRequest(ctx context.Context, request fosite.AccessRequester) error {
	_ = "STUB: not implemented"
	return nil
}

// code_verifier
// REQUIRED.  Code verifier
//
// The "code_challenge_method" is bound to the Authorization Code when
// the Authorization Code is issued.  That is the method that the token
// endpoint MUST use to verify the "code_verifier".

// NOTE: The code verifier SHOULD have enough entropy to make it
// 	impractical to guess the value.  It is RECOMMENDED that the output of
// 	a suitable random number generator be used to create a 32-octet
// 	sequence.  The octet sequence is then base64url-encoded to produce a
// 	43-octet URL safe string to use as the code verifier.

// Validation

// Upon receipt of the request at the token endpoint, the server
// verifies it by calculating the code challenge from the received
// "code_verifier" and comparing it with the previously associated
// "code_challenge", after first transforming it according to the
// "code_challenge_method" method specified by the client.
//
// 	If the "code_challenge_method" from Section 4.3 was "S256", the
// received "code_verifier" is hashed by SHA-256, base64url-encoded, and
// then compared to the "code_challenge", i.e.:
//
// BASE64URL-ENCODE(SHA256(ASCII(code_verifier))) == code_challenge
//
// If the "code_challenge_method" from Section 4.3 was "plain", they are
// compared directly, i.e.:
//
// code_verifier == code_challenge.
//
// 	If the values are equal, the token endpoint MUST continue processing
// as normal (as defined by OAuth 2.0 [RFC6749]).  If the values are not
// equal, an error response indicating "invalid_grant" as described in
// Section 5.2 of [RFC6749] MUST be returned.

func (c *Handler) PopulateTokenEndpointResponse(ctx context.Context, requester fosite.AccessRequester, responder fosite.AccessResponder) error {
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
	// Value MUST be set to "authorization_code"
	return false
}
