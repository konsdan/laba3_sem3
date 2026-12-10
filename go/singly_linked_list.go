// singly_linked_list.go
package ds

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type sNode[T any] struct {
	data T
	next *sNode[T]
}

type SinglyLinkedList[T any] struct {
	head  *sNode[T]
	tail  *sNode[T]
	count int
}

func NewSinglyLinkedList[T any]() *SinglyLinkedList[T] { return &SinglyLinkedList[T]{} }

func (l *SinglyLinkedList[T]) Size() int   { return l.count }
func (l *SinglyLinkedList[T]) Empty() bool { return l.count == 0 }

func (l *SinglyLinkedList[T]) PushFront(v T) {
	n := &sNode[T]{data: v, next: l.head}
	l.head = n
	if l.tail == nil {
		l.tail = n
	}
	l.count++
}

func (l *SinglyLinkedList[T]) PushBack(v T) {
	n := &sNode[T]{data: v}
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.count++
}

func (l *SinglyLinkedList[T]) PushAfter(anchor, v T) bool {
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, anchor) {
			n := &sNode[T]{data: v, next: p.next}
			p.next = n
			if p == l.tail {
				l.tail = n
			}
			l.count++
			return true
		}
	}
	return false
}

func (l *SinglyLinkedList[T]) PushBefore(anchor, v T) bool {
	var prev *sNode[T]
	for p := l.head; p != nil; prev, p = p, p.next {
		if eq(p.data, anchor) {
			n := &sNode[T]{data: v, next: p}
			if prev != nil {
				prev.next = n
			} else {
				l.head = n
			}
			l.count++
			return true
		}
	}
	return false
}

func (l *SinglyLinkedList[T]) DelFirst() {
	if l.head == nil {
		return
	}
	l.head = l.head.next
	if l.head == nil {
		l.tail = nil
	}
	l.count--
}

func (l *SinglyLinkedList[T]) DelLast() {
	if l.head == nil {
		return
	}
	if l.head == l.tail {
		l.head, l.tail = nil, nil
		l.count--
		return
	}
	p := l.head
	for p.next != l.tail {
		p = p.next
	}
	p.next = nil
	l.tail = p
	l.count--
}

func (l *SinglyLinkedList[T]) DelAfter(anchor T) (T, bool) {
	var zero T
	for p := l.head; p != nil && p.next != nil; p = p.next {
		if eq(p.data, anchor) {
			victim := p.next
			v := victim.data
			p.next = victim.next
			if victim == l.tail {
				l.tail = p
			}
			l.count--
			return v, true
		}
	}
	return zero, false
}

func (l *SinglyLinkedList[T]) DelBefore(anchor T) (T, bool) {
	var zero T
	var prev *sNode[T]
	cur := l.head
	for cur != nil && !eq(cur.data, anchor) {
		prev = cur
		cur = cur.next
	}
	if cur == nil || prev == nil {
		return zero, false
	}
	var preprev *sNode[T]
	for p := l.head; p != prev; preprev, p = p, p.next {
	}
	if preprev != nil {
		preprev.next = cur
	} else {
		l.head = cur
	}
	v := prev.data
	l.count--
	return v, true
}

func (l *SinglyLinkedList[T]) DelValue(v T) {
	var prev *sNode[T]
	for p := l.head; p != nil; prev, p = p, p.next {
		if eq(p.data, v) {
			if prev != nil {
				prev.next = p.next
			} else {
				l.head = p.next
			}
			if p == l.tail {
				l.tail = prev
			}
			l.count--
			return
		}
	}
}

func (l *SinglyLinkedList[T]) GetFirst() (T, error) {
	if l.head == nil {
		var zero T
		return zero, errors.New("SinglyLinkedList::get_first")
	}
	return l.head.data, nil
}

func (l *SinglyLinkedList[T]) GetLast() (T, error) {
	if l.tail == nil {
		var zero T
		return zero, errors.New("SinglyLinkedList::get_last")
	}
	return l.tail.data, nil
}

func (l *SinglyLinkedList[T]) Get(i int) (T, error) {
	p := l.head
	for p != nil && i > 0 {
		p = p.next
		i--
	}
	if p == nil {
		var zero T
		return zero, errors.New("SinglyLinkedList::operator[]")
	}
	return p.data, nil
}

func (l *SinglyLinkedList[T]) Find(v T) int {
	i := 0
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, v) {
			return i
		}
		i++
	}
	return l.count
}

func (l *SinglyLinkedList[T]) Clear() {
	l.head, l.tail, l.count = nil, nil, 0
}

func (l *SinglyLinkedList[T]) SerializeText() string {
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(l.count))
	for p := l.head; p != nil; p = p.next {
		sb.WriteByte(' ')
		sb.WriteString(fmt.Sprint(p.data))
	}
	return sb.String()
}

func (l *SinglyLinkedList[T]) SerializeBinary() []byte {
	out := make([]byte, 8)
	writeU64(out, uint64(l.count))
	for p := l.head; p != nil; p = p.next {
		WriteValue(&out, p.data)
	}
	return out
}

func DeserializeSinglyLinkedListTextInt(s string) (*SinglyLinkedList[int], error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil, errors.New("deserialize: empty input")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 0 || len(fields)-1 < n {
		return nil, errors.New("deserialize: bad header")
	}
	l := NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[i+1])
		l.PushBack(v)
	}
	return l, nil
}

func DeserializeSinglyLinkedListBinaryInt(data []byte) (*SinglyLinkedList[int], error) {
	if len(data) < 8 {
		return nil, errors.New("deserialize: too short")
	}
	n := int(readU64(data))
	pos := 8
	l := NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		v, err := readBinInt(data, &pos)
		if err != nil {
			return nil, err
		}
		l.PushBack(v)
	}
	return l, nil
}
