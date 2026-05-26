// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"net/url"
)

type ResponseModeType string

const (
	ResponseModeDefault  = ResponseModeType("")
	ResponseModeFormPost = ResponseModeType("form_post")
	ResponseModeQuery    = ResponseModeType("query")
	ResponseModeFragment = ResponseModeType("fragment")
)

// AuthorizeRequest is an implementation of AuthorizeRequester
type AuthorizeRequest struct {
	ResponseTypes        Arguments        `json:"responseTypes" gorethink:"responseTypes"`
	RedirectURI          *url.URL         `json:"redirectUri" gorethink:"redirectUri"`
	State                string           `json:"state" gorethink:"state"`
	HandledResponseTypes Arguments        `json:"handledResponseTypes" gorethink:"handledResponseTypes"`
	ResponseMode         ResponseModeType `json:"ResponseModes" gorethink:"ResponseModes"`
	DefaultResponseMode  ResponseModeType `json:"DefaultResponseMode" gorethink:"DefaultResponseMode"`

	Request
}

func NewAuthorizeRequest() *AuthorizeRequest { _ = "STUB: not implemented"; return nil }

// The redirect URL must be unset / nil for redirect detection to work properly:
// RedirectURI:          &url.URL{},

func (d *AuthorizeRequest) IsRedirectURIValid() bool { _ = "STUB: not implemented"; return false }

func (d *AuthorizeRequest) GetResponseTypes() Arguments {
	_ = "STUB: not implemented"
	return *new(Arguments)
}

func (d *AuthorizeRequest) GetState() string { _ = "STUB: not implemented"; return "" }

func (d *AuthorizeRequest) GetRedirectURI() *url.URL { _ = "STUB: not implemented"; return nil }

func (d *AuthorizeRequest) SetResponseTypeHandled(name string) { _ = "STUB: not implemented"; return }

func (d *AuthorizeRequest) DidHandleAllResponseTypes() bool {
	_ = "STUB: not implemented"
	return false
}

func (d *AuthorizeRequest) GetResponseMode() ResponseModeType {
	_ = "STUB: not implemented"
	return *new(ResponseModeType)
}

func (d *AuthorizeRequest) SetDefaultResponseMode(defaultResponseMode ResponseModeType) {
	_ = "STUB: not implemented"
	return
}

func (d *AuthorizeRequest) GetDefaultResponseMode() ResponseModeType {
	_ = "STUB: not implemented"
	return *new(ResponseModeType)
}
