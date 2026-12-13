# xpad-go

`xpad-go` is a Go package for reading Xbox-style controllers. Use `State()`
for the controls held right now, `ReadEvent()` for individual changes, and
`Capabilities()` to find out which features the open device offers.

## Platform support

| Platform | What `ListDevices()` finds | Input | Output |
| --- | --- | --- | --- |
| Linux | All `/dev/input/event*` devices | evdev state and events; optional `/dev/input/js*` joystick interface | Force-feedback rumble and xpad player LEDs where available |
| Windows | Connected XInput slots `xinput://0` through `xinput://3` | XInput state and changes detected by polling | Two-motor rumble where available |
| macOS (experimental) | IOKit HID joysticks, gamepads and multi-axis controllers (`iokit://…`) | HID state and changes detected by polling; requires cgo | None |

The hardware-tested target is a **wired Xbox 360 controller on Linux** with
the kernel `xpad` driver. Other controllers depend on what the OS exposes
and how their controls are mapped. There is no controller backend for other
operating systems.

## Install

Use Go 1.22 or later. From your Go module:

```bash
go get github.com/roryl23/xpad-go
```

The import path ends in `xpad-go`, but the package name is `xpad`. Each Go
example below is a separate program. Save one as `main.go` and run it with
`go run main.go`.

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

Call `State()` once per update. It includes controls held when you opened the
controller. Stick axes range from −1 to 1, with right and down positive. The
package applies no dead zone. Triggers range from 0 to 1; digital triggers
report only 0 or 1. Missing controls read as zero or `false`.

`Capabilities()` reports `LeftStick`, `RightStick`, `LeftTrigger`,
`RightTrigger`, `DPad`, `Rumble`, `LED`, `Joystick` and `Grab`. A stick needs
both axes and a D-pad needs all four directions. Use `HasEventCode` to check
an individual mapping, such as `dev.HasEventCode(xpad.EVKey, xpad.BTNA)`.

### Choose a controller

`OpenFirstXpad()` opens the first result from `FindXpadDevices()` or returns
`xpad.ErrNotFound` if there are no matches. It does not try the next device
if opening the first one fails.

- On Linux and macOS, `FindXpadDevices()` filters `ListDevices()` by Microsoft
  vendor ID (`0x045e`), driver name or device name. This can include unrelated
  devices and miss compatible third-party controllers.
- On Windows, both functions return all connected XInput slots in slot order.

To choose for yourself, inspect `DeviceInfo.Name` and `DeviceInfo.Path` from
`ListDevices()`, then call `xpad.OpenDevice(info)` or `xpad.Open(info.Path)`.

### Read individual changes

`ReadEvent(-1)` waits indefinitely. Pass a positive `time.Duration` to limit
the wait; a timeout returns `xpad.ErrTimeout`. `State()` neither consumes
queued events nor changes the baseline used by `ReadEvent()`.

```go
package main

import (
	"fmt"

	"github.com/roryl23/xpad-go"
)

func main() {
	devices, err := xpad.FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(xpad.ErrNotFound)
	}

	dev, err := xpad.OpenDevice(devices[0])
	if err != nil {
		panic(err)
	}
	defer dev.Close()

	event, err := dev.ReadEvent(-1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v kind=%d code=%#x value=%d\n", event.When, event.Kind, event.Code, event.Value)
}
```

Linux returns the kernel's evdev events, including synchronization events and
codes not represented in `State()`. Windows and macOS compare samples against
the state at open or the last event poll, then report changes as `EVKey` and
`EVAbs` events. A press and release between polls can be missed. On these
two platforms `ReadEvent(0)` checks for changes without waiting; on Linux it
returns `ErrTimeout` without checking the queue.

## Rumble (Linux and Windows)

`dev.Rumble(strong, weak, length)` uploads and plays an effect once. To reuse
an effect, keep the ID from `UploadRumble()` and pass it to `PlayEffect()`.
Both motor strengths range from `0` to `0xffff`. Playback is asynchronous:
keep the device open until the effect finishes.

```go
package main

import (
	"fmt"
	"time"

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
	if !caps.Rumble {
		fmt.Println("Rumble unavailable on this handle")
		return
	}

	effect := xpad.NewRumbleEffect(0xffff, 0x7fff, 500*time.Millisecond)
	id, err := dev.UploadRumble(effect)
	if err != nil {
		panic(err)
	}
	if err := dev.PlayEffect(id, 1); err != nil {
		panic(err)
	}
	time.Sleep(effect.Length)
}
```

Use `StopEffect(id)` to stop early and `EraseEffect(id)` to free an uploaded
effect. Linux requires a writable evdev handle and `FFRumble` support.
`SetGain` and `SetAutocenter` are Linux-only and depend on the device.
On Windows, XInput has one vibration output: playing another effect replaces
the current vibration, repeats extend its duration, and stopping any ID stops
both motors. Erasing an ID alone does not stop vibration on Windows.

## Windows: open a specific XInput slot

XInput slots are zero-based and can have gaps. `xinput://1` means the slot
named `XInput Controller 2`, not the second entry returned by discovery.
This example checks that slot even if another controller is connected.

```go
package main

import (
	"errors"
	"fmt"

	"github.com/roryl23/xpad-go"
)

func main() {
	dev, err := xpad.Open("xinput://1")
	if errors.Is(err, xpad.ErrNotFound) {
		fmt.Println("No controller in XInput slot 1")
		return
	}
	if err != nil {
		panic(err)
	}
	defer dev.Close()

	state, err := dev.State()
	if err != nil {
		panic(err)
	}
	fmt.Println("D-pad:", state.DPad, "Left trigger:", state.LeftTrigger)
}
```

The slot identifies a connection, not the physical controller. `ID()` returns
zeroes, and `Phys()` and `Uniq()` return the slot path. D-pad changes use
`BTNDPad*` button codes, not hat axes. Triggers use `ABSZ` and `ABSRZ` with
values from 0 to 255. `HasEventCode` describes the XInput mapping; use
`Capabilities()` for the connected controller's reported features.

## macOS: inspect a HID controller

Build with cgo enabled. Without it, discovery and opening `iokit://` paths
return `xpad.ErrNotImplemented`. To inspect a gamepad that doesn't match the
Xbox filter, use `ListDevices()` and open a returned path rather than guessing
one. This example inspects the first HID controller in the list.

```go
package main

import (
	"errors"
	"fmt"

	"github.com/roryl23/xpad-go"
)

func main() {
	devices, err := xpad.ListDevices()
	if errors.Is(err, xpad.ErrNotImplemented) {
		fmt.Println("On macOS, rebuild with CGO_ENABLED=1 for IOKit HID")
		return
	}
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		fmt.Println("No HID controllers found")
		return
	}

	info := devices[0]
	fmt.Println(info.Name, info.Path)
	dev, err := xpad.OpenDevice(info)
	if err != nil {
		panic(err)
	}
	defer dev.Close()

	caps, err := dev.Capabilities()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Mapped controls: %+v\n", caps)
}
```

The HID mapping assumes X/Y and Rx/Ry are sticks, Z/Rz are triggers, and a
hat switch is the D-pad. Buttons 1–4 map to A, B, X and Y. A controller with
a different HID layout may report the wrong control or none at all. Rumble
and `SendEvent()` are not implemented on macOS.

## Linux: evdev and the xpad driver

Connect the controller or USB wireless receiver. Most distributions ship
`xpad` with the kernel. If it is a module and hasn't loaded automatically:

```bash
sudo modprobe xpad
lsmod | grep xpad
```

A built-in driver won't appear in `lsmod`. Check the device nodes:

```bash
ls -l /dev/input/event*
ls -l /dev/input/js*
ls -l /sys/class/leds/xpad*
```

Only the event node is needed for evdev input. The joystick and LED interfaces
are optional. `Open` tries read/write access first, then read-only access.
Check `dev.ReadOnly()` if input works but rumble returns `xpad.ErrReadOnly`.
Grant access to the appropriate nodes with your distribution's device
permissions or a udev rule. `State()` also needs `/proc/self/fd` to open a
separate reader without disturbing pending events.

### Inspect a known event device

If discovery picks the wrong device, pass the event path directly, for
example `go run main.go /dev/input/event7`. This reads the left stick's raw
X axis and the range advertised by the driver.

```go
package main

import (
	"fmt"
	"os"

	"github.com/roryl23/xpad-go"
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run main.go /dev/input/eventN")
	}
	dev, err := xpad.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer dev.Close()

	axis, err := dev.AbsInfo(xpad.ABSX)
	if err != nil {
		panic(err)
	}
	fmt.Printf("X=%d range=[%d,%d] read-only=%t\n",
		axis.Value, axis.Minimum, axis.Maximum, dev.ReadOnly())
}
```

Linux also exposes `File()`, `FD()` and exclusive input via `Grab(true)`
(release with `Grab(false)`). Native XInput and IOKit handles return
`xpad.ErrNotImplemented` for these operations. `SendEvent()` writes evdev
events on Linux; Windows accepts only `EVFF` effect playback.

### LED control

`caps.LED` indicates that the package found an LED, not that the
user can write its sysfs `brightness` file. If a receiver exposes multiple
candidate LEDs, the package leaves the association unset rather than guessing.

```go
package main

import "github.com/roryl23/xpad-go"

func main() {
	devices, err := xpad.FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(xpad.ErrNotFound)
	}

	info := devices[0]
	if err := info.SetLED(xpad.LEDPlayer1); err != nil {
		panic(err)
	}
}
```

| Command | Pattern |
| --- | --- |
| 0 | Off |
| 1 | Blink all, then restore the previous setting |
| 2–5 | Blink player 1–4, then stay on |
| 6–9 | Keep player 1–4 on |
| 10 | Rotate |
| 11 | Blink using the previous setting |
| 12 | Blink slowly using the previous setting |
| 13 | Rotate two lights |
| 14 | Blink all slowly until changed |
| 15 | Blink once, then restore the previous setting |

### Joystick API

`caps.Joystick` means a matching `/dev/input/js*` node was found,
not that the user can open it. Joystick events use axis and button numbers,
not evdev codes. The first events may describe initial state (`JoyEventInit`).

```go
package main

import (
	"fmt"

	"github.com/roryl23/xpad-go"
)

func main() {
	devices, err := xpad.FindXpadDevices()
	if err != nil {
		panic(err)
	}
	if len(devices) == 0 {
		panic(xpad.ErrNotFound)
	}

	js, err := devices[0].OpenJoystick()
	if err != nil {
		panic(err)
	}
	defer js.Close()

	evt, err := js.ReadEvent(-1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("type=%#x number=%d value=%d\n", evt.Type, evt.Number, evt.Value)
}
```

### Kernel module parameters

`GetModuleParams()` reads `dpad_to_buttons`, `triggers_to_buttons`,
`sticks_to_null` and `auto_poweroff` from `/sys/module/xpad/parameters`.
These settings apply to the module, not one controller. Availability and
write access depend on the kernel. Use individual helpers such as
`GetTriggersToButtons()` or `SetTriggersToButtons()` when you only need one
setting. `SetModuleParams()` writes all four in sequence and can leave earlier
changes in place if a later write fails.

## Tests

Run `go test ./...` on the target OS. CI runs on Linux, Windows and macOS,
including macOS with and without cgo. Linux integration tests skip checks
when the required controller or interface is unavailable. A passing CI run
does not establish hardware compatibility.

For the interactive Xbox 360 button test on Linux:

```bash
XPAD_INTERACTIVE=1 go test -run TestIntegrationControllerButtons -v
```

Set `XPAD_EVENT_PATH` to select an event device. Add `XPAD_JOYSTICK_PATH`
to override its joystick node. By itself, `XPAD_JOYSTICK_PATH` is only used
when discovery finds no matching device. `XPAD_INTERACTIVE_TIMEOUT` sets the
per-prompt timeout (default `10s`).

## Resources

- [Go package documentation](https://pkg.go.dev/github.com/roryl23/xpad-go)
- [Linux kernel xpad driver documentation](https://docs.kernel.org/input/devices/xpad.html)
- [Out-of-tree xpad driver](https://github.com/paroj/xpad)
