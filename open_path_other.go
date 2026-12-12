//go:build !linux && !windows && !darwin

package xpad

func openPath(path string) (*Device, error) {
	file, readOnly, err := openReadWriteOrReadOnly(path)
	if err != nil {
		return nil, err
	}
	return &Device{Path: path, file: file, readOnly: readOnly}, nil
}
