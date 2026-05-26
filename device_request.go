// Copyright © 2025 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package fosite

type UserCodeState int16

const (
	// User code is active
	UserCodeUnused = UserCodeState(0)
	// User code has been accepted
	UserCodeAccepted = UserCodeState(1)
	// User code has been rejected
	UserCodeRejected = UserCodeState(2)
)

// DeviceRequest is an implementation of DeviceRequester
type DeviceRequest struct {
	UserCodeState UserCodeState
	Request
}

func (d *DeviceRequest) GetUserCodeState() UserCodeState {
	_ = "STUB: not implemented"
	return *new(UserCodeState)
}

func (d *DeviceRequest) SetUserCodeState(state UserCodeState) { _ = "STUB: not implemented"; return }

func (d *DeviceRequest) Sanitize(allowedParameters []string) Requester {
	_ = "STUB: not implemented"
	return *new(Requester)
}

// NewDeviceRequest returns a new device request
func NewDeviceRequest() *DeviceRequest { _ = "STUB: not implemented"; return nil }
