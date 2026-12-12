//go:build linux

package xpad

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestEvdevKeyState(t *testing.T) {
	var keys [KeyMax/8 + 1]byte
	for _, code := range []uint16{BTNA, BTNB, BTNMode, BTNTL2, BTNDPadUp, BTNTriggerHappy2, BTNTriggerHappy8} {
		keys[code/8] |= 1 << (code % 8)
	}
	want := ControllerState{
		Buttons:     Buttons{A: true, B: true, Guide: true},
		DPad:        DPad{Up: true, Right: true},
		LeftTrigger: 1,
	}
	if got := evdevKeyState(keys[:]); got != want {
		t.Fatalf("pressed keys: got %+v, want %+v", got, want)
	}
}

func TestEvdevReaderIsolation(t *testing.T) {
	// A duplicated descriptor shares a file offset just as it shares an
	// evdev client queue. Reopening the pathname could select another device.
	path := filepath.Join(t.TempDir(), "event0")
	if err := os.WriteFile(path, []byte("ab"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	reader, err := d.platform.(*evdevReader).open(d.file.Fd())
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []*os.File{reader, d.file} {
		var b [1]byte
		if _, err := file.Read(b[:]); err != nil || b[0] != 'a' {
			t.Fatalf("read from %s: got %q, %v; want independent offsets", file.Name(), b, err)
		}
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	// Unlike Stat, Close translates the poller's closed-file error to os.ErrClosed.
	if err := reader.Close(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("reader.Close() after Device.Close() = %v, want os.ErrClosed", err)
	}
}

func TestInputAccessories(t *testing.T) {
	usb := t.TempDir()
	intf := filepath.Join(usb, "1-1:1.0")
	input := filepath.Join(intf, "input", "input17")
	for _, path := range []string{
		filepath.Join(input, "js5"),
		filepath.Join(intf, "input", "input18", "js6"),
		filepath.Join(usb, "leds", "xpad2"),
	} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/sys/bus/usb/drivers/xpad", filepath.Join(intf, "driver")); err != nil {
		t.Fatal(err)
	}
	js, led := inputAccessories(input)
	if js != "/dev/input/js5" || led != "/sys/class/leds/xpad2" {
		t.Fatalf("got joystick %q, LED %q", js, led)
	}
	if err := os.Mkdir(filepath.Join(usb, "leds", "xpad7"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, led := inputAccessories(input); led != "" {
		t.Fatalf("assigned ambiguous wireless LED %q", led)
	}
}

func TestLinuxIoctlSizes(t *testing.T) {
	// The input ABI uses 44 bytes for struct ff_effect on 32-bit targets
	// and 48 bytes on 64-bit targets (the union contains a pointer).
	ffSize := uint(44)
	if strconv.IntSize == 64 {
		ffSize = 48
	}
	for _, tc := range []struct {
		name string
		req  uint
		size uint
	}{
		{"EVIOCGABS", evioCGABS(ABSX), 24},
		{"EVIOCGID", evioCGID(), 8},
		{"EVIOCSFF", evioCSFF(), ffSize},
		{"EVIOCGRAB", evioCGRAB(), 4},
		{"JSIOCGAXES", jsioCGAXES(), 1},
		{"JSIOCGCORR", jsioCGCORR(), 36},
		{"JSIOCGBTNMAP", jsioCGBTNMAP(), 1024},
	} {
		if size := tc.req >> 16 & 0x3fff; size != tc.size {
			t.Errorf("%s encodes %d bytes, want %d", tc.name, size, tc.size)
		}
	}
}
