//go:build windows

package xpad

import (
	"testing"
	"time"
)

func TestParseXInputPath(t *testing.T) {
	index, ok := parseXInputPath("xinput://2")
	if !ok || index != 2 {
		t.Fatalf("parseXInputPath(xinput://2) = %d, %v; want 2, true", index, ok)
	}

	for _, path := range []string{"xinput://4", "xinput://bad", "/dev/input/event0"} {
		if index, ok := parseXInputPath(path); ok {
			t.Fatalf("parseXInputPath(%q) = %d, true; want false", path, index)
		}
	}
}

func TestXInputStateEvents(t *testing.T) {
	when := time.Unix(1, 0)
	previous := xinputState{}
	next := xinputState{Gamepad: xinputGamepad{
		Buttons:      xinputButtonA | xinputButtonDpadUp,
		LeftTrigger:  128,
		RightTrigger: 255,
		ThumbLX:      1200,
		ThumbLY:      1000,
		ThumbRX:      -1300,
		ThumbRY:      -32768,
	}}

	events := xinputStateEvents(previous, next, when)
	requireEvent(t, events, Event{When: when, Kind: EVKey, Code: BTNA, Value: 1})
	requireEvent(t, events, Event{When: when, Kind: EVKey, Code: BTNDPadUp, Value: 1})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSZ, Value: 128})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSRZ, Value: 255})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSX, Value: 1200})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSY, Value: -1000})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSRX, Value: -1300})
	requireEvent(t, events, Event{When: when, Kind: EVAbs, Code: ABSRY, Value: 32767})
}

func requireEvent(t *testing.T, events []Event, want Event) {
	t.Helper()

	for _, got := range events {
		if got == want {
			return
		}
	}
	t.Fatalf("event %+v not found in %+v", want, events)
}
