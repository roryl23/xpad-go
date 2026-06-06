//go:build windows

package xpad

// ListDevices scans connected XInput controllers.
func ListDevices() ([]DeviceInfo, error) {
	if err := xinput.available(); err != nil {
		return nil, err
	}

	infos := make([]DeviceInfo, 0, xinputMaxControllers)
	for index := uint32(0); index < xinputMaxControllers; index++ {
		if _, err := xinputGetState(index); err != nil {
			if isXInputNotConnected(err) {
				continue
			}
			return nil, err
		}

		path := xinputPath(index)
		infos = append(infos, DeviceInfo{
			Path:       path,
			DevicePath: path,
			Name:       xinputControllerName(index),
			Driver:     "xinput",
		})
	}
	return infos, nil
}

// FindXpadDevices returns connected XInput controllers.
func FindXpadDevices() ([]DeviceInfo, error) {
	return ListDevices()
}

// OpenFirstXpad opens the first connected XInput controller.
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
