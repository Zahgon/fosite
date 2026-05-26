// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package openid

import (
	"context"

	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
)

var defaultPrompts = []string{"login", "none", "consent", "select_account"}

type openIDConnectRequestValidatorConfigProvider interface {
	fosite.RedirectSecureCheckerProvider
	fosite.AllowedPromptsProvider
}

type OpenIDConnectRequestValidator struct {
	Strategy jwt.Signer
	Config   openIDConnectRequestValidatorConfigProvider
}

func NewOpenIDConnectRequestValidator(strategy jwt.Signer, config openIDConnectRequestValidatorConfigProvider) *OpenIDConnectRequestValidator {
	_ = "STUB: not implemented"
	return nil
}

func (v *OpenIDConnectRequestValidator) ValidatePrompt(ctx context.Context, req fosite.AuthorizeRequester) error {
	_ = "STUB: not implemented"
	// prompt is case sensitive!
	return nil
}

// Threat: Malicious Client Obtains Existing Authorization by Fraud
// https://tools.ietf.org/html/rfc6819#section-4.2.3
//
//  Authorization servers should not automatically process repeat
//  authorizations to public clients unless the client is validated
//  using a pre-registered redirect URI

// Client Impersonation
// https://tools.ietf.org/html/rfc8252#section-8.6#
//
//  As stated in Section 10.2 of OAuth 2.0 [RFC6749], the authorization
//  server SHOULD NOT process authorization requests automatically
//  without user consent or interaction, except when the identity of the
//  client can be assured.  This includes the case where the user has
//  previously approved an authorization request for a given client id --
//  unless the identity of the client can be proven, the request SHOULD
//  be processed as if no previous request had been approved.

// If this parameter contains none with any other value, an error is returned.

// Adds a bit of wiggle room for timing issues

// !claims.AuthTime.Truncate(time.Second).Equal(claims.RequestedAt) && claims.AuthTime.Truncate(time.Second).Before(claims.RequestedAt) {

// Expired tokens are ok

func isWhitelisted(items []string, whiteList []string) bool {
	_ = "STUB: not implemented"
	return false
}
