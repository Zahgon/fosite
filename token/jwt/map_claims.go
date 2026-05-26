// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package jwt

import (
	"time"
)

var TimeFunc = time.Now

// MapClaims provides backwards compatible validations not available in `go-jose`.
// It was taken from [here](https://raw.githubusercontent.com/form3tech-oss/jwt-go/master/map_claims.go).
//
// Claims type that uses the map[string]interface{} for JSON decoding
// This is the default claims type if you don't supply one
type MapClaims map[string]interface{}

// Compares the aud claim against cmp.
// If required is false, this method will return true if the value matches or is unset
func (m MapClaims) VerifyAudience(cmp string, req bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Compares the exp claim against cmp.
// If required is false, this method will return true if the value matches or is unset
func (m MapClaims) VerifyExpiresAt(cmp int64, req bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Compares the iat claim against cmp.
// If required is false, this method will return true if the value matches or is unset
func (m MapClaims) VerifyIssuedAt(cmp int64, req bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Compares the iss claim against cmp.
// If required is false, this method will return true if the value matches or is unset
func (m MapClaims) VerifyIssuer(cmp string, req bool) bool { _ = "STUB: not implemented"; return false }

// Compares the nbf claim against cmp.
// If required is false, this method will return true if the value matches or is unset
func (m MapClaims) VerifyNotBefore(cmp int64, req bool) bool {
	_ = "STUB: not implemented"
	return false
}

func (m MapClaims) toInt64(claim string) (int64, bool) { _ = "STUB: not implemented"; return 0, false }

// Validates time based claims "exp, iat, nbf".
// There is no accounting for clock skew.
// As well, if any of the above claims are not in the token, it will still
// be considered a valid claim.
func (m MapClaims) Valid() error { _ = "STUB: not implemented"; return nil }

func (m MapClaims) UnmarshalJSON(b []byte) error {
	_ = "STUB: not implemented"
	// This custom unmarshal allows to configure the
	// go-jose decoding settings since there is no other way
	// see https://github.com/square/go-jose/issues/353.
	// If issue is closed with a better solution
	// this custom Unmarshal method can be removed
	return nil
}

func verifyAud(aud []string, cmp string, required bool) bool {
	_ = "STUB: not implemented"
	return false
}

func verifyExp(exp int64, now int64, required bool) bool { _ = "STUB: not implemented"; return false }

func verifyIat(iat int64, now int64, required bool) bool { _ = "STUB: not implemented"; return false }

func verifyIss(iss string, cmp string, required bool) bool { _ = "STUB: not implemented"; return false }

func verifyNbf(nbf int64, now int64, required bool) bool { _ = "STUB: not implemented"; return false }
