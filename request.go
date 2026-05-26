// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"net/url"
	"time"

	"golang.org/x/text/language"
)

// Request is an implementation of Requester
type Request struct {
	ID                string       `json:"id" gorethink:"id"`
	RequestedAt       time.Time    `json:"requestedAt" gorethink:"requestedAt"`
	Client            Client       `json:"client" gorethink:"client"`
	RequestedScope    Arguments    `json:"scopes" gorethink:"scopes"`
	GrantedScope      Arguments    `json:"grantedScopes" gorethink:"grantedScopes"`
	Form              url.Values   `json:"form" gorethink:"form"`
	Session           Session      `json:"session" gorethink:"session"`
	RequestedAudience Arguments    `json:"requestedAudience"`
	GrantedAudience   Arguments    `json:"grantedAudience"`
	Lang              language.Tag `json:"-"`
}

func NewRequest() *Request { _ = "STUB: not implemented"; return nil }

func (a *Request) GetID() string { _ = "STUB: not implemented"; return "" }

func (a *Request) SetID(id string) { _ = "STUB: not implemented"; return }

func (a *Request) GetRequestForm() url.Values { _ = "STUB: not implemented"; return *new(url.Values) }

func (a *Request) GetRequestedAt() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func (a *Request) GetClient() Client { _ = "STUB: not implemented"; return *new(Client) }

func (a *Request) GetRequestedScopes() Arguments { _ = "STUB: not implemented"; return *new(Arguments) }

func (a *Request) SetRequestedScopes(s Arguments) { _ = "STUB: not implemented"; return }

func (a *Request) SetRequestedAudience(s Arguments) { _ = "STUB: not implemented"; return }

func (a *Request) AppendRequestedScope(scope string) { _ = "STUB: not implemented"; return }

func (a *Request) AppendRequestedAudience(audience string) { _ = "STUB: not implemented"; return }

func (a *Request) GetRequestedAudience() (audience Arguments) {
	_ = "STUB: not implemented"
	return *new(Arguments)
}

func (a *Request) GrantAudience(audience string) { _ = "STUB: not implemented"; return }

func (a *Request) GetGrantedScopes() Arguments { _ = "STUB: not implemented"; return *new(Arguments) }

func (a *Request) GetGrantedAudience() Arguments { _ = "STUB: not implemented"; return *new(Arguments) }

func (a *Request) GrantScope(scope string) { _ = "STUB: not implemented"; return }

func (a *Request) SetSession(session Session) { _ = "STUB: not implemented"; return }

func (a *Request) GetSession() Session { _ = "STUB: not implemented"; return *new(Session) }

func (a *Request) Merge(request Requester) { _ = "STUB: not implemented"; return }

var defaultAllowedParameters = []string{"grant_type", "response_type", "scope", "client_id"}

func (a *Request) Sanitize(allowedParameters []string) Requester {
	_ = "STUB: not implemented"
	return *new(Requester)
}

func (a *Request) GetLang() language.Tag { _ = "STUB: not implemented"; return *new(language.Tag) }
