package helpers

type VecDeque[T any] struct {
	head   int
	len    int
	buffer []T
}

func (v *VecDeque[T]) Len() int {
	return v.len
}

func (v *VecDeque[T]) grow() {
	if v.len == len(v.buffer) {
		newLen := max(len(v.buffer)*2, 32)
		newBuffer := make([]T, newLen)
		filled := copy(newBuffer, v.buffer[v.head:])
		copy(newBuffer[filled:], v.buffer[:v.head])

		v.head = 0
		v.buffer = newBuffer
	}
}

func (v *VecDeque[T]) PushBack(elem T) {
	v.grow()
	nextPos := v.head + v.len
	if nextPos >= len(v.buffer) {
		nextPos -= len(v.buffer)
	}

	v.buffer[nextPos] = elem
	v.len += 1
}

func (v *VecDeque[T]) PopFront() T {
	var elem T
	if v.len == 0 {
		// don't do this
		return elem
	}

	elem = v.buffer[v.head]
	v.head += 1
	v.len -= 1
	if v.head == len(v.buffer) {
		v.head = 0
	}

	return elem
}

func (v *VecDeque[T]) PopBack() T {
	var elem T
	if v.len == 0 {
		// don't do this
		return elem
	}

	lastPos := v.head + v.len - 1
	if lastPos >= len(v.buffer) {
		lastPos -= len(v.buffer)
	}

	elem = v.buffer[lastPos]
	v.len -= 1

	return elem
}
