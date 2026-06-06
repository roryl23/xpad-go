//go:build windows

package xpad

func openPath(path string) (*Device, error) {
	if index, ok := parseXInputPath(path); ok {
		return openXInput(index, path)
	}

	file, readOnly, err := openReadWriteOrReadOnly(path)
	if err != nil {
		return nil, err
	}
	return &Device{Path: path, file: file, readOnly: readOnly}, nil
}

func openXInput(index uint32, path string) (*Device, error) {
	state, err := xinputGetState(index)
	if err != nil {
		if isXInputNotConnected(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &Device{
		Path: path,
		platform: &xinputDevice{
			index:   index,
			name:    xinputControllerName(index),
			last:    state,
			effects: make(map[int16]RumbleEffect),
		},
	}, nil
}
