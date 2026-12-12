//go:build darwin

package xpad

import (
	"testing"
	"time"
)

func TestDarwinXSnapshotPreservesEvents(t *testing.T) {
	x := newDarwinElement(darwinHIDElementInfo{
		UsagePage: darwinUsagePageGenericDesktop, Usage: darwinUsageX, LogicalMax: 255,
	})
	queued := Event{Kind: EVKey, Code: BTNA, Value: 1}
	hid := &darwinDevice{
		elements: []darwinElement{x},
		values:   []int32{255},
		last:     []darwinElementState{darwinElementStateFor(x, 0)},
		pending:  []Event{queued},
	}
	d := &Device{platform: hid}
	if ok, err := d.HasEventCode(EVAbs, ABSX); err != nil || !ok {
		t.Fatalf("HasEventCode(EVAbs, ABSX) = %v, %v", ok, err)
	}
	if got := hid.snapshot().LeftStick.X; got != 1 {
		t.Fatalf("left stick X = %v, want 1", got)
	}
	if info, err := d.AbsInfo(ABSX); err != nil || info.Value != -32768 {
		t.Fatalf("event baseline after snapshot = %+v, %v", info, err)
	}
	if len(hid.pending) != 1 || hid.pending[0] != queued {
		t.Fatalf("snapshot changed queued events: %+v", hid.pending)
	}

	now := time.Unix(1, 0)
	hid.updateEvents(now)
	want := Event{When: now, Kind: EVAbs, Code: ABSX, Value: 32767}
	if len(hid.pending) != 2 || hid.pending[1] != want {
		t.Fatalf("events after polling the same sample = %+v, want queued event then %+v", hid.pending, want)
	}
}

func TestDarwinUnknownUsageIsNotX(t *testing.T) {
	unknown := newDarwinElement(darwinHIDElementInfo{
		UsagePage: darwinUsagePageGenericDesktop, Usage: 0xffff, LogicalMax: 255,
	})
	hid := &darwinDevice{
		elements: []darwinElement{unknown},
		values:   []int32{255},
		last:     []darwinElementState{{}},
	}
	d := &Device{platform: hid}
	if ok, err := d.HasEventCode(EVAbs, ABSX); err != nil || ok {
		t.Fatalf("unknown usage advertised ABSX: %v, %v", ok, err)
	}
	if got := hid.snapshot(); got != (ControllerState{}) {
		t.Fatalf("unknown usage affected state: %+v", got)
	}
	hid.updateEvents(time.Unix(1, 0))
	if len(hid.pending) != 0 {
		t.Fatalf("unknown usage produced events: %+v", hid.pending)
	}
}

func TestDarwinHatAndCapabilities(t *testing.T) {
	hid := &darwinDevice{
		elements: []darwinElement{
			newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageGenericDesktop, Usage: darwinUsageHatSwitch, LogicalMin: 1, LogicalMax: 8}),
			newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageGenericDesktop, Usage: darwinUsageX, LogicalMax: 100}),
			newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageGenericDesktop, Usage: darwinUsageY, LogicalMax: 100}),
			newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageGenericDesktop, Usage: darwinUsageZ, LogicalMax: 1024}),
			newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageButton, Usage: 1}),
		},
		values: []int32{8, 0, 100, 512, 1},
	}
	d := &Device{platform: hid}
	for _, code := range []uint16{ABSHat0X, ABSHat0Y} {
		if ok, err := d.HasEventCode(EVAbs, code); err != nil || !ok {
			t.Fatalf("HasEventCode(EVAbs, %d) = %v, %v", code, ok, err)
		}
	}
	wantCaps := Capabilities{LeftStick: true, LeftTrigger: true, DPad: true}
	if caps, err := d.Capabilities(); err != nil || caps != wantCaps {
		t.Fatalf("Capabilities() = %+v, %v; want %+v", caps, err, wantCaps)
	}
	want := ControllerState{
		Buttons:     Buttons{A: true},
		DPad:        DPad{Up: true, Left: true},
		LeftStick:   Stick{X: -1, Y: 1},
		LeftTrigger: 0.5,
	}
	if got := hid.snapshot(); got != want {
		t.Fatalf("snapshot = %+v, want %+v", got, want)
	}
	hid.values[0] = 0
	if got := hid.snapshot().DPad; got != (DPad{}) {
		t.Fatalf("neutral hat reported %+v", got)
	}
}

func TestDarwinStateRejectsStaleSample(t *testing.T) {
	hid := &darwinDevice{
		hid:      &darwinHIDDevice{}, // No live IOKit handle.
		elements: []darwinElement{newDarwinElement(darwinHIDElementInfo{UsagePage: darwinUsagePageButton, Usage: 1})},
		values:   []int32{1},
	}
	d := &Device{platform: hid}
	if state, err := d.State(); err == nil || state != (ControllerState{}) {
		t.Fatalf("failed poll returned stale state or no error: %+v, %v", state, err)
	}
}
