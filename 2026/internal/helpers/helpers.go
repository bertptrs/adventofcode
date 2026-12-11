package helpers

import (
	"fmt"
	"io"
	"iter"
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

func PrintGrid(grid []byte, width int) {
	height := len(grid) / width
	for y := range height {
		fmt.Println(string(grid[y*width : y*width+width]))
	}
}

func SliceFill[E any](s []E, val E) {
	if len(s) == 0 {
		return
	}

	s[0] = val
	for written := 1; written < len(s); written *= 2 {
		copy(s[written:], s[:written])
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

func (b *BitSet) Iter() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i, v := range b.data {
			if v == 0 {
				continue
			}
			for j := range 64 {
				if (v & (1 << j)) != 0 {
					if !yield(64*i + j) {
						return
					}
				}
			}
		}
	}
}

type Point2 struct {
	X, Y int
}

func NewPoint2(x, y int) Point2 {
	return Point2{X: x, Y: y}
}

func (p Point2) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}
