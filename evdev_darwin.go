//go:build darwin

package xpad

import (
	"fmt"
	"sync"
	"time"
)

const (
	darwinHIDPollInterval = 8 * time.Millisecond

	darwinUsagePageGenericDesktop = 0x01
	darwinUsagePageButton         = 0x09

	darwinUsageX         = 0x30
	darwinUsageY         = 0x31
	darwinUsageZ         = 0x32
	darwinUsageRX        = 0x33
	darwinUsageRY        = 0x34
	darwinUsageRZ        = 0x35
	darwinUsageHatSwitch = 0x39
)

type darwinDevice struct {
	hid      *darwinHIDDevice
	info     DeviceInfo
	elements []darwinElement
	pollMu   sync.Mutex // Protects HID access and the shared raw value buffer.
	values   []int32
	last     []darwinElementState
	pending  []Event
}

type darwinHIDElementInfo struct {
	UsagePage  uint32
	Usage      uint32
	LogicalMin int32
	LogicalMax int32
}

type darwinElement struct {
	mapped     bool
	hat        bool
	logicalMin int32
	logicalMax int32
	kind       EventKind
	code       uint16
}

type darwinElementState struct {
	value int32
	hatX  int32
	hatY  int32
}

func newDarwinDevice(path string, hid *darwinHIDDevice) (*darwinDevice, error) {
	elements, err := hid.elements()
	if err != nil {
		return nil, err
	}

	device := &darwinDevice{
		hid:      hid,
		info:     darwinInfoForPath(path),
		elements: elements,
		values:   make([]int32, len(elements)),
		last:     make([]darwinElementState, len(elements)),
	}
	if err := hid.pollValues(device.values); err != nil {
		return nil, err
	}
	for i, element := range elements {
		device.last[i] = darwinElementStateFor(element, device.values[i])
	}
	return device, nil
}

func darwinInfoForPath(path string) DeviceInfo {
	info := DeviceInfo{
		Path:       path,
		DevicePath: path,
		Name:       "HID Game Controller",
		Driver:     "iokit-hid",
	}
	infos, err := ListDevices()
	if err != nil {
		return info
	}
	for _, candidate := range infos {
		if candidate.Path == path {
			return candidate
		}
	}
	return info
}

func newDarwinElement(info darwinHIDElementInfo) darwinElement {
	element := darwinElement{
		logicalMin: info.LogicalMin,
		logicalMax: info.LogicalMax,
	}

	switch info.UsagePage {
	case darwinUsagePageButton:
		element.kind = EVKey
		element.code = darwinButtonCode(info.Usage)
		element.mapped = element.code != 0
	case darwinUsagePageGenericDesktop:
		element.kind = EVAbs
		switch info.Usage {
		case darwinUsageX:
			element.code = ABSX
		case darwinUsageY:
			element.code = ABSY
		case darwinUsageZ:
			element.code = ABSZ
		case darwinUsageRX:
			element.code = ABSRX
		case darwinUsageRY:
			element.code = ABSRY
		case darwinUsageRZ:
			element.code = ABSRZ
		case darwinUsageHatSwitch:
			element.hat = true
			element.code = ABSHat0X
		default:
			return element
		}
		element.mapped = true // ABSX is a valid zero-valued code.
	}

	return element
}

func darwinButtonCode(usage uint32) uint16 {
	switch usage {
	case 1:
		return BTNA
	case 2:
		return BTNB
	case 3:
		return BTNX
	case 4:
		return BTNY
	case 5:
		return BTNTL
	case 6:
		return BTNTR
	case 7:
		return BTNSelect
	case 8:
		return BTNStart
	case 9:
		return BTNThumbL
	case 10:
		return BTNThumbR
	case 11:
		return BTNMode
	default:
		if usage > 0 && usage <= uint32(KeyMax-BtnMisc+1) {
			return uint16(BtnMisc + usage - 1)
		}
		return 0
	}
}

// Name returns the IOKit HID device name.
func (d *Device) Name() (string, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return "", err
	}
	return device.info.Name, nil
}

// Phys returns the IOKit HID physical transport string when available.
func (d *Device) Phys() (string, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return "", err
	}
	return device.info.Phys, nil
}

// Uniq returns the IOKit HID serial identifier when available.
func (d *Device) Uniq() (string, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return "", err
	}
	return device.info.Uniq, nil
}

// ID returns HID vendor/product identity data when available.
func (d *Device) ID() (InputID, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return InputID{}, err
	}
	return InputID{
		Vendor:  device.info.VendorID,
		Product: device.info.ProductID,
		Version: device.info.VersionID,
	}, nil
}

// AbsInfo returns normalized axis metadata for mapped HID controls.
func (d *Device) AbsInfo(code uint16) (AbsInfo, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return AbsInfo{}, err
	}
	for i, element := range device.elements {
		if !element.mapped || element.kind != EVAbs {
			continue
		}
		if element.hat {
			if code == ABSHat0X {
				return AbsInfo{Value: device.last[i].hatX, Minimum: -1, Maximum: 1}, nil
			}
			if code == ABSHat0Y {
				return AbsInfo{Value: device.last[i].hatY, Minimum: -1, Maximum: 1}, nil
			}
			continue
		}
		if element.code != code {
			continue
		}
		min, max := darwinAbsRange(element.code)
		return AbsInfo{Value: device.last[i].value, Minimum: min, Maximum: max}, nil
	}
	return AbsInfo{}, ErrNotFound
}

// EventTypes returns a bitset of event types produced by the IOKit HID backend.
func (d *Device) EventTypes() ([]byte, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return nil, err
	}

	var codes []uint16
	for _, element := range device.elements {
		if !element.mapped {
			continue
		}
		codes = append(codes, uint16(element.kind))
	}
	return darwinBitset(EVMax, codes...), nil
}

// HasEventType reports whether the IOKit HID backend produces the event type.
func (d *Device) HasEventType(ev EventKind) (bool, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return false, err
	}
	for _, element := range device.elements {
		if element.mapped && element.kind == ev {
			return true, nil
		}
	}
	return false, nil
}

// HasEventCode reports whether the IOKit HID backend produces the event code.
func (d *Device) HasEventCode(ev EventKind, code uint16) (bool, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return false, err
	}
	switch ev {
	case EVKey, EVAbs:
		return device.hasEventCode(ev, code), nil
	case EVFF:
		return false, nil
	default:
		return false, fmt.Errorf("xpad: unsupported event type %d", ev)
	}
}

func (d *darwinDevice) hasEventCode(kind EventKind, code uint16) bool {
	for _, element := range d.elements {
		if element.mapped && element.kind == kind && (element.code == code || element.hat && code == ABSHat0Y) {
			return true
		}
	}
	return false
}

func deviceCapabilities(d *Device) (Capabilities, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return Capabilities{}, err
	}
	return inputCapabilities(device.hasEventCode), nil
}

// EffectCount returns zero because generic IOKit HID rumble is not supported.
func (d *Device) EffectCount() (int, error) {
	if _, err := darwinDeviceFor(d); err != nil {
		return 0, err
	}
	return 0, nil
}

// Grab is not supported by the IOKit HID backend.
func (d *Device) Grab(grab bool) error {
	if _, err := darwinDeviceFor(d); err != nil {
		return err
	}
	return ErrNotImplemented
}

func readState(d *Device) (ControllerState, error) {
	device, err := darwinDeviceFor(d)
	if err != nil {
		return ControllerState{}, err
	}
	device.pollMu.Lock()
	defer device.pollMu.Unlock()
	if err := device.hid.pollValues(device.values); err != nil {
		return ControllerState{}, err
	}
	return device.snapshot(), nil
}

// Snapshot reads only the raw sample, leaving the event baseline and queue intact.
func (d *darwinDevice) snapshot() ControllerState {
	var state ControllerState
	for i, element := range d.elements {
		if element.mapped && element.kind == EVKey && d.values[i] != 0 {
			state.press(element.code)
		}
	}
	// Apply axes last so analog triggers take precedence over buttons.
	for i, element := range d.elements {
		if !element.mapped || element.kind != EVAbs {
			continue
		}
		if element.hat {
			x, y := darwinHatXY(d.values[i], element.logicalMin, element.logicalMax)
			state.setAxis(ABSHat0X, x, -1, 1)
			state.setAxis(ABSHat0Y, y, -1, 1)
		} else {
			state.setAxis(element.code, d.values[i], element.logicalMin, element.logicalMax)
		}
	}
	return state
}

func readEvent(d *Device, timeout time.Duration) (Event, error) {
	device, err := darwinDeviceFor(d)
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

		if err := device.poll(); err != nil {
			return Event{}, err
		}
		if ev, ok := device.popEvent(); ok {
			return ev, nil
		}
		if timeout == 0 {
			return Event{}, ErrTimeout
		}

		sleep := darwinHIDPollInterval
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
	if _, err := darwinDeviceFor(d); err != nil {
		return err
	}
	return ErrNotImplemented
}

func darwinDeviceFor(d *Device) (*darwinDevice, error) {
	if d == nil || d.isClosed() {
		return nil, ErrClosed
	}
	device, ok := d.platform.(*darwinDevice)
	if !ok {
		return nil, ErrNotImplemented
	}
	return device, nil
}

func (d *darwinDevice) close() error {
	if d == nil || d.hid == nil {
		return nil
	}
	d.pollMu.Lock()
	defer d.pollMu.Unlock()
	return d.hid.close()
}

func (d *darwinDevice) popEvent() (Event, bool) {
	if len(d.pending) == 0 {
		return Event{}, false
	}

	ev := d.pending[0]
	copy(d.pending, d.pending[1:])
	d.pending = d.pending[:len(d.pending)-1]
	return ev, true
}

func (d *darwinDevice) poll() error {
	d.pollMu.Lock()
	defer d.pollMu.Unlock()
	if err := d.hid.pollValues(d.values); err != nil {
		return err
	}
	d.updateEvents(time.Now())
	return nil
}

func (d *darwinDevice) updateEvents(now time.Time) {
	for i, rawValue := range d.values {
		element := d.elements[i]
		if !element.mapped {
			continue
		}

		next := darwinElementStateFor(element, rawValue)
		previous := d.last[i]
		if element.hat {
			if previous.hatX != next.hatX {
				d.pending = append(d.pending, Event{When: now, Kind: EVAbs, Code: ABSHat0X, Value: next.hatX})
			}
			if previous.hatY != next.hatY {
				d.pending = append(d.pending, Event{When: now, Kind: EVAbs, Code: ABSHat0Y, Value: next.hatY})
			}
		} else if previous.value != next.value {
			d.pending = append(d.pending, Event{When: now, Kind: element.kind, Code: element.code, Value: next.value})
		}
		d.last[i] = next
	}
}

func darwinElementStateFor(element darwinElement, rawValue int32) darwinElementState {
	if !element.mapped {
		return darwinElementState{}
	}
	if element.hat {
		x, y := darwinHatXY(rawValue, element.logicalMin, element.logicalMax)
		return darwinElementState{hatX: x, hatY: y}
	}
	if element.kind == EVKey {
		if rawValue != 0 {
			return darwinElementState{value: 1}
		}
		return darwinElementState{}
	}
	return darwinElementState{value: darwinNormalizeAbs(element, rawValue)}
}

func darwinNormalizeAbs(element darwinElement, rawValue int32) int32 {
	min, max := darwinAbsRange(element.code)
	return darwinNormalizeRange(rawValue, element.logicalMin, element.logicalMax, min, max)
}

func darwinAbsRange(code uint16) (int32, int32) {
	switch code {
	case ABSZ, ABSRZ:
		return 0, 255
	default:
		return -32768, 32767
	}
}

func darwinNormalizeRange(value, inMin, inMax, outMin, outMax int32) int32 {
	if inMax <= inMin {
		return value
	}
	if value < inMin {
		value = inMin
	}
	if value > inMax {
		value = inMax
	}

	numerator := int64(value-inMin)*int64(outMax-outMin) + int64(inMax-inMin)/2
	return outMin + int32(numerator/int64(inMax-inMin))
}

func darwinHatXY(value, min, max int32) (int32, int32) {
	offset := value - min
	if min == 1 && max == 8 {
		offset = value - 1
	}
	switch offset {
	case 0:
		return 0, -1
	case 1:
		return 1, -1
	case 2:
		return 1, 0
	case 3:
		return 1, 1
	case 4:
		return 0, 1
	case 5:
		return -1, 1
	case 6:
		return -1, 0
	case 7:
		return -1, -1
	default:
		return 0, 0
	}
}

func darwinBitset(max uint16, codes ...uint16) []byte {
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
