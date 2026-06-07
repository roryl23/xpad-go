//go:build darwin

package xpad

import "sort"

// ListDevices scans connected macOS IOKit HID game controllers.
func ListDevices() ([]DeviceInfo, error) {
	infos, err := darwinHIDListDevices()
	if err != nil {
		return nil, err
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Path < infos[j].Path
	})
	return infos, nil
}

// FindXpadDevices returns discovered controllers that look Xbox-compatible.
func FindXpadDevices() ([]DeviceInfo, error) {
	infos, err := ListDevices()
	if err != nil {
		return nil, err
	}
	filtered := make([]DeviceInfo, 0, len(infos))
	for _, info := range infos {
		if info.IsXpad() {
			filtered = append(filtered, info)
		}
	}
	return filtered, nil
}

// OpenFirstXpad opens the first Xbox-compatible controller discovered by IOKit.
func OpenFirstXpad() (*Device, error) {
	infos, err := FindXpadDevices()
	if err != nil {
		return nil, err
	}
	if len(infos) == 0 {
		return nil, ErrNotFound
	}
	return Open(infos[0].Path)
}
