// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"net/http"
	"net/url"
)

// AuthorizeResponse is an implementation of AuthorizeResponder
type AuthorizeResponse struct {
	Header     http.Header
	Parameters url.Values
	code       string
}

func NewAuthorizeResponse() *AuthorizeResponse { _ = "STUB: not implemented"; return nil }

func (a *AuthorizeResponse) GetCode() string { _ = "STUB: not implemented"; return "" }

func (a *AuthorizeResponse) GetHeader() http.Header {
	_ = "STUB: not implemented"
	return *new(http.Header)
}

func (a *AuthorizeResponse) AddHeader(key, value string) { _ = "STUB: not implemented"; return }

func (a *AuthorizeResponse) GetParameters() url.Values {
	_ = "STUB: not implemented"
	return *new(url.Values)
}

func (a *AuthorizeResponse) AddParameter(key, value string) { _ = "STUB: not implemented"; return }
