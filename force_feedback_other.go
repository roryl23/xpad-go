//go:build !linux && !windows

package xpad

import "time"

// UploadRumble is not supported on this platform.
func (d *Device) UploadRumble(effect RumbleEffect) (int16, error) {
	if d == nil || d.isClosed() {
		return 0, ErrClosed
	}
	return 0, ErrNotImplemented
}

// EraseEffect is not supported on this platform.
func (d *Device) EraseEffect(id int16) error {
	if d == nil || d.isClosed() {
		return ErrClosed
	}
	return ErrNotImplemented
}

// PlayEffect is not supported on this platform.
func (d *Device) PlayEffect(id int16, repeat int32) error {
	if d == nil || d.isClosed() {
		return ErrClosed
	}
	return ErrNotImplemented
}

// StopEffect is not supported on this platform.
func (d *Device) StopEffect(id int16) error {
	return d.PlayEffect(id, 0)
}

// SetGain is not supported on this platform.
func (d *Device) SetGain(value uint16) error {
	if d == nil || d.isClosed() {
		return ErrClosed
	}
	return ErrNotImplemented
}

// SetAutocenter is not supported on this platform.
func (d *Device) SetAutocenter(value uint16) error {
	if d == nil || d.isClosed() {
		return ErrClosed
	}
	return ErrNotImplemented
}

// Rumble is not supported on this platform.
func (d *Device) Rumble(strong, weak uint16, length time.Duration) (int16, error) {
	if d == nil || d.isClosed() {
		return 0, ErrClosed
	}
	return 0, ErrNotImplemented
}
