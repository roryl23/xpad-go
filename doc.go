// Package xpad provides Go bindings for Xbox-compatible controllers.
//
// Use [Device.State] to sample normalized controls, [Device.Capabilities] to
// check device features, and [Device.ReadEvent] for individual input changes.
//
// On Linux it exposes the kernel xpad driver's evdev input events, joystick
// APIs, force-feedback rumble, LED control via sysfs, and module parameter
// helpers. On Windows it exposes connected XInput controllers as xinput://N
// devices with polled input events and rumble support. On macOS it exposes
// IOKit HID game controllers as iokit://... devices with polled input events.
package xpad
