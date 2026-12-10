// queue.go
package ds

import "errors"

type Queue[T any] struct {
	list SinglyLinkedList[T]
}

func NewQueue[T any]() *Queue[T] { return &Queue[T]{} }

func (q *Queue[T]) Push(v T) { q.list.PushBack(v) }
func (q *Queue[T]) Pop() error {
	if q.list.Empty() {
		return errors.New("Queue::pop")
	}
	q.list.DelFirst()
	return nil
}

func (q *Queue[T]) Front() (T, error) {
	if q.list.Empty() {
		var zero T
		return zero, errors.New("Queue::front")
	}
	return q.list.GetFirst()
}

func (q *Queue[T]) Back() (T, error) {
	if q.list.Empty() {
		var zero T
		return zero, errors.New("Queue::back")
	}
	return q.list.GetLast()
}

func (q *Queue[T]) Empty() bool { return q.list.Empty() }
func (q *Queue[T]) Size() int   { return q.list.Size() }
func (q *Queue[T]) Clear()      { q.list.Clear() }

func (q *Queue[T]) SerializeText() string   { return q.list.SerializeText() }
func (q *Queue[T]) SerializeBinary() []byte { return q.list.SerializeBinary() }

func DeserializeQueueTextInt(s string) (*Queue[int], error) {
	l, err := DeserializeSinglyLinkedListTextInt(s)
	if err != nil {
		return nil, err
	}
	q := NewQueue[int]()
	for i := 0; i < l.Size(); i++ {
		v, _ := l.Get(i)
		q.Push(v)
	}
	return q, nil
}

func DeserializeQueueBinaryInt(data []byte) (*Queue[int], error) {
	l, err := DeserializeSinglyLinkedListBinaryInt(data)
	if err != nil {
		return nil, err
	}
	q := NewQueue[int]()
	for i := 0; i < l.Size(); i++ {
		v, _ := l.Get(i)
		q.Push(v)
	}
	return q, nil
}
