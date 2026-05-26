// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

// StringInSlice returns true if needle exists in haystack
func StringInSlice(needle string, haystack []string) bool { _ = "STUB: not implemented"; return false }

func RemoveEmpty(args []string) (ret []string) { _ = "STUB: not implemented"; return nil }

// EscapeJSONString does a poor man's JSON encoding. Useful when we do not want to use full JSON encoding
// because we just had an error doing the JSON encoding. The characters that MUST be escaped: quotation mark,
// reverse solidus, and the control characters (U+0000 through U+001F).
// See: https://tools.ietf.org/html/std90#section-7
func EscapeJSONString(str string) string {
	_ = "STUB: not implemented"
	// Escape reverse solidus.
	return ""
}

// Escape control characters.

// Escape quotation mark.
