// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package jwt

// Headers is the jwt headers
type Headers struct {
	Extra map[string]interface{} `json:"extra"`
}

func NewHeaders() *Headers { _ = "STUB: not implemented"; return nil }

// ToMap will transform the headers to a map structure
func (h *Headers) ToMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// filter known values from extra.

// Add will add a key-value pair to the extra field
func (h *Headers) Add(key string, value interface{}) { _ = "STUB: not implemented"; return }

// Get will get a value from the extra field based on a given key
func (h *Headers) Get(key string) interface{} { _ = "STUB: not implemented"; return nil }

// ToMapClaims will return a jwt-go MapClaims representation
func (h Headers) ToMapClaims() MapClaims { _ = "STUB: not implemented"; return *new(MapClaims) }
