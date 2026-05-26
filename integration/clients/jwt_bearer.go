// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"crypto/rsa"
	"io"
	"net/http"

	"github.com/go-jose/go-jose/v3"
	"github.com/go-jose/go-jose/v3/jwt"
)

// #nosec:gosec G101 - False Positive
const jwtBearerGrantType = "urn:ietf:params:oauth:grant-type:jwt-bearer"

type JWTBearer struct {
	tokenURL string
	client   *http.Client

	Signer jose.Signer
}

type Token struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type Header struct {
	Algorithm string `json:"alg"`
	Typ       string `json:"typ"`
	KeyID     string `json:"kid,omitempty"`
}

type JWTBearerPayload struct {
	*jwt.Claims

	PrivateClaims map[string]interface{}
}

func (c *JWTBearer) SetPrivateKey(keyID string, privateKey *rsa.PrivateKey) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *JWTBearer) GetToken(ctx context.Context, payloadData *JWTBearerPayload, scope []string) (*Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *JWTBearer) getRequestBodyReader(assertion string, scope []string) (io.Reader, error) {
	_ = "STUB: not implemented"
	return *new(io.Reader), nil
}

func NewJWTBearer(tokenURL string) *JWTBearer { _ = "STUB: not implemented"; return nil }
