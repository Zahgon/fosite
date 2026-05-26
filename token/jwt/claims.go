// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package jwt

import "time"

// Mapper is the interface used internally to map key-value pairs
type Mapper interface {
	ToMap() map[string]interface{}
	Add(key string, value interface{})
	Get(key string) interface{}
}

// ToString will return a string representation of a map
func ToString(i interface{}) string { _ = "STUB: not implemented"; return "" }

// ToTime will try to convert a given input to a time.Time structure
func ToTime(i interface{}) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Filter will filter out elements based on keys in a given input map na key-slice
func Filter(elements map[string]interface{}, keys ...string) map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}

// Copy will copy all elements in a map and return a new representational map
func Copy(elements map[string]interface{}) (result map[string]interface{}) {
	_ = "STUB: not implemented"
	return nil
}
