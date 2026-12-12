# xpad-go

Go bindings for Xbox-compatible controllers.

On Linux, this package targets the kernel `xpad` driver (evdev, joystick,
sysfs). On Windows, it uses XInput and exposes connected controllers as
`xinput://0` through `xinput://3`. On macOS, it uses IOKit HID and exposes
connected controllers as `iokit://...` devices.

## Support

- Linux (primary): the wired Xbox 360 controller is the hardware-tested target.
- Windows: XInput-compatible controllers, with input and rumble.
- macOS (experimental): IOKit HID input. Button and axis mappings depend on
  the controller's HID layout. Rumble is not supported.

If you need something implemented, be the change you want to see in the world and open a PR!

Linux-only APIs: joystick devices, sysfs LED control, and kernel module
parameters. Windows and macOS native controller paths do not have an underlying
`os.File` or file descriptor, so `File` and `FD` return `ErrNotImplemented`.
The macOS IOKit backend requires cgo; builds with cgo disabled return
`ErrNotImplemented` for discovery/opening.

## Install the xpad driver (Linux)

The `xpad` driver ships with the Linux kernel. In most distros it is already
available as a loadable kernel module.

1. Plug in the Xbox 360 controller (USB or wireless receiver).
2. Load the module if it is not already loaded:

```bash
sudo modprobe xpad
```

3. Verify the devices are present:

```bash
ls -l /dev/input/event*
ls -l /dev/input/js*
ls -l /sys/class/leds/xpad*
```

If you do not see the devices, confirm the kernel module is loaded:

```bash
lsmod | grep xpad
```

Permissions: reading `/dev/input/*` and writing to `/sys/class/leds/*` typically
require elevated privileges or a udev rule that grants your user access.
On Linux, `State()` also needs access to `/proc/self/fd` to open a separate
reader and leave pending `ReadEvent` input intact.

## Install the Go library

```bash
go get github.com/roryl23/xpad-go
```

## Quick start

### Read current controls

```go
package main

import (
	"fmt"

	"github.com/roryl23/xpad-go"
)

func main() {
	dev, err := xpad.OpenFirstXpad()
	if err != nil {
		panic(err)
	}
	defer dev.Close()

	caps, err := dev.Capabilities()
	if err != nil {
		panic(err)
	}
	state, err := dev.State()
	if err != nil {
		panic(err)
	}
	fmt.Println("A:", state.Buttons.A, "D-pad up:", state.DPad.Up)
	fmt.Println("Left stick:", state.LeftStick, "Right trigger:", state.RightTrigger)
	fmt.Println("Rumble:", caps.Rumble, "LED:", caps.LED)
}
```

Call `State()` once per update to sample held controls, including buttons
already down when the device opened. Stick axes range from -1 to 1 (right and
down are positive), with no dead zone. Triggers range from 0 to 1. Digital
triggers report 0 or 1. Missing controls read as zero or false.

`Capabilities()` reports `LeftStick`, `RightStick`, `LeftTrigger`,
`RightTrigger`, `DPad`, `Rumble`, `LED`, `Joystick` and `Grab` for the open
device. Linux rumble requires a writable handle; discovering an LED or
joystick doesn't guarantee permission to use it. Use `HasEventCode` for
individual event codes.

### Read individual changes

`State()` does not drain `ReadEvent` or reset its change tracking. A press
and release between polls can be missed. Use `ReadEvent` for individual
changes, including Linux-specific event codes.

```go
package xpad

func ExampleDevice_ReadEvent() {
	devices, err := FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(ErrNotFound)
	}

	dev, err := OpenDevice(devices[0])
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := dev.Close(); err != nil {
			panic(err)
		}
	}()

	event, err := dev.ReadEvent(-1)
	if err != nil {
		panic(err)
	}
	_ = event
}
```

On Windows, `FindXpadDevices` scans XInput slots and returns paths like
`xinput://0`. On macOS, it scans IOKit HID game controllers and returns paths
like `iokit://...`. `ReadEvent` polls platform state changes and maps them to
the existing event constants.

## LED control (Linux)

```go
package xpad

func ExampleDeviceInfo_SetLED() {
	devices, err := FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(ErrNotFound)
	}

	info := devices[0]
	if err := info.SetLED(LEDPlayer1); err != nil {
		panic(err)
	}
}
```

LED command values:
- 0: off
- 1: all blink, then previous setting
- 2-5: 1-4 blink, then on
- 6-9: 1-4 on
- 10: rotate
- 11: blink based on previous setting
- 12: slow blink based on previous setting
- 13: rotate with two lights
- 14: persistent slow all blink
- 15: blink once, then previous setting

## Rumble

```go
package xpad

import "time"

func ExampleDevice_Rumble() {
	dev, err := OpenFirstXpad()
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := dev.Close(); err != nil {
			panic(err)
		}
	}()

	id, err := dev.UploadRumble(NewRumbleEffect(0xffff, 0x7fff, 500*time.Millisecond))
	if err != nil {
		panic(err)
	}
	if err := dev.PlayEffect(id, 1); err != nil {
		panic(err)
	}
}
```

## Joystick API (Linux)

```go
package xpad

func ExampleJoystick_ReadEvent() {
	devices, err := FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(ErrNotFound)
	}

	js, err := devices[0].OpenJoystick()
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := js.Close(); err != nil {
			panic(err)
		}
	}()

	evt, err := js.ReadEvent(-1)
	if err != nil {
		panic(err)
	}
	_ = evt
}
```

## Tests

The integration tests require a controller connected on Linux.
If one is not present, the tests that require it will be skipped.

```bash
XPAD_INTERACTIVE=1 go test -run TestIntegrationControllerButtons -v
```

Use `XPAD_EVENT_PATH` or `XPAD_JOYSTICK_PATH` to point tests at a specific
controller if discovery fails.

Run `go test ./...` on the target OS. CI runs the tests natively on Linux,
Windows and macOS, including macOS with cgo both enabled and disabled.
These checks do not replace testing with a physical controller.

## Resources

- Linux Kernel driver: https://github.com/paroj/xpad
