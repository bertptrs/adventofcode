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

type BitSet struct {
	data []uint64
}

func NewBitSet(maxElement int) BitSet {
	return BitSet{
		data: make([]uint64, (maxElement+63)/64),
	}
}

func (b *BitSet) Insert(element int) {
	index := element / 64
	bit := element % 64

	b.data[index] |= (1 << bit)
}

func (b *BitSet) Contains(element int) bool {
	index := element / 64
	if index > len(b.data) {
		return false
	}

	bit := element % 64

	return (b.data[index] & (1 << bit)) != 0
}
