// hashset.go
package ds

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func fmix64(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}

func hashBytes(data []byte) uint64 {
	h := uint64(1469598103934665603)
	const prime = uint64(1099511628211)
	for _, b := range data {
		h ^= uint64(b)
		h *= prime
	}
	return fmix64(h)
}

func hashKey(v interface{}) uint64 {
	switch x := v.(type) {
	case string:
		return hashBytes([]byte(x))
	case int:
		return hashBytes(itob(int64(x)))
	case int32:
		return hashBytes(itob(int64(x)))
	case int64:
		return hashBytes(itob(x))
	case uint32:
		return hashBytes(itob(int64(x)))
	case uint64:
		return hashBytes(itob(int64(x)))
	case float64:
		if x == 0 {
			x = 0
		}
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(x))
		return hashBytes(b[:])
	case float32:
		return hashKey(float64(x))
	default:
		panic(fmt.Sprintf("hashKey: unsupported type %T", v))
	}
}

func itob(v int64) []byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	return b[:]
}

const (
	maxLoadFactor = 0.75
	minCapacity   = 8
)

type HashSet[T any] struct {
	table DynamicArray[SinglyLinkedList[T]]
	count int
}

func NewHashSet[T any](capacity int) *HashSet[T] {
	if capacity <= 0 {
		capacity = minCapacity
	}
	h := &HashSet[T]{}
	h.table.Resize(capacity)
	return h
}

func (h *HashSet[T]) bucketIndex(v T, cap int) int {
	return int(hashKey(v) & uint64(cap-1))
}

func (h *HashSet[T]) rehash(newCap int) {
	if newCap < minCapacity {
		newCap = minCapacity
	}
	newTable := make([]SinglyLinkedList[T], newCap)
	for i := 0; i < h.table.Size(); i++ {
		b := &h.table.data[i]
		for !b.Empty() {
			v, _ := b.Get(0)
			b.DelFirst()
			idx := h.bucketIndex(v, newCap)
			newTable[idx].PushFront(v)
		}
	}
	h.table.data = newTable
}

func (h *HashSet[T]) Insert(v T) bool {
	if float64(h.count+1)/float64(h.table.Size()) > maxLoadFactor {
		h.rehash(h.table.Size() * 2)
	}
	idx := h.bucketIndex(v, h.table.Size())
	b := &h.table.data[idx]
	if b.Find(v) != b.Size() {
		return false
	}
	b.PushFront(v)
	h.count++
	return true
}

func (h *HashSet[T]) Erase(v T) bool {
	if h.table.Size() == 0 {
		return false
	}
	idx := h.bucketIndex(v, h.table.Size())
	b := &h.table.data[idx]
	if b.Find(v) == b.Size() {
		return false
	}
	b.DelValue(v)
	h.count--
	return true
}

func (h *HashSet[T]) Contains(v T) bool {
	if h.table.Size() == 0 {
		return false
	}
	idx := h.bucketIndex(v, h.table.Size())
	b := &h.table.data[idx]
	return b.Find(v) != b.Size()
}

func (h *HashSet[T]) Size() int   { return h.count }
func (h *HashSet[T]) Empty() bool { return h.count == 0 }

func (h *HashSet[T]) LoadFactor() float64 {
	if h.table.Size() == 0 {
		return 0
	}
	return float64(h.count) / float64(h.table.Size())
}

func (h *HashSet[T]) Collect(out *DynamicArray[T]) {
	for i := 0; i < h.table.Size(); i++ {
		b := &h.table.data[i]
		for j := 0; j < b.Size(); j++ {
			v, _ := b.Get(j)
			out.PushBack(v)
		}
	}
}

func (h *HashSet[T]) SerializeText() string {
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(h.count))
	for i := 0; i < h.table.Size(); i++ {
		b := &h.table.data[i]
		for j := 0; j < b.Size(); j++ {
			v, _ := b.Get(j)
			sb.WriteByte(' ')
			sb.WriteString(fmt.Sprint(v))
		}
	}
	return sb.String()
}

func (h *HashSet[T]) SerializeBinary() []byte {
	out := make([]byte, 8)
	writeU64(out, uint64(h.count))
	for i := 0; i < h.table.Size(); i++ {
		b := &h.table.data[i]
		for j := 0; j < b.Size(); j++ {
			v, _ := b.Get(j)
			WriteValue(&out, v)
		}
	}
	return out
}

func DeserializeHashSetTextInt(s string) (*HashSet[int], error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil, errors.New("deserialize: empty input")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 0 || len(fields)-1 < n {
		return nil, errors.New("deserialize: bad header")
	}
	h := NewHashSet[int](n*2 + 8)
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[i+1])
		h.Insert(v)
	}
	return h, nil
}

func DeserializeHashSetBinaryInt(data []byte) (*HashSet[int], error) {
	if len(data) < 8 {
		return nil, errors.New("deserialize: too short")
	}
	n := int(readU64(data))
	pos := 8
	h := NewHashSet[int](n*2 + 8)
	for i := 0; i < n; i++ {
		v, err := readBinInt(data, &pos)
		if err != nil {
			return nil, err
		}
		h.Insert(v)
	}
	return h, nil
}
