package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStack_Basic(t *testing.T) {
	s := ds.NewStack[int]()
	assert.True(t, s.Empty())

	s.Push(1)
	s.Push(2)
	s.Push(3)
	assert.Equal(t, 3, s.Size())

	v, err := s.Top()
	require.NoError(t, err)
	assert.Equal(t, 3, v)

	require.NoError(t, s.Pop())
	v, _ = s.Top()
	assert.Equal(t, 2, v)
}

func TestStack_PopEmpty(t *testing.T) {
	s := ds.NewStack[int]()
	assert.Error(t, s.Pop())
	_, err := s.Top()
	assert.Error(t, err)
}

func TestStack_SerializeClear(t *testing.T) {
	s := ds.NewStack[int]()
	for i := 0; i < 3; i++ {
		s.Push(i)
	}
	assert.NotEmpty(t, s.SerializeText())
	assert.GreaterOrEqual(t, len(s.SerializeBinary()), 8)
	s.Clear()
	assert.True(t, s.Empty())
}

func TestStack_DeserializeText(t *testing.T) {
	s, err := ds.DeserializeStackTextInt("3 1 2 3")
	require.NoError(t, err)
	require.Equal(t, 3, s.Size())

	v, _ := s.Top()
	assert.Equal(t, 3, v)

	require.NoError(t, s.Pop())
	v, _ = s.Top()
	assert.Equal(t, 2, v)

	_, err = ds.DeserializeStackTextInt("1") // count=1, но элементов нет
	assert.Error(t, err)
}

func TestStack_DeserializeBinary(t *testing.T) {
	data := append(makeBinHeader(3),
		append(makeBinInt(7), append(makeBinInt(8), makeBinInt(9)...)...)...)
	s, err := ds.DeserializeStackBinaryInt(data)
	require.NoError(t, err)
	require.Equal(t, 3, s.Size())
	v, _ := s.Top()
	assert.Equal(t, 9, v)
}
