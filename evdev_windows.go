//go:build windows

package xpad

import (
	"fmt"
	"time"
)

const xinputPollInterval = 8 * time.Millisecond

type xinputButtonMapping struct {
	mask uint16
	code uint16
}

var xinputButtonMappings = []xinputButtonMapping{
	{mask: xinputButtonDpadUp, code: BTNDPadUp},
	{mask: xinputButtonDpadDown, code: BTNDPadDown},
	{mask: xinputButtonDpadLeft, code: BTNDPadLeft},
	{mask: xinputButtonDpadRight, code: BTNDPadRight},
	{mask: xinputButtonStart, code: BTNStart},
	{mask: xinputButtonBack, code: BTNSelect},
	{mask: xinputButtonLeftThumb, code: BTNThumbL},
	{mask: xinputButtonRightThumb, code: BTNThumbR},
	{mask: xinputButtonLeftShoulder, code: BTNTL},
	{mask: xinputButtonRightShoulder, code: BTNTR},
	{mask: xinputButtonGuide, code: BTNMode},
	{mask: xinputButtonA, code: BTNA},
	{mask: xinputButtonB, code: BTNB},
	{mask: xinputButtonX, code: BTNX},
	{mask: xinputButtonY, code: BTNY},
}

// Name returns the XInput controller name.
func (d *Device) Name() (string, error) {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return "", err
	}
	return device.name, nil
}

// Phys returns the XInput device path.
func (d *Device) Phys() (string, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return "", err
	}
	return d.Path, nil
}

// Uniq returns the XInput device path.
func (d *Device) Uniq() (string, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return "", err
	}
	return d.Path, nil
}

// ID returns empty input identity data because XInput does not expose VID/PID.
func (d *Device) ID() (InputID, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return InputID{}, err
	}
	return InputID{}, nil
}

// AbsInfo returns axis metadata for XInput controls.
func (d *Device) AbsInfo(code uint16) (AbsInfo, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return AbsInfo{}, err
	}

	switch code {
	case ABSX, ABSY, ABSRX, ABSRY:
		return AbsInfo{Minimum: -32768, Maximum: 32767}, nil
	case ABSZ, ABSRZ:
		return AbsInfo{Minimum: 0, Maximum: 255}, nil
	default:
		return AbsInfo{}, ErrNotFound
	}
}

// EventTypes returns a bitset of event types produced by the XInput backend.
func (d *Device) EventTypes() ([]byte, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return nil, err
	}
	return xinputBitset(EVMax, uint16(EVKey), uint16(EVAbs), uint16(EVFF)), nil
}

// HasEventType reports whether the XInput backend produces the event type.
func (d *Device) HasEventType(ev EventKind) (bool, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return false, err
	}
	switch ev {
	case EVKey, EVAbs, EVFF:
		return true, nil
	default:
		return false, nil
	}
}

// HasEventCode reports whether the XInput backend produces the event code.
func (d *Device) HasEventCode(ev EventKind, code uint16) (bool, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return false, err
	}
	switch ev {
	case EVKey:
		return xinputHasKeyCode(code), nil
	case EVAbs:
		return xinputHasAbsCode(code), nil
	case EVFF:
		return code == FFRumble, nil
	default:
		return false, fmt.Errorf("xpad: unsupported event type %d", ev)
	}
}

// EffectCount returns the single direct vibration output exposed by XInput.
func (d *Device) EffectCount() (int, error) {
	if _, err := xinputDeviceFor(d); err != nil {
		return 0, err
	}
	return 1, nil
}

// Grab is not supported by XInput.
func (d *Device) Grab(grab bool) error {
	if _, err := xinputDeviceFor(d); err != nil {
		return err
	}
	return ErrNotImplemented
}

func readEvent(d *Device, timeout time.Duration) (Event, error) {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return Event{}, err
	}

	var deadline time.Time
	if timeout >= 0 {
		deadline = time.Now().Add(timeout)
	}

	for {
		if ev, ok := device.popEvent(); ok {
			return ev, nil
		}

		state, err := xinputGetState(device.index)
		if err != nil {
			if isXInputNotConnected(err) {
				return Event{}, ErrNotFound
			}
			return Event{}, err
		}

		now := time.Now()
		device.mu.Lock()
		device.pending = append(device.pending, xinputStateEvents(device.last, state, now)...)
		device.last = state
		device.mu.Unlock()

		if ev, ok := device.popEvent(); ok {
			return ev, nil
		}
		if timeout == 0 {
			return Event{}, ErrTimeout
		}

		sleep := xinputPollInterval
		if !deadline.IsZero() {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return Event{}, ErrTimeout
			}
			if remaining < sleep {
				sleep = remaining
			}
		}
		time.Sleep(sleep)
	}
}

func writeEvent(d *Device, ev Event) error {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return err
	}
	if ev.Kind == EVFF {
		return device.playEffect(int16(ev.Code), ev.Value)
	}
	return ErrNotImplemented
}

func (d *xinputDevice) popEvent() (Event, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(d.pending) == 0 {
		return Event{}, false
	}

	ev := d.pending[0]
	copy(d.pending, d.pending[1:])
	d.pending = d.pending[:len(d.pending)-1]
	return ev, true
}

func xinputStateEvents(previous, next xinputState, when time.Time) []Event {
	events := make([]Event, 0, 16)

	changedButtons := previous.Gamepad.Buttons ^ next.Gamepad.Buttons
	for _, button := range xinputButtonMappings {
		if changedButtons&button.mask == 0 {
			continue
		}
		value := int32(0)
		if next.Gamepad.Buttons&button.mask != 0 {
			value = 1
		}
		events = append(events, Event{When: when, Kind: EVKey, Code: button.code, Value: value})
	}

	events = appendAbsChange(events, when, ABSZ, int32(previous.Gamepad.LeftTrigger), int32(next.Gamepad.LeftTrigger))
	events = appendAbsChange(events, when, ABSRZ, int32(previous.Gamepad.RightTrigger), int32(next.Gamepad.RightTrigger))
	events = appendAbsChange(events, when, ABSX, int32(previous.Gamepad.ThumbLX), int32(next.Gamepad.ThumbLX))
	events = appendAbsChange(events, when, ABSY, invertXInputYAxis(previous.Gamepad.ThumbLY), invertXInputYAxis(next.Gamepad.ThumbLY))
	events = appendAbsChange(events, when, ABSRX, int32(previous.Gamepad.ThumbRX), int32(next.Gamepad.ThumbRX))
	events = appendAbsChange(events, when, ABSRY, invertXInputYAxis(previous.Gamepad.ThumbRY), invertXInputYAxis(next.Gamepad.ThumbRY))

	return events
}

func appendAbsChange(events []Event, when time.Time, code uint16, previous, next int32) []Event {
	if previous == next {
		return events
	}
	return append(events, Event{When: when, Kind: EVAbs, Code: code, Value: next})
}

func invertXInputYAxis(value int16) int32 {
	if value == -32768 {
		return 32767
	}
	return -int32(value)
}

func xinputHasKeyCode(code uint16) bool {
	for _, button := range xinputButtonMappings {
		if button.code == code {
			return true
		}
	}
	return false
}

func xinputHasAbsCode(code uint16) bool {
	switch code {
	case ABSX, ABSY, ABSZ, ABSRX, ABSRY, ABSRZ:
		return true
	default:
		return false
	}
}

func xinputBitset(max uint16, codes ...uint16) []byte {
	bits := make([]byte, int(max/8)+1)
	for _, code := range codes {
		index := int(code / 8)
		if index >= len(bits) {
			continue
		}
		bits[index] |= 1 << (code % 8)
	}
	return bits
}
