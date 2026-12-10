// dynamic_array.go
package ds

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type DynamicArray[T any] struct {
	data []T
}

func NewDynamicArray[T any]() *DynamicArray[T] { return &DynamicArray[T]{} }

func NewDynamicArrayCap[T any](cap int) *DynamicArray[T] {
	return &DynamicArray[T]{data: make([]T, 0, cap)}
}

func (a *DynamicArray[T]) Size() int     { return len(a.data) }
func (a *DynamicArray[T]) Empty() bool   { return len(a.data) == 0 }
func (a *DynamicArray[T]) Capacity() int { return cap(a.data) }

func (a *DynamicArray[T]) At(i int) (T, error) {
	if i < 0 || i >= len(a.data) {
		var zero T
		return zero, errors.New("DynamicArray::at: out of range")
	}
	return a.data[i], nil
}

func (a *DynamicArray[T]) Get(i int) T { return a.data[i] }

func (a *DynamicArray[T]) Front() T { return a.data[0] }
func (a *DynamicArray[T]) Back() T  { return a.data[len(a.data)-1] }

func (a *DynamicArray[T]) Reserve(n int) {
	if n <= cap(a.data) {
		return
	}
	nd := make([]T, len(a.data), n)
	copy(nd, a.data)
	a.data = nd
}

func (a *DynamicArray[T]) PushBack(v T) { a.data = append(a.data, v) }

func (a *DynamicArray[T]) PopBack() {
	if len(a.data) == 0 {
		return
	}
	var zero T
	a.data[len(a.data)-1] = zero
	a.data = a.data[:len(a.data)-1]
}

func (a *DynamicArray[T]) Clear() {
	var zero T
	for i := range a.data {
		a.data[i] = zero
	}
	a.data = a.data[:0]
}

func (a *DynamicArray[T]) Resize(n int) {
	if n > cap(a.data) {
		a.Reserve(n)
	}
	if n < len(a.data) {
		var zero T
		for i := n; i < len(a.data); i++ {
			a.data[i] = zero
		}
		a.data = a.data[:n]
	} else {
		for len(a.data) < n {
			var zero T
			a.data = append(a.data, zero)
		}
	}
}

func (a *DynamicArray[T]) Swap(other *DynamicArray[T]) {
	a.data, other.data = other.data, a.data
}

func (a *DynamicArray[T]) ShrinkToFit() {
	if len(a.data) == cap(a.data) {
		return
	}
	nd := make([]T, len(a.data))
	copy(nd, a.data)
	a.data = nd
}

func (a *DynamicArray[T]) SerializeText() string {
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(len(a.data)))
	for _, v := range a.data {
		sb.WriteByte(' ')
		sb.WriteString(fmt.Sprint(v))
	}
	return sb.String()
}

func (a *DynamicArray[T]) SerializeBinary() []byte {
	out := make([]byte, 8)
	writeU64(out, uint64(len(a.data)))
	for _, v := range a.data {
		WriteValue(&out, v)
	}
	return out
}

func DeserializeDynamicArrayTextInt(s string) (*DynamicArray[int], error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil, errors.New("deserialize: empty input")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 0 {
		return nil, fmt.Errorf("deserialize: bad count %q", fields[0])
	}
	if len(fields)-1 < n {
		return nil, fmt.Errorf("deserialize: expected %d elements, got %d", n, len(fields)-1)
	}
	a := NewDynamicArrayCap[int](n)
	for i := 0; i < n; i++ {
		v, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return nil, err
		}
		a.PushBack(v)
	}
	return a, nil
}

func DeserializeDynamicArrayBinaryInt(data []byte) (*DynamicArray[int], error) {
	if len(data) < 8 {
		return nil, errors.New("deserialize: too short")
	}
	n := int(readU64(data))
	pos := 8
	a := NewDynamicArrayCap[int](n)
	for i := 0; i < n; i++ {
		v, err := readBinInt(data, &pos)
		if err != nil {
			return nil, err
		}
		a.PushBack(v)
	}
	return a, nil
}
