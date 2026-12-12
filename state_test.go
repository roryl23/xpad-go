package xpad

import "testing"

func TestStateQueriesOnClosedDevice(t *testing.T) {
	for _, d := range []*Device{nil, {}, {closed: true}} {
		if _, err := d.State(); err != ErrClosed {
			t.Errorf("State() error = %v, want ErrClosed", err)
		}
		if _, err := d.Capabilities(); err != ErrClosed {
			t.Errorf("Capabilities() error = %v, want ErrClosed", err)
		}
	}
}

func TestControllerAxisRanges(t *testing.T) {
	var s ControllerState
	s.setAxis(ABSX, -16384, -32768, 32767)
	s.setAxis(ABSY, 32768, -32768, 32767)
	s.setAxis(ABSRX, 128, 0, 255)
	s.setAxis(ABSRY, -500, -100, 100)
	s.setAxis(ABSZ, 1024, 0, 1023)
	s.setAxis(ABSRZ, 10, -10, 70)
	want := ControllerState{
		LeftStick:    Stick{X: -0.5, Y: 1},
		RightStick:   Stick{Y: -1},
		LeftTrigger:  1,
		RightTrigger: 0.25,
	}
	if s != want {
		t.Errorf("state = %+v, want %+v", s, want)
	}

	var neutral ControllerState
	neutral.setAxis(ABSX, 0, -32768, 32767)
	neutral.setAxis(ABSY, 1, 0, 0)
	neutral.setAxis(ABSZ, -5, 0, 255)
	neutral.setAxis(ABSRZ, 50, 100, 10)
	if neutral != (ControllerState{}) {
		t.Errorf("centered or invalid axes should be neutral, got %+v", neutral)
	}
}

func TestControllerDigitalAndAnalogControls(t *testing.T) {
	var s ControllerState
	s.press(BTNTL2)
	s.press(BTNTR2)
	s.press(BTNDPadUp)
	s.setAxis(ABSHat0X, 1, -1, 1)
	s.setAxis(ABSHat0Y, 0, -1, 1)
	s.setAxis(ABSRZ, 256, 0, 1024)
	if s.DPad != (DPad{Up: true, Right: true}) || s.LeftTrigger != 1 || s.RightTrigger != 0.25 {
		t.Errorf("mixed controls = %+v", s)
	}

	var legacy ControllerState
	legacy.press(BTNTriggerHappy1)
	legacy.press(BTNTriggerHappy4)
	if legacy.DPad != (DPad{Left: true, Down: true}) {
		t.Errorf("legacy D-pad = %+v", legacy.DPad)
	}
}

func TestInputCapabilitiesPartialControls(t *testing.T) {
	got := inputCapabilities(func(kind EventKind, code uint16) bool {
		switch kind {
		case EVAbs:
			return code == ABSX || code == ABSY || code == ABSRX || code == ABSRZ || code == ABSHat0Y
		case EVKey:
			return code == BTNTL2 || code == BTNDPadLeft
		}
		return false
	})
	want := Capabilities{LeftStick: true, LeftTrigger: true, RightTrigger: true}
	if got != want {
		t.Errorf("partial capabilities = %+v, want %+v", got, want)
	}
}
