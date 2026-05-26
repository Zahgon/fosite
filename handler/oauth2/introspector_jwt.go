// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oauth2

import (
	"context"

	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
)

type StatelessJWTValidator struct {
	jwt.Signer
	Config interface {
		fosite.ScopeStrategyProvider
	}
}

// AccessTokenJWTToRequest tries to reconstruct fosite.Request from a JWT.
func AccessTokenJWTToRequest(token *jwt.Token) fosite.Requester {
	_ = "STUB: not implemented"
	return *new(fosite.Requester)
}

// We do not really know which scopes were requested, so we set them to granted.

// We do not really know which audiences were requested, so we set them to granted.

func (v *StatelessJWTValidator) IntrospectToken(ctx context.Context, token string, tokenUse fosite.TokenUse, accessRequest fosite.AccessRequester, scopes []string) (fosite.TokenUse, error) {
	_ = "STUB: not implemented"
	return *new(fosite.TokenUse), nil
}

// TODO: From here we assume it is an access token, but how do we know it is really and that is not an ID token?
