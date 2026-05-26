// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oauth2

import (
	"context"

	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
)

// DefaultJWTStrategy is a JWT RS256 strategy.
type DefaultJWTStrategy struct {
	jwt.Signer
	HMACSHAStrategy CoreStrategy
	Config          interface {
		fosite.AccessTokenIssuerProvider
		fosite.JWTScopeFieldProvider
	}
}

func (h DefaultJWTStrategy) signature(token string) string { _ = "STUB: not implemented"; return "" }

func (h DefaultJWTStrategy) AccessTokenSignature(ctx context.Context, token string) string {
	_ = "STUB: not implemented"
	return ""
}

func (h *DefaultJWTStrategy) GenerateAccessToken(ctx context.Context, requester fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *DefaultJWTStrategy) ValidateAccessToken(ctx context.Context, _ fosite.Requester, token string) error {
	_ = "STUB: not implemented"
	return nil
}

func (h DefaultJWTStrategy) RefreshTokenSignature(ctx context.Context, token string) string {
	_ = "STUB: not implemented"
	return ""
}

func (h DefaultJWTStrategy) AuthorizeCodeSignature(ctx context.Context, token string) string {
	_ = "STUB: not implemented"
	return ""
}

func (h *DefaultJWTStrategy) GenerateRefreshToken(ctx context.Context, req fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *DefaultJWTStrategy) ValidateRefreshToken(ctx context.Context, req fosite.Requester, token string) error {
	_ = "STUB: not implemented"
	return nil
}

func (h *DefaultJWTStrategy) GenerateAuthorizeCode(ctx context.Context, req fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *DefaultJWTStrategy) ValidateAuthorizeCode(ctx context.Context, req fosite.Requester, token string) error {
	_ = "STUB: not implemented"
	return nil
}

func validate(ctx context.Context, jwtStrategy jwt.Signer, token string) (t *jwt.Token, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func toRFCErr(v *jwt.ValidationError) *fosite.RFC6749Error { _ = "STUB: not implemented"; return nil }

func (h *DefaultJWTStrategy) generate(ctx context.Context, tokenType fosite.TokenType, requester fosite.Requester) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}
