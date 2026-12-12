package xpad

// ControllerState is a sample of the controls on an Xbox-style gamepad.
// Triggers range from 0 (released) to 1 (fully pressed). Missing controls
// have their zero value. No dead zone is applied.
type ControllerState struct {
	Buttons                   Buttons
	DPad                      DPad
	LeftStick, RightStick     Stick
	LeftTrigger, RightTrigger float32
}

// Buttons reports which buttons are pressed. LeftThumb and RightThumb are
// the stick clicks. Back and Start correspond to View and Menu.
type Buttons struct {
	A, B, X, Y                  bool
	LeftShoulder, RightShoulder bool
	Back, Start, Guide          bool
	LeftThumb, RightThumb       bool
}

// DPad reports pressed directions. A diagonal sets two directions.
type DPad struct {
	Up, Down, Left, Right bool
}

// Stick ranges from -1 to 1 per axis, with positive X right and positive Y down.
type Stick struct {
	X, Y float32
}

// State samples current controls, including ones held when the device was
// opened. It neither consumes queued events nor advances ReadEvent's baseline.
// Poll regularly to track motion; changes between samples can be missed.
func (d *Device) State() (ControllerState, error) {
	if d == nil || d.isClosed() {
		return ControllerState{}, ErrClosed
	}
	return readState(d)
}

// Capabilities describes controls and features available through this backend.
// A stick requires both axes, a D-pad all four directions. Triggers can be
// analog or digital. LED and Joystick report discovered interfaces, not OS
// permissions. Grab denotes support for exclusive input access.
type Capabilities struct {
	LeftStick, RightStick     bool
	LeftTrigger, RightTrigger bool
	DPad                      bool
	Rumble                    bool
	LED                       bool
	Joystick                  bool
	Grab                      bool
}

// Capabilities queries the open device without testing effects or changing
// its state. Rumble requires a writable handle on Linux.
func (d *Device) Capabilities() (Capabilities, error) {
	if d == nil || d.isClosed() {
		return Capabilities{}, ErrClosed
	}
	return deviceCapabilities(d)
}

func inputCapabilities(has func(EventKind, uint16) bool) Capabilities {
	axis := func(code uint16) bool { return has(EVAbs, code) }
	key := func(code uint16) bool { return has(EVKey, code) }
	return Capabilities{
		LeftStick:    axis(ABSX) && axis(ABSY),
		RightStick:   axis(ABSRX) && axis(ABSRY),
		LeftTrigger:  axis(ABSZ) || key(BTNTL2),
		RightTrigger: axis(ABSRZ) || key(BTNTR2),
		DPad: axis(ABSHat0X) && axis(ABSHat0Y) ||
			key(BTNDPadLeft) && key(BTNDPadRight) && key(BTNDPadUp) && key(BTNDPadDown) ||
			key(BTNTriggerHappy1) && key(BTNTriggerHappy2) && key(BTNTriggerHappy3) && key(BTNTriggerHappy4),
	}
}

// Build a fresh sample from pressed keys first, then axes. An analog trigger
// reading takes precedence over the corresponding digital button.
func (s *ControllerState) press(code uint16) {
	switch code {
	case BTNA:
		s.Buttons.A = true
	case BTNB:
		s.Buttons.B = true
	case BTNX:
		s.Buttons.X = true
	case BTNY:
		s.Buttons.Y = true
	case BTNTL:
		s.Buttons.LeftShoulder = true
	case BTNTR:
		s.Buttons.RightShoulder = true
	case BTNSelect:
		s.Buttons.Back = true
	case BTNStart:
		s.Buttons.Start = true
	case BTNMode:
		s.Buttons.Guide = true
	case BTNThumbL:
		s.Buttons.LeftThumb = true
	case BTNThumbR:
		s.Buttons.RightThumb = true
	case BTNTL2:
		s.LeftTrigger = 1
	case BTNTR2:
		s.RightTrigger = 1
	case BTNDPadLeft, BTNTriggerHappy1:
		s.DPad.Left = true
	case BTNDPadRight, BTNTriggerHappy2:
		s.DPad.Right = true
	case BTNDPadUp, BTNTriggerHappy3:
		s.DPad.Up = true
	case BTNDPadDown, BTNTriggerHappy4:
		s.DPad.Down = true
	}
}

func (s *ControllerState) setAxis(code uint16, value, lo, hi int32) {
	switch code {
	case ABSX:
		s.LeftStick.X = stickValue(value, lo, hi)
	case ABSY:
		s.LeftStick.Y = stickValue(value, lo, hi)
	case ABSRX:
		s.RightStick.X = stickValue(value, lo, hi)
	case ABSRY:
		s.RightStick.Y = stickValue(value, lo, hi)
	case ABSZ:
		s.LeftTrigger = triggerValue(value, lo, hi)
	case ABSRZ:
		s.RightTrigger = triggerValue(value, lo, hi)
	case ABSHat0X:
		s.DPad.Left = s.DPad.Left || value < 0
		s.DPad.Right = s.DPad.Right || value > 0
	case ABSHat0Y:
		s.DPad.Up = s.DPad.Up || value < 0
		s.DPad.Down = s.DPad.Down || value > 0
	}
}

func stickValue(value, lo, hi int32) float32 {
	if hi <= lo {
		return 0
	}
	if value <= lo {
		return -1
	}
	if value >= hi {
		return 1
	}
	// Scale each half separately so an asymmetric signed range such as
	// [-32768, 32767] maps zero to exactly zero. Unsigned sticks rest midway.
	var center int64
	if lo >= 0 || hi <= 0 {
		center = int64(lo) + (int64(hi)-int64(lo)+1)/2
	}
	if int64(value) < center {
		return float32(int64(value)-center) / float32(center-int64(lo))
	}
	return float32(int64(value)-center) / float32(int64(hi)-center)
}

func triggerValue(value, lo, hi int32) float32 {
	if hi <= lo {
		return 0
	}
	return float32(int64(max(lo, min(value, hi)))-int64(lo)) / float32(int64(hi)-int64(lo))
}
