// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"context"
)

const DefaultBCryptWorkFactor = 12

// BCrypt implements the Hasher interface by using BCrypt.
type BCrypt struct {
	Config interface {
		BCryptCostProvider
	}
}

func (b *BCrypt) Hash(ctx context.Context, data []byte) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *BCrypt) Compare(ctx context.Context, hash, data []byte) error {
	_ = "STUB: not implemented"
	return nil
}
