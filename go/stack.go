// stack.go
package ds

import "errors"

type Stack[T any] struct {
	data DynamicArray[T]
}

func NewStack[T any]() *Stack[T] { return &Stack[T]{} }

func (s *Stack[T]) Push(v T) { s.data.PushBack(v) }

func (s *Stack[T]) Pop() error {
	if s.data.Empty() {
		return errors.New("Stack::pop")
	}
	s.data.PopBack()
	return nil
}

func (s *Stack[T]) Top() (T, error) {
	if s.data.Empty() {
		var zero T
		return zero, errors.New("Stack::top")
	}
	return s.data.Back(), nil
}

func (s *Stack[T]) Empty() bool { return s.data.Empty() }
func (s *Stack[T]) Size() int   { return s.data.Size() }
func (s *Stack[T]) Clear()      { s.data.Clear() }

func (s *Stack[T]) SerializeText() string   { return s.data.SerializeText() }
func (s *Stack[T]) SerializeBinary() []byte { return s.data.SerializeBinary() }

func DeserializeStackTextInt(s string) (*Stack[int], error) {
	a, err := DeserializeDynamicArrayTextInt(s)
	if err != nil {
		return nil, err
	}
	st := NewStack[int]()
	for i := 0; i < a.Size(); i++ {
		st.Push(a.Get(i))
	}
	return st, nil
}

func DeserializeStackBinaryInt(data []byte) (*Stack[int], error) {
	a, err := DeserializeDynamicArrayBinaryInt(data)
	if err != nil {
		return nil, err
	}
	st := NewStack[int]()
	for i := 0; i < a.Size(); i++ {
		st.Push(a.Get(i))
	}
	return st, nil
}
