package main

import (
	"bytes"
	"errors"
	"io"
)

func Contains(r io.Reader, seq []byte) (bool, error) {
	if len(seq) == 0 {
		return false, errors.New("empty sequence")
	}

	buffer := make([]byte, 4096)
	window := make([]byte, 0, len(seq))

	for {
		n, err := r.Read(buffer)
		if err != nil && err != io.EOF {
			return false, err
		}

		data := append(window, buffer[:n]...)
		if bytes.Contains(data, seq) {
			return true, nil
		}

		if err == io.EOF {
			return false, nil
		}

		if len(data) >= len(seq) {
			window = data[len(data)-len(seq)+1:]
		} else {
			window = data
		}
	}
}
