//go:build darwin && !cgo

package xpad

type darwinHIDDevice struct{}

type darwinHIDElementInfo struct {
	UsagePage  uint32
	Usage      uint32
	Type       uint32
	LogicalMin int32
	LogicalMax int32
	Value      int32
}

func darwinHIDListDevices() ([]DeviceInfo, error) {
	return nil, ErrNotImplemented
}

func darwinHIDOpen(path string) (*darwinHIDDevice, error) {
	return nil, ErrNotImplemented
}

func (d *darwinHIDDevice) close() error {
	return nil
}

func (d *darwinHIDDevice) elementInfos() ([]darwinHIDElementInfo, error) {
	return nil, ErrNotImplemented
}

func (d *darwinHIDDevice) pollValues(values []int32) error {
	return ErrNotImplemented
}
