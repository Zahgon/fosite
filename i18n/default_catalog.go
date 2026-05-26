// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"net/http"

	"golang.org/x/text/language"
)

// DefaultMessage is a single message in the locale bundle
// identified by 'ID'.
type DefaultMessage struct {
	ID               string `json:"id"`
	FormattedMessage string `json:"msg"`
}

// DefaultLocaleBundle is a bundle of messages for the specified
// locale. The language tag can be arbitrary to allow for
// unsupported/unknown languages used by custom clients.
type DefaultLocaleBundle struct {
	LangTag  string            `json:"lang"`
	Messages []*DefaultMessage `json:"messages"`
}

// defaultMessageCatalog is a catalog of all locale bundles.
type defaultMessageCatalog struct {
	Bundles []*DefaultLocaleBundle

	matcher language.Matcher
}

func NewDefaultMessageCatalog(bundles []*DefaultLocaleBundle) MessageCatalog {
	_ = "STUB: not implemented"
	return *new(MessageCatalog)
}

// Init initializes the default catalog with the
// list of messages. The lang tag must parse, otherwise this
// func will panic.
func (l *DefaultLocaleBundle) Init() error { _ = "STUB: not implemented"; return nil }

func (c *defaultMessageCatalog) GetMessage(ID string, tag language.Tag, v ...interface{}) string {
	_ = "STUB: not implemented"
	return ""
}

func (c *defaultMessageCatalog) GetLangFromRequest(r *http.Request) language.Tag {
	_ = "STUB: not implemented"
	return *new(language.Tag)
}

func (c *defaultMessageCatalog) makeMatcher() { _ = "STUB: not implemented"; return }

// remove "en" if was already in the list of languages
