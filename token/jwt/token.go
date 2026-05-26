// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package jwt

import (
	"github.com/go-jose/go-jose/v3"
	"github.com/go-jose/go-jose/v3/jwt"
)

// Token represets a JWT Token
// This token provide an adaptation to
// transit from [jwt-go](https://github.com/dgrijalva/jwt-go)
// to [go-jose](https://github.com/square/go-jose)
// It provides method signatures compatible with jwt-go but implemented
// using go-json
type Token struct {
	Header map[string]interface{} // The first segment of the token
	Claims MapClaims              // The second segment of the token
	Method jose.SignatureAlgorithm
	valid  bool
}

const (
	SigningMethodNone = jose.SignatureAlgorithm("none")
	// This key should be use to correctly sign and verify alg:none JWT tokens
	UnsafeAllowNoneSignatureType unsafeNoneMagicConstant = "none signing method allowed"

	JWTHeaderType      = jose.HeaderKey("typ")
	JWTHeaderTypeValue = "JWT"
)

type unsafeNoneMagicConstant string

// Valid informs if the token was verified against a given verification key
// and claims are valid
func (t *Token) Valid() bool {
	_ = "STUB: not implemented"

	// Claims is a port from https://github.com/dgrijalva/jwt-go/blob/master/claims.go
	// including its validation methods, which are not available in go-jose library
	//
	// > For a type to be a Claims object, it must just have a Valid method that determines
	// if the token is invalid for any supported reason
	return false
}

type Claims interface {
	Valid() error
}

// NewWithClaims creates an unverified Token with the given claims and signing method
func NewWithClaims(method jose.SignatureAlgorithm, claims MapClaims) *Token {
	_ = "STUB: not implemented"
	return nil
}

func (t *Token) toJoseHeader() map[jose.HeaderKey]interface{} {
	_ = "STUB: not implemented"
	return nil
}

// SignedString provides a compatible `jwt-go` Token.SignedString method
//
// > Get the complete, signed token
func (t *Token) SignedString(k interface{}) (rawToken string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// A explicit conversion from type alias MapClaims
// to map[string]interface{} is required because the
// go-jose CompactSerialize() only support explicit maps
// as claims or structs but not type aliases from maps.

func unsignedToken(t *Token) (string, error) { _ = "STUB: not implemented"; return "", nil }

func newToken(parsedToken *jwt.JSONWebToken, claims MapClaims) (*Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// copy headers

// Parse methods use this callback function to supply
// the key for verification.  The function receives the parsed,
// but unverified Token.  This allows you to use properties in the
// Header of the token (such as `kid`) to identify which key to use.
type Keyfunc func(*Token) (interface{}, error)

func Parse(tokenString string, keyFunc Keyfunc) (*Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Parse, validate, and return a token.
// keyFunc will receive the parsed token and should return the key for validating.
// If everything is kosher, err will be nil
func ParseWithClaims(rawToken string, claims MapClaims, keyFunc Keyfunc) (*Token, error) {
	_ = "STUB: not implemented"
	// Parse the token.
	return nil, nil
}

// fill unverified claims
// This conversion is required because go-jose supports
// only marshalling structs or maps but not alias types from maps
//
// The KeyFunc(*Token) function requires the claims to be set into the
// Token, that is an unverified token, therefore an UnsafeClaimsWithoutVerification is done first
// then with the returned key, the claims gets verified.

// creates an usafe token

// keyFunc was not provided.  short circuiting validation

// Call keyFunc callback to get verification key

// keyFunc returned an error

// To verify signature go-jose requires a pointer to
// public key instead of the public key value.
// The pointer values provides that pointer.
// E.g. transform rsa.PublicKey -> *rsa.PublicKey

// verify signature with returned key

// Validate claims
// This validation is performed to be backwards compatible
// with jwt-go library behavior

// set token as verified and validated

// if underline value of v is not a pointer
// it creates a pointer of it and returns it
func pointer(v interface{}) interface{} { _ = "STUB: not implemented"; return nil }
