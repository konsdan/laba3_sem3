// doubly_linked_list.go
package ds

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type dNode[T any] struct {
	data T
	prev *dNode[T]
	next *dNode[T]
}

type DoublyLinkedList[T any] struct {
	head  *dNode[T]
	tail  *dNode[T]
	count int
}

func NewDoublyLinkedList[T any]() *DoublyLinkedList[T] { return &DoublyLinkedList[T]{} }

func (l *DoublyLinkedList[T]) Size() int   { return l.count }
func (l *DoublyLinkedList[T]) Empty() bool { return l.count == 0 }

func (l *DoublyLinkedList[T]) linkBefore(pos, n *dNode[T]) {
	n.next = pos
	if pos != nil {
		n.prev = pos.prev
		if pos.prev != nil {
			pos.prev.next = n
		} else {
			l.head = n
		}
		pos.prev = n
	} else {
		n.prev = l.tail
		if l.tail != nil {
			l.tail.next = n
		} else {
			l.head = n
		}
		l.tail = n
	}
	l.count++
}

func (l *DoublyLinkedList[T]) unlink(n *dNode[T]) {
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		l.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	l.count--
}

func (l *DoublyLinkedList[T]) PushFront(v T) { l.linkBefore(l.head, &dNode[T]{data: v}) }
func (l *DoublyLinkedList[T]) PushBack(v T)  { l.linkBefore(nil, &dNode[T]{data: v}) }

func (l *DoublyLinkedList[T]) PushAfter(anchor, v T) bool {
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, anchor) {
			l.linkBefore(p.next, &dNode[T]{data: v})
			return true
		}
	}
	return false
}

func (l *DoublyLinkedList[T]) PushBefore(anchor, v T) bool {
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, anchor) {
			l.linkBefore(p, &dNode[T]{data: v})
			return true
		}
	}
	return false
}

func (l *DoublyLinkedList[T]) DelFirst() {
	if l.head != nil {
		l.unlink(l.head)
	}
}

func (l *DoublyLinkedList[T]) DelLast() {
	if l.tail != nil {
		l.unlink(l.tail)
	}
}

func (l *DoublyLinkedList[T]) DelAfter(anchor T) (T, bool) {
	var zero T
	for p := l.head; p != nil && p.next != nil; p = p.next {
		if eq(p.data, anchor) {
			v := p.next.data
			l.unlink(p.next)
			return v, true
		}
	}
	return zero, false
}

func (l *DoublyLinkedList[T]) DelBefore(anchor T) (T, bool) {
	var zero T
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, anchor) && p.prev != nil {
			v := p.prev.data
			l.unlink(p.prev)
			return v, true
		}
	}
	return zero, false
}

func (l *DoublyLinkedList[T]) DelValue(v T) {
	for p := l.head; p != nil; p = p.next {
		if eq(p.data, v) {
			l.unlink(p)
			return
		}
	}
}

func (l *DoublyLinkedList[T]) GetFirst() (T, error) {
	if l.head == nil {
		var zero T
		return zero, errors.New("DoublyLinkedList::get_first")
	}
	return l.head.data, nil
}

func (l *DoublyLinkedList[T]) GetLast() (T, error) {
	if l.tail == nil {
		var zero T
		return zero, errors.New("DoublyLinkedList::get_last")
	}
	return l.tail.data, nil
}

func (l *DoublyLinkedList[T]) Get(i int) (T, error) {
	if i < 0 || i >= l.count {
		var zero T
		return zero, errors.New("DoublyLinkedList::operator[]")
	}
	if i < l.count/2 {
		p := l.head
		for ; i > 0; i-- {
			p = p.next
		}
		return p.data, nil
	}
	p := l.tail
	for j := l.count - 1; j > i; j-- {
		p = p.prev
	}
	return p.data, nil
}

func (l *DoublyLinkedList[T]) Clear() {
	l.head, l.tail, l.count = nil, nil, 0
}

func (l *DoublyLinkedList[T]) SerializeText() string {
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(l.count))
	for p := l.head; p != nil; p = p.next {
		sb.WriteByte(' ')
		sb.WriteString(fmt.Sprint(p.data))
	}
	return sb.String()
}

func (l *DoublyLinkedList[T]) SerializeBinary() []byte {
	out := make([]byte, 8)
	writeU64(out, uint64(l.count))
	for p := l.head; p != nil; p = p.next {
		WriteValue(&out, p.data)
	}
	return out
}

func DeserializeDoublyLinkedListTextInt(s string) (*DoublyLinkedList[int], error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil, errors.New("deserialize: empty input")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 0 || len(fields)-1 < n {
		return nil, errors.New("deserialize: bad header")
	}
	l := NewDoublyLinkedList[int]()
	for i := 0; i < n; i++ {
		v, _ := strconv.Atoi(fields[i+1])
		l.PushBack(v)
	}
	return l, nil
}

func DeserializeDoublyLinkedListBinaryInt(data []byte) (*DoublyLinkedList[int], error) {
	if len(data) < 8 {
		return nil, errors.New("deserialize: too short")
	}
	n := int(readU64(data))
	pos := 8
	l := NewDoublyLinkedList[int]()
	for i := 0; i < n; i++ {
		v, err := readBinInt(data, &pos)
		if err != nil {
			return nil, err
		}
		l.PushBack(v)
	}
	return l, nil
}
