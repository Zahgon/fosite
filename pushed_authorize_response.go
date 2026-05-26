// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import "net/http"

// PushedAuthorizeResponse is the response object for PAR
type PushedAuthorizeResponse struct {
	RequestURI string `json:"request_uri"`
	ExpiresIn  int    `json:"expires_in"`
	Header     http.Header
	Extra      map[string]interface{}
}

// GetRequestURI gets
func (a *PushedAuthorizeResponse) GetRequestURI() string { _ = "STUB: not implemented"; return "" }

// SetRequestURI sets
func (a *PushedAuthorizeResponse) SetRequestURI(requestURI string) {
	_ = "STUB: not implemented"
	return
}

// GetExpiresIn gets
func (a *PushedAuthorizeResponse) GetExpiresIn() int {
	_ = "STUB: not implemented"

	// SetExpiresIn sets
	return 0
}

func (a *PushedAuthorizeResponse) SetExpiresIn(seconds int) { _ = "STUB: not implemented"; return }

// GetHeader gets
func (a *PushedAuthorizeResponse) GetHeader() http.Header {
	_ = "STUB: not implemented"

	// AddHeader adds
	return *new(http.Header)
}

func (a *PushedAuthorizeResponse) AddHeader(key, value string) { _ = "STUB: not implemented"; return }

// SetExtra sets
func (a *PushedAuthorizeResponse) SetExtra(key string, value interface{}) {
	_ = "STUB: not implemented"
	return

	// GetExtra gets
}

func (a *PushedAuthorizeResponse) GetExtra(key string) interface{} {
	_ = "STUB: not implemented"
	return nil

	// ToMap converts to a map
}

func (a *PushedAuthorizeResponse) ToMap() map[string]interface{} {
	_ = "STUB: not implemented"
	return nil
}
