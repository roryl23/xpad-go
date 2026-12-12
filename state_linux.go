//go:build linux

package xpad

import (
	"math/bits"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/roryl23/xpad-go/internal/ioctl"
)

func readState(d *Device) (ControllerState, error) {
	var axes [AbsMax/8 + 1]byte
	if err := d.readEventBits(EVAbs, axes[:]); err != nil {
		return ControllerState{}, err
	}
	reader, err := d.platform.(*evdevReader).open(d.file.Fd())
	if err != nil {
		return ControllerState{}, err
	}
	var keys [KeyMax/8 + 1]byte
	if err := ioctl.CallPtr(reader.Fd(), evioCGKEY(uint(len(keys))), unsafe.Pointer(&keys)); err != nil {
		return ControllerState{}, err
	}

	// Apply analog triggers after any digital trigger buttons.
	state := evdevKeyState(keys[:])
	for _, code := range [...]uint16{ABSX, ABSY, ABSRX, ABSRY, ABSZ, ABSRZ, ABSHat0X, ABSHat0Y} {
		if !bitsetHas(axes[:], code) {
			continue
		}
		axis, err := d.AbsInfo(code)
		if err != nil {
			return ControllerState{}, err
		}
		state.setAxis(code, axis.Value, axis.Minimum, axis.Maximum)
	}
	return state, nil
}

func evdevKeyState(keys []byte) ControllerState {
	var state ControllerState
	for i, pressed := range keys {
		for pressed != 0 {
			state.press(uint16(i*8 + bits.TrailingZeros8(pressed)))
			pressed &= pressed - 1
		}
	}
	return state
}

func deviceCapabilities(d *Device) (Capabilities, error) {
	var axes [AbsMax/8 + 1]byte
	var keys [KeyMax/8 + 1]byte
	if err := d.readEventBits(EVAbs, axes[:]); err != nil {
		return Capabilities{}, err
	}
	if err := d.readEventBits(EVKey, keys[:]); err != nil {
		return Capabilities{}, err
	}
	caps := inputCapabilities(func(kind EventKind, code uint16) bool {
		switch kind {
		case EVAbs:
			return bitsetHas(axes[:], code)
		case EVKey:
			return bitsetHas(keys[:], code)
		}
		return false
	})
	caps.Grab = true
	if !d.readOnly {
		var ff [FFMax/8 + 1]byte
		if err := d.readEventBits(EVFF, ff[:]); err != nil {
			return Capabilities{}, err
		}
		caps.Rumble = bitsetHas(ff[:], FFRumble)
	}

	// Resolve aliases such as /dev/input/by-id through the open descriptor.
	if path, err := os.Readlink(procFDPath(d.file.Fd())); err == nil {
		sysfs := filepath.Join("/sys/class/input", filepath.Base(path), "device")
		if input, err := filepath.EvalSymlinks(sysfs); err == nil {
			joystick, led := inputAccessories(input)
			caps.Joystick = joystick != ""
			caps.LED = led != ""
		}
	}
	return caps, nil
}
