package xpad

import (
	"errors"
	"os"
	"time"
)

var (
	ErrClosed         = errors.New("xpad: device is closed")
	ErrNotImplemented = errors.New("xpad: not implemented")
	ErrNotFound       = errors.New("xpad: no matching device found")
	ErrReadOnly       = errors.New("xpad: device opened read-only")
	ErrTimeout        = errors.New("xpad: read timeout")
)

// Device represents an open xpad device.
type Device struct {
	Path     string
	file     *os.File
	readOnly bool
	closed   bool
	platform any
}

// Event represents an evdev input event or a change mapped to evdev codes
// by the Windows or macOS backend.
type Event struct {
	When  time.Time
	Kind  EventKind
	Code  uint16
	Value int32
}

// EventKind classifies an input event (EV_*).
type EventKind uint16

// Open opens an xpad device by path.
func Open(path string) (*Device, error) {
	return openPath(path)
}

// Close closes the device.
func (d *Device) Close() error {
	if d == nil || d.isClosed() {
		return nil
	}

	var err error
	if d.file != nil {
		err = d.file.Close()
	}
	if closer, ok := d.platform.(interface{ close() error }); ok {
		if platformErr := closer.close(); err == nil {
			err = platformErr
		}
	}

	d.file = nil
	d.readOnly = false
	d.platform = nil
	d.closed = true
	return err
}

// File returns the underlying file handle when open.
func (d *Device) File() (*os.File, error) {
	if d == nil || d.isClosed() {
		return nil, ErrClosed
	}
	if d.file == nil {
		return nil, ErrNotImplemented
	}
	return d.file, nil
}

// FD returns the underlying file descriptor when open.
func (d *Device) FD() (uintptr, error) {
	if d == nil || d.isClosed() {
		return 0, ErrClosed
	}
	if d.file == nil {
		return 0, ErrNotImplemented
	}
	return d.file.Fd(), nil
}

// ReadOnly reports whether the device handle is opened read-only.
func (d *Device) ReadOnly() bool {
	if d == nil {
		return true
	}
	return d.readOnly
}

// OpenDevice opens an xpad device from discovery info.
func OpenDevice(info DeviceInfo) (*Device, error) {
	return Open(info.Path)
}

// ReadEvent blocks until the next event or timeout.
func (d *Device) ReadEvent(timeout time.Duration) (Event, error) {
	if d == nil || d.isClosed() {
		return Event{}, ErrClosed
	}
	return readEvent(d, timeout)
}

// SendEvent writes an input_event to the device.
func (d *Device) SendEvent(ev Event) error {
	if d == nil || d.isClosed() {
		return ErrClosed
	}
	return writeEvent(d, ev)
}

func (d *Device) isClosed() bool {
	return d == nil || d.closed || (d.file == nil && d.platform == nil)
}
