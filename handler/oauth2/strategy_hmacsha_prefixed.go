// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oauth2

import (
	"context"

	enigma "github.com/ory/fosite/token/hmac"

	"github.com/ory/fosite"
)

var _ CoreStrategy = (*HMACSHAStrategy)(nil)

type HMACSHAStrategy struct {
	*HMACSHAStrategyUnPrefixed
}

func NewHMACSHAStrategy(
	enigma *enigma.HMACStrategy,
	config LifespanConfigProvider,
) *HMACSHAStrategy {
	_ = "STUB: not implemented"
	return nil
}

func (h *HMACSHAStrategy) getPrefix(part string) string { _ = "STUB: not implemented"; return "" }

func (h *HMACSHAStrategy) trimPrefix(token, part string) string {
	_ = "STUB: not implemented"
	return ""
}

func (h *HMACSHAStrategy) setPrefix(token, part string) string {
	_ = "STUB: not implemented"
	return ""
}

func (h *HMACSHAStrategy) GenerateAccessToken(ctx context.Context, r fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *HMACSHAStrategy) ValidateAccessToken(ctx context.Context, r fosite.Requester, token string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (h *HMACSHAStrategy) GenerateRefreshToken(ctx context.Context, r fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *HMACSHAStrategy) ValidateRefreshToken(ctx context.Context, r fosite.Requester, token string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (h *HMACSHAStrategy) GenerateAuthorizeCode(ctx context.Context, r fosite.Requester) (token string, signature string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (h *HMACSHAStrategy) ValidateAuthorizeCode(ctx context.Context, r fosite.Requester, token string) (err error) {
	_ = "STUB: not implemented"
	return nil
}
