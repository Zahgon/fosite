// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

// ScopeStrategy is a strategy for matching scopes.
type ScopeStrategy func(haystack []string, needle string) bool

func HierarchicScopeStrategy(haystack []string, needle string) bool {
	_ = "STUB: not implemented"
	return false
}

// foo == foo -> true

// picture.read > picture -> false (scope picture includes read, write, ...)

func ExactScopeStrategy(haystack []string, needle string) bool {
	_ = "STUB: not implemented"
	return false
}

func WildcardScopeStrategy(matchers []string, needle string) bool {
	_ = "STUB: not implemented"
	return false
}

// this is the last item and the lengths are different

// pass because this satisfies the requirements
