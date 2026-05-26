// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

type AccessRequest struct {
	GrantTypes       Arguments `json:"grantTypes" gorethink:"grantTypes"`
	HandledGrantType Arguments `json:"handledGrantType" gorethink:"handledGrantType"`

	Request
}

func NewAccessRequest(session Session) *AccessRequest { _ = "STUB: not implemented"; return nil }

func (a *AccessRequest) GetGrantTypes() Arguments {
	_ = "STUB: not implemented"
	return *new(Arguments)
}
