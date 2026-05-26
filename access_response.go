// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"time"
)

func NewAccessResponse() *AccessResponse { _ = "STUB: not implemented"; return nil }

type AccessResponse struct {
	Extra       map[string]interface{}
	AccessToken string
	TokenType   string
}

func (a *AccessResponse) SetScopes(scopes Arguments) { _ = "STUB: not implemented"; return }

func (a *AccessResponse) SetExpiresIn(expiresIn time.Duration) { _ = "STUB: not implemented"; return }

func (a *AccessResponse) SetExtra(key string, value interface{}) { _ = "STUB: not implemented"; return }

func (a *AccessResponse) GetExtra(key string) interface{} { _ = "STUB: not implemented"; return nil }

func (a *AccessResponse) SetAccessToken(token string) { _ = "STUB: not implemented"; return }

func (a *AccessResponse) SetTokenType(name string) { _ = "STUB: not implemented"; return }

func (a *AccessResponse) GetAccessToken() string { _ = "STUB: not implemented"; return "" }

func (a *AccessResponse) GetTokenType() string { _ = "STUB: not implemented"; return "" }

func (a *AccessResponse) ToMap() map[string]interface{} { _ = "STUB: not implemented"; return nil }
