//go:build windows

package xpad

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const (
	xinputMaxControllers = 4
	xinputPathPrefix     = "xinput://"

	xinputErrorSuccess            = 0
	xinputErrorDeviceNotConnected = 1167

	xinputButtonDpadUp        = 0x0001
	xinputButtonDpadDown      = 0x0002
	xinputButtonDpadLeft      = 0x0004
	xinputButtonDpadRight     = 0x0008
	xinputButtonStart         = 0x0010
	xinputButtonBack          = 0x0020
	xinputButtonLeftThumb     = 0x0040
	xinputButtonRightThumb    = 0x0080
	xinputButtonLeftShoulder  = 0x0100
	xinputButtonRightShoulder = 0x0200
	xinputButtonGuide         = 0x0400
	xinputButtonA             = 0x1000
	xinputButtonB             = 0x2000
	xinputButtonX             = 0x4000
	xinputButtonY             = 0x8000
)

var (
	errXInputNotAvailable = errors.New("xpad: XInput is not available")
	xinput                = loadXInput()
)

type xinputBackend struct {
	getState        *syscall.LazyProc
	setState        *syscall.LazyProc
	getCapabilities *syscall.LazyProc
	err             error
}

type xinputState struct {
	PacketNumber uint32
	Gamepad      xinputGamepad
}

type xinputGamepad struct {
	Buttons      uint16
	LeftTrigger  uint8
	RightTrigger uint8
	ThumbLX      int16
	ThumbLY      int16
	ThumbRX      int16
	ThumbRY      int16
}

type xinputVibration struct {
	LeftMotorSpeed  uint16
	RightMotorSpeed uint16
}

type xinputCapabilities struct {
	Type      uint8
	SubType   uint8
	Flags     uint16
	Gamepad   xinputGamepad
	Vibration xinputVibration
}

type xinputDevice struct {
	index uint32
	name  string

	mu               sync.Mutex
	last             xinputState
	pending          []Event
	effects          map[int16]RumbleEffect
	nextEffectID     int16
	rumbleGeneration uint64
}

func loadXInput() xinputBackend {
	var loadErrs []error
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		dll := syscall.NewLazyDLL(name)
		getState := dll.NewProc("XInputGetState")
		if err := getState.Find(); err != nil {
			loadErrs = append(loadErrs, fmt.Errorf("%s XInputGetState: %w", name, err))
			continue
		}

		setState := dll.NewProc("XInputSetState")
		if err := setState.Find(); err != nil {
			loadErrs = append(loadErrs, fmt.Errorf("%s XInputSetState: %w", name, err))
			continue
		}

		return xinputBackend{
			getState:        getState,
			setState:        setState,
			getCapabilities: dll.NewProc("XInputGetCapabilities"),
		}
	}

	errs := append([]error{errXInputNotAvailable}, loadErrs...)
	return xinputBackend{err: errors.Join(errs...)}
}

func (b xinputBackend) available() error {
	return b.err
}

func xinputGetState(index uint32) (xinputState, error) {
	if index >= xinputMaxControllers {
		return xinputState{}, fmt.Errorf("xpad: invalid XInput controller index %d", index)
	}
	if err := xinput.available(); err != nil {
		return xinputState{}, err
	}

	var state xinputState
	ret, _, _ := xinput.getState.Call(uintptr(index), uintptr(unsafe.Pointer(&state)))
	if ret != xinputErrorSuccess {
		return xinputState{}, syscall.Errno(ret)
	}
	return state, nil
}

func (d *xinputDevice) poll() (xinputState, error) {
	state, err := xinputGetState(d.index)
	if isXInputNotConnected(err) {
		return xinputState{}, ErrNotFound
	}
	return state, err
}

func (d *xinputDevice) capabilities() (xinputCapabilities, error) {
	if err := xinput.getCapabilities.Find(); err != nil {
		return xinputCapabilities{}, err
	}
	var caps xinputCapabilities
	ret, _, _ := xinput.getCapabilities.Call(uintptr(d.index), 0, uintptr(unsafe.Pointer(&caps)))
	if ret == xinputErrorDeviceNotConnected {
		return xinputCapabilities{}, ErrNotFound
	}
	if ret != xinputErrorSuccess {
		return xinputCapabilities{}, syscall.Errno(ret)
	}
	return caps, nil
}

func xinputSetVibration(index uint32, strong, weak uint16) error {
	if index >= xinputMaxControllers {
		return fmt.Errorf("xpad: invalid XInput controller index %d", index)
	}
	if err := xinput.available(); err != nil {
		return err
	}

	vibration := xinputVibration{
		LeftMotorSpeed:  strong,
		RightMotorSpeed: weak,
	}
	ret, _, _ := xinput.setState.Call(uintptr(index), uintptr(unsafe.Pointer(&vibration)))
	if ret != xinputErrorSuccess {
		return syscall.Errno(ret)
	}
	return nil
}

func isXInputNotConnected(err error) bool {
	return errors.Is(err, syscall.Errno(xinputErrorDeviceNotConnected))
}

func xinputDeviceFor(d *Device) (*xinputDevice, error) {
	if d == nil || d.isClosed() {
		return nil, ErrClosed
	}
	device, ok := d.platform.(*xinputDevice)
	if !ok {
		return nil, ErrNotImplemented
	}
	return device, nil
}

func (d *xinputDevice) close() error {
	d.mu.Lock()
	d.rumbleGeneration++
	d.pending = nil
	d.effects = nil
	d.mu.Unlock()

	if err := xinputSetVibration(d.index, 0, 0); err != nil && !isXInputNotConnected(err) {
		return err
	}
	return nil
}

func parseXInputPath(path string) (uint32, bool) {
	if !strings.HasPrefix(strings.ToLower(path), xinputPathPrefix) {
		return 0, false
	}

	value := path[len(xinputPathPrefix):]
	index, err := strconv.ParseUint(value, 10, 32)
	if err != nil || index >= xinputMaxControllers {
		return 0, false
	}
	return uint32(index), true
}

func xinputPath(index uint32) string {
	return fmt.Sprintf("%s%d", xinputPathPrefix, index)
}

func xinputControllerName(index uint32) string {
	return fmt.Sprintf("XInput Controller %d", index+1)
}
