// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

import (
	"net/http"
)

// DeviceResponse represents the device authorization response
type DeviceResponse struct {
	Header                  http.Header
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete,omitempty"`
	ExpiresIn               int64  `json:"expires_in"`
	Interval                int    `json:"interval,omitempty"`
}

// NewDeviceResponse returns a new DeviceResponse
func NewDeviceResponse() *DeviceResponse { _ = "STUB: not implemented"; return nil }

// GetDeviceCode returns the response's device_code
func (d *DeviceResponse) GetDeviceCode() string { _ = "STUB: not implemented"; return "" }

// SetDeviceCode sets the response's device_code
func (d *DeviceResponse) SetDeviceCode(code string) { _ = "STUB: not implemented"; return }

// GetUserCode returns the response's user_code
func (d *DeviceResponse) GetUserCode() string {
	_ = "STUB: not implemented"

	// SetUserCode sets the response's user_code
	return ""
}

func (d *DeviceResponse) SetUserCode(code string) {
	_ = "STUB: not implemented"

	// GetVerificationURI returns the response's verification uri
	return
}

func (d *DeviceResponse) GetVerificationURI() string { _ = "STUB: not implemented"; return "" }

// SetVerificationURI sets the response's verification uri
func (d *DeviceResponse) SetVerificationURI(uri string) { _ = "STUB: not implemented"; return }

// GetVerificationURIComplete returns the response's complete verification uri if set
func (d *DeviceResponse) GetVerificationURIComplete() string { _ = "STUB: not implemented"; return "" }

// SetVerificationURIComplete sets the response's complete verification uri
func (d *DeviceResponse) SetVerificationURIComplete(uri string) { _ = "STUB: not implemented"; return }

// GetExpiresIn returns the response's device code and user code lifetime in seconds if set
func (d *DeviceResponse) GetExpiresIn() int64 {
	_ = "STUB: not implemented"

	// SetExpiresIn sets the response's device code and user code lifetime in seconds
	return 0
}

func (d *DeviceResponse) SetExpiresIn(seconds int64) { _ = "STUB: not implemented"; return }

// GetInterval returns the response's polling interval if set
func (d *DeviceResponse) GetInterval() int {
	_ = "STUB: not implemented"

	// SetInterval sets the response's polling interval
	return 0
}

func (d *DeviceResponse) SetInterval(seconds int) { _ = "STUB: not implemented"; return }

// GetHeader returns the response's headers
func (d *DeviceResponse) GetHeader() http.Header {
	_ = "STUB: not implemented"

	// AddHeader adds a header to the response
	return *new(http.Header)
}

func (d *DeviceResponse) AddHeader(key, value string) { _ = "STUB: not implemented"; return }
