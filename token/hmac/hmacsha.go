// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

// Package hmac is the default implementation for generating and validating challenges. It uses SHA-512/256 to
// generate and validate challenges.

package hmac

import (
	"context"
	"encoding/base64"
	"sync"

	"github.com/ory/fosite"
)

type HMACStrategyConfigurator interface {
	fosite.TokenEntropyProvider
	fosite.GlobalSecretProvider
	fosite.RotatedGlobalSecretsProvider
	fosite.HMACHashingProvider
}

// HMACStrategy is responsible for generating and validating challenges.
type HMACStrategy struct {
	sync.Mutex
	Config HMACStrategyConfigurator
}

const (
	minimumEntropy      = 32
	minimumSecretLength = 32
)

var b64 = base64.URLEncoding.WithPadding(base64.NoPadding)

// Generate generates a token and a matching signature or returns an error.
// This method implements rfc6819 Section 5.1.4.2.2: Use High Entropy for Secrets.
func (c *HMACStrategy) Generate(ctx context.Context) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// When creating tokens not intended for usage by human users (e.g.,
// client secrets or token handles), the authorization server should
// include a reasonable level of entropy in order to mitigate the risk
// of guessing attacks. The token value should be >=128 bits long and
// constructed from a cryptographically strong random or pseudo-random
// number sequence (see [RFC4086] for best current practice) generated
// by the authorization server.

// Validate validates a token and returns its signature or an error if the token is not valid.
func (c *HMACStrategy) Validate(ctx context.Context, token string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Continue to the next key. The error will be returned if it is the last key.

func (c *HMACStrategy) validate(ctx context.Context, secret []byte, token string) error {
	_ = "STUB: not implemented"
	return nil
}

// Hash is invalid

func (*HMACStrategy) Signature(token string) string { _ = "STUB: not implemented"; return "" }

// GenerateHMACForString returns an HMAC for a string
func (c *HMACStrategy) GenerateHMACForString(ctx context.Context, text string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (c *HMACStrategy) generateHMAC(ctx context.Context, data []byte, key *[32]byte) []byte {
	_ = "STUB: not implemented"
	return nil
}

// sha512.digest.Write() always returns nil for err, the panic should never happen
