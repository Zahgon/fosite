// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package rfc8628

import (
	"context"

	"github.com/ory/fosite"
	enigma "github.com/ory/fosite/token/hmac"
)

// DefaultDeviceStrategy implements the default device strategy
type DefaultDeviceStrategy struct {
	Enigma *enigma.HMACStrategy
	Config interface {
		fosite.DeviceProvider
		fosite.DeviceAndUserCodeLifespanProvider
		fosite.UserCodeProvider
	}
}

var _ RFC8628CodeStrategy = (*DefaultDeviceStrategy)(nil)

// GenerateUserCode generates a user_code
func (h *DefaultDeviceStrategy) GenerateUserCode(ctx context.Context) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// UserCodeSignature generates a user_code signature
func (h *DefaultDeviceStrategy) UserCodeSignature(ctx context.Context, token string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// ValidateUserCode validates a user_code
// This function only checks if the device request session is active as we cannot verify the authenticity of the token.
// Unlike other tokens, the user_code is of limited length, which means that we cannot include the HMAC signature in the token itself.
// The only way to check the validity of the user_code is to check if its signature is stored in storage.
func (h *DefaultDeviceStrategy) ValidateUserCode(ctx context.Context, r fosite.DeviceRequester, code string) error {
	_ = "STUB: not implemented"
	return nil
}

// GenerateDeviceCode generates a device_code
func (h *DefaultDeviceStrategy) GenerateDeviceCode(ctx context.Context) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// DeviceCodeSignature generates a device_code signature
func (h *DefaultDeviceStrategy) DeviceCodeSignature(ctx context.Context, token string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// ValidateDeviceCode validates a device_code
func (h *DefaultDeviceStrategy) ValidateDeviceCode(ctx context.Context, r fosite.DeviceRequester, code string) error {
	_ = "STUB: not implemented"
	return nil
}

// ShouldRateLimit is used to decide whether a request should be rate-limited
func (h *DefaultDeviceStrategy) ShouldRateLimit(context context.Context, code string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
