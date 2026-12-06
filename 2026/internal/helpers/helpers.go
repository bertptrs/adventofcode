package helpers

import (
	"io"
	"strings"
)

func ReaderToString(r io.Reader) (string, error) {
	buf := new(strings.Builder)
	_, err := io.Copy(buf, r)
	return buf.String(), err
}

func AbsInt(n int) int {
	if n < 0 {
		return -n
	} else {
		return n
	}
}

func SliceReserve[E any](s []E, capacity int) []E {
	if cap(s) >= capacity {
		// Nothing to do
		return s
	} else {
		temp := make([]E, len(s), capacity)
		copy(temp, s)
		return temp
	}
}
