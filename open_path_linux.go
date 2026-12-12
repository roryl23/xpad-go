//go:build linux

package xpad

import (
	"os"
	"strconv"
	"sync"
)

func openPath(path string) (*Device, error) {
	file, readOnly, err := openReadWriteOrReadOnly(path)
	if err != nil {
		return nil, err
	}
	return &Device{Path: path, file: file, readOnly: readOnly, platform: &evdevReader{}}, nil
}

// EVIOCGKEY flushes pending key events from the calling evdev client. Open
// another client lazily; dup would still share the ReadEvent queue.
type evdevReader struct {
	mu   sync.Mutex
	file *os.File
}

func procFDPath(fd uintptr) string {
	return "/proc/self/fd/" + strconv.FormatUint(uint64(fd), 10)
}

func (r *evdevReader) open(fd uintptr) (*os.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		file, err := os.Open(procFDPath(fd))
		if err != nil {
			return nil, err
		}
		r.file = file
	}
	return r.file, nil
}

func (r *evdevReader) close() error {
	if r.file == nil {
		return nil
	}
	return r.file.Close()
}
