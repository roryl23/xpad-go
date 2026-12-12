//go:build darwin && !cgo

package xpad

type darwinHIDDevice struct{}

func darwinHIDListDevices() ([]DeviceInfo, error) {
	return nil, ErrNotImplemented
}

func darwinHIDOpen(path string) (*darwinHIDDevice, error) {
	return nil, ErrNotImplemented
}

func (d *darwinHIDDevice) close() error {
	return nil
}

func (d *darwinHIDDevice) elements() ([]darwinElement, error) {
	return nil, ErrNotImplemented
}

func (d *darwinHIDDevice) pollValues(values []int32) error {
	return ErrNotImplemented
}
