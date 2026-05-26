// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package gen

import (
	"crypto/ecdsa"
	"crypto/rsa"
)

func MustRSAKey() *rsa.PrivateKey {
	_ = "STUB: not implemented"
	// #nosec
	return nil
}

func MustES256Key() *ecdsa.PrivateKey { _ = "STUB: not implemented"; return nil }

func MustES521Key() *ecdsa.PrivateKey { _ = "STUB: not implemented"; return nil }
