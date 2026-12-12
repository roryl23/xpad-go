//go:build windows

package xpad

import "testing"

func TestXInputControllerState(t *testing.T) {
	pad := xinputGamepad{
		Buttons: xinputButtonA | xinputButtonBack | xinputButtonRightThumb | xinputButtonLeftShoulder |
			xinputButtonDpadDown | xinputButtonDpadLeft,
		LeftTrigger:  128,
		RightTrigger: 255,
		ThumbLX:      -32768,
		ThumbLY:      32767,
		ThumbRX:      32767,
		ThumbRY:      -32768,
	}
	want := ControllerState{
		Buttons:      Buttons{A: true, Back: true, RightThumb: true, LeftShoulder: true},
		DPad:         DPad{Down: true, Left: true},
		LeftStick:    Stick{X: -1, Y: -1},
		RightStick:   Stick{X: 1, Y: 1},
		LeftTrigger:  128.0 / 255,
		RightTrigger: 1,
	}
	if got := pad.controllerState(); got != want {
		t.Errorf("state = %+v, want %+v", got, want)
	}
}

func TestXInputPartialCapabilities(t *testing.T) {
	raw := xinputCapabilities{
		Gamepad: xinputGamepad{
			Buttons:     xinputButtonDpadUp | xinputButtonDpadRight,
			LeftTrigger: 0xfc,
			ThumbLX:     -1,
			ThumbRX:     -256,
			ThumbRY:     -256,
		},
		Vibration: xinputVibration{RightMotorSpeed: 0xff00},
	}
	want := Capabilities{LeftTrigger: true, RightStick: true, Rumble: true}
	if got := raw.features(); got != want {
		t.Errorf("capabilities = %+v, want %+v", got, want)
	}
	raw.Vibration = xinputVibration{}
	raw.Gamepad.Buttons |= xinputButtonDpadDown | xinputButtonDpadLeft
	if got := raw.features(); got.Rumble || !got.DPad {
		t.Errorf("D-pad without motors = %+v", got)
	}
}
