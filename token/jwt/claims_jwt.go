// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package jwt

import (
	"time"
)

// Enum for different types of scope encoding.
type JWTScopeFieldEnum int

const (
	JWTScopeFieldUnset JWTScopeFieldEnum = iota
	JWTScopeFieldList
	JWTScopeFieldString
	JWTScopeFieldBoth
)

type JWTClaimsDefaults struct {
	ExpiresAt time.Time
	IssuedAt  time.Time
	Issuer    string
	Scope     []string
}

type JWTClaimsContainer interface {
	// With returns a copy of itself with expiresAt, scope, audience set to the given values.
	With(expiry time.Time, scope, audience []string) JWTClaimsContainer

	// WithDefaults returns a copy of itself with issuedAt and issuer set to the given default values. If those
	// values are already set in the claims, they will not be updated.
	WithDefaults(iat time.Time, issuer string) JWTClaimsContainer

	// WithScopeField configures how a scope field should be represented in JWT.
	WithScopeField(scopeField JWTScopeFieldEnum) JWTClaimsContainer

	// ToMapClaims returns the claims as a github.com/dgrijalva/jwt-go.MapClaims type.
	ToMapClaims() MapClaims
}

// JWTClaims represent a token's claims.
type JWTClaims struct {
	Subject    string
	Issuer     string
	Audience   []string
	JTI        string
	IssuedAt   time.Time
	NotBefore  time.Time
	ExpiresAt  time.Time
	Scope      []string
	Extra      map[string]interface{}
	ScopeField JWTScopeFieldEnum
}

func (c *JWTClaims) With(expiry time.Time, scope, audience []string) JWTClaimsContainer {
	_ = "STUB: not implemented"
	return *new(JWTClaimsContainer)
}

func (c *JWTClaims) WithDefaults(iat time.Time, issuer string) JWTClaimsContainer {
	_ = "STUB: not implemented"
	return *new(JWTClaimsContainer)
}

func (c *JWTClaims) WithScopeField(scopeField JWTScopeFieldEnum) JWTClaimsContainer {
	_ = "STUB: not implemented"
	return *new(JWTClaimsContainer)
}

// ToMap will transform the headers to a map structure
func (c *JWTClaims) ToMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// ScopeField default (when value is JWTScopeFieldUnset) is the list for backwards compatibility with old versions of fosite.

// FromMap will set the claims based on a mapping
func (c *JWTClaims) FromMap(m map[string]interface{}) { _ = "STUB: not implemented"; return }

func toTime(v interface{}, def time.Time) (t time.Time) {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// Add will add a key-value pair to the extra field
func (c *JWTClaims) Add(key string, value interface{}) { _ = "STUB: not implemented"; return }

// Get will get a value from the extra field based on a given key
func (c JWTClaims) Get(key string) interface{} { _ = "STUB: not implemented"; return nil }

// ToMapClaims will return a jwt-go MapClaims representation
func (c JWTClaims) ToMapClaims() MapClaims {
	_ = "STUB: not implemented"

	// FromMapClaims will populate claims from a jwt-go MapClaims representation
	return *new(MapClaims)
}

func (c *JWTClaims) FromMapClaims(mc MapClaims) { _ = "STUB: not implemented"; return }
