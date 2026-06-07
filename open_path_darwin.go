//go:build darwin

package xpad

import "strings"

const darwinHIDPathPrefix = "iokit://"

func openPath(path string) (*Device, error) {
	if strings.HasPrefix(strings.ToLower(path), darwinHIDPathPrefix) {
		return openDarwinHID(path)
	}

	file, readOnly, err := openReadWriteOrReadOnly(path)
	if err != nil {
		return nil, err
	}
	return &Device{Path: path, file: file, readOnly: readOnly}, nil
}

func openDarwinHID(path string) (*Device, error) {
	hid, err := darwinHIDOpen(path)
	if err != nil {
		return nil, err
	}

	device, err := newDarwinDevice(path, hid)
	if err != nil {
		_ = hid.close()
		return nil, err
	}

	return &Device{Path: path, platform: device}, nil
}
