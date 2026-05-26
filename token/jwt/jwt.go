// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

// Package jwt is able to generate and validate json web tokens.
// Follows https://tools.ietf.org/html/draft-ietf-oauth-json-web-token-32

package jwt

import (
	"context"
	"crypto"

	"github.com/go-jose/go-jose/v3"
)

type Signer interface {
	Generate(ctx context.Context, claims MapClaims, header Mapper) (string, string, error)
	Validate(ctx context.Context, token string) (string, error)
	Hash(ctx context.Context, in []byte) ([]byte, error)
	Decode(ctx context.Context, token string) (*Token, error)
	GetSignature(ctx context.Context, token string) (string, error)
	GetSigningMethodLength(ctx context.Context) int
}

var SHA256HashSize = crypto.SHA256.Size()

type GetPrivateKeyFunc func(ctx context.Context) (interface{}, error)

// DefaultSigner is responsible for generating and validating JWT challenges
type DefaultSigner struct {
	GetPrivateKey GetPrivateKeyFunc
}

// Generate generates a new authorize code or returns an error. set secret
func (j *DefaultSigner) Generate(ctx context.Context, claims MapClaims, header Mapper) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// Validate validates a token and returns its signature or an error if the token is not valid.
func (j *DefaultSigner) Validate(ctx context.Context, token string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Decode will decode a JWT token
func (j *DefaultSigner) Decode(ctx context.Context, token string) (*Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetSignature will return the signature of a token
func (j *DefaultSigner) GetSignature(ctx context.Context, token string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Hash will return a given hash based on the byte input or an error upon fail
func (j *DefaultSigner) Hash(ctx context.Context, in []byte) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil,

		// GetSigningMethodLength will return the length of the signing method
		nil
}

func (j *DefaultSigner) GetSigningMethodLength(ctx context.Context) int {
	_ = "STUB: not implemented"
	return 0
}

func generateToken(claims MapClaims, header Mapper, signingMethod jose.SignatureAlgorithm, privateKey interface{}) (rawToken string, sig string, err error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func decodeToken(token string, verificationKey interface{}) (*Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func validateToken(tokenStr string, verificationKey interface{}) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func getTokenSignature(token string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func hashSHA256(in []byte) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func assign(a, b map[string]interface{}) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}
