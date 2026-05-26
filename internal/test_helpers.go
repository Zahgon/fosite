// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"io"
	"net/url"
	"testing"
	"time"

	"golang.org/x/net/html"
	goauth "golang.org/x/oauth2"

	"github.com/ory/fosite"
)

func ptr(d time.Duration) *time.Duration { _ = "STUB: not implemented"; return nil }

var TestLifespans fosite.ClientLifespanConfig = fosite.ClientLifespanConfig{
	AuthorizationCodeGrantAccessTokenLifespan:  ptr(31 * time.Hour),
	AuthorizationCodeGrantIDTokenLifespan:      ptr(32 * time.Hour),
	AuthorizationCodeGrantRefreshTokenLifespan: ptr(33 * time.Hour),
	ClientCredentialsGrantAccessTokenLifespan:  ptr(34 * time.Hour),
	ImplicitGrantAccessTokenLifespan:           ptr(35 * time.Hour),
	ImplicitGrantIDTokenLifespan:               ptr(36 * time.Hour),
	JwtBearerGrantAccessTokenLifespan:          ptr(37 * time.Hour),
	PasswordGrantAccessTokenLifespan:           ptr(38 * time.Hour),
	PasswordGrantRefreshTokenLifespan:          ptr(39 * time.Hour),
	RefreshTokenGrantIDTokenLifespan:           ptr(40 * time.Hour),
	RefreshTokenGrantAccessTokenLifespan:       ptr(41 * time.Hour),
	RefreshTokenGrantRefreshTokenLifespan:      ptr(42 * time.Hour),
}

func RequireEqualDuration(t *testing.T, expected time.Duration, actual time.Duration, precision time.Duration) {
	_ = "STUB: not implemented"
	return
}

func RequireEqualTime(t *testing.T, expected time.Time, actual time.Time, precision time.Duration) {
	_ = "STUB: not implemented"
	return
}

func ExtractJwtExpClaim(t *testing.T, token string) *time.Time {
	_ = "STUB: not implemented"
	return nil
}

func ParseFormPostResponse(redirectURL string, resp io.ReadCloser) (authorizationCode, stateFromServer, iDToken string, token goauth.Token, customParameters url.Values, rFC6749Error map[string]string, err error) {
	_ = "STUB: not implemented"
	return "", "", "", *new(goauth.Token), *new(url.Values), nil, nil
}

//doc>html>body

func getNextNoneTextNode(node *html.Node) *html.Node { _ = "STUB: not implemented"; return nil }

func findBody(node *html.Node) *html.Node { _ = "STUB: not implemented"; return nil }
