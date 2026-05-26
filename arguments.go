// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

type Arguments []string

// Matches performs an case-insensitive, out-of-order check that the items
// provided exist and equal all of the args in arguments.
// Note:
//   - Providing a list that includes duplicate string-case items will return not
//     matched.
func (r Arguments) Matches(items ...string) bool { _ = "STUB: not implemented"; return false }

// Has checks, in a case-insensitive manner, that all of the items
// provided exists in arguments.
func (r Arguments) Has(items ...string) bool { _ = "STUB: not implemented"; return false }

// HasOneOf checks, in a case-insensitive manner, that one of the items
// provided exists in arguments.
func (r Arguments) HasOneOf(items ...string) bool { _ = "STUB: not implemented"; return false }

// Deprecated: Use ExactOne, Matches or MatchesExact
func (r Arguments) Exact(name string) bool { _ = "STUB: not implemented"; return false }

// ExactOne checks, by string case, that a single argument equals the provided
// string.
func (r Arguments) ExactOne(name string) bool { _ = "STUB: not implemented"; return false }

// MatchesExact checks, by order and string case, that the items provided equal
// those in arguments.
func (r Arguments) MatchesExact(items ...string) bool { _ = "STUB: not implemented"; return false }
