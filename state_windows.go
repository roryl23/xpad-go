//go:build windows

package xpad

func readState(d *Device) (ControllerState, error) {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return ControllerState{}, err
	}
	state, err := device.poll()
	if err != nil {
		return ControllerState{}, err
	}
	return state.Gamepad.controllerState(), nil
}

func (g xinputGamepad) controllerState() ControllerState {
	var s ControllerState
	for _, button := range xinputButtonMappings {
		if g.Buttons&button.mask != 0 {
			s.press(button.code)
		}
	}
	// XInput's positive Y is up. Invert after scaling to preserve both extrema.
	s.LeftStick.X = stickValue(int32(g.ThumbLX), -32768, 32767)
	s.LeftStick.Y = -stickValue(int32(g.ThumbLY), -32768, 32767)
	s.RightStick.X = stickValue(int32(g.ThumbRX), -32768, 32767)
	s.RightStick.Y = -stickValue(int32(g.ThumbRY), -32768, 32767)
	s.LeftTrigger = float32(g.LeftTrigger) / 255
	s.RightTrigger = float32(g.RightTrigger) / 255
	return s
}

func deviceCapabilities(d *Device) (Capabilities, error) {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return Capabilities{}, err
	}
	raw, err := device.capabilities()
	if err != nil {
		return Capabilities{}, err
	}
	return raw.features(), nil
}

func (c xinputCapabilities) features() Capabilities {
	const dpad = xinputButtonDpadUp | xinputButtonDpadDown | xinputButtonDpadLeft | xinputButtonDpadRight
	// In XINPUT_CAPABILITIES, proportional controls and motors contain
	// resolution masks, not the current readings.
	g := c.Gamepad
	return Capabilities{
		LeftStick:    g.ThumbLX != 0 && g.ThumbLY != 0,
		RightStick:   g.ThumbRX != 0 && g.ThumbRY != 0,
		LeftTrigger:  g.LeftTrigger != 0,
		RightTrigger: g.RightTrigger != 0,
		DPad:         g.Buttons&dpad == dpad,
		Rumble:       c.Vibration.LeftMotorSpeed != 0 || c.Vibration.RightMotorSpeed != 0,
	}
}
