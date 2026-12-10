package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueue_Basic(t *testing.T) {
	q := ds.NewQueue[int]()
	assert.True(t, q.Empty())

	q.Push(1)
	q.Push(2)
	q.Push(3)
	assert.Equal(t, 3, q.Size())

	v, err := q.Front()
	require.NoError(t, err)
	assert.Equal(t, 1, v)

	v, err = q.Back()
	require.NoError(t, err)
	assert.Equal(t, 3, v)

	require.NoError(t, q.Pop())
	v, _ = q.Front()
	assert.Equal(t, 2, v)
}

func TestQueue_PopEmpty(t *testing.T) {
	q := ds.NewQueue[int]()
	assert.Error(t, q.Pop())
	_, err := q.Front()
	assert.Error(t, err)
	_, err = q.Back()
	assert.Error(t, err)
}

func TestQueue_SerializeClear(t *testing.T) {
	q := ds.NewQueue[int]()
	for i := 0; i < 3; i++ {
		q.Push(i)
	}
	assert.NotEmpty(t, q.SerializeText())
	assert.GreaterOrEqual(t, len(q.SerializeBinary()), 8)
	q.Clear()
	assert.True(t, q.Empty())
}

func TestQueue_DeserializeText(t *testing.T) {
	q, err := ds.DeserializeQueueTextInt("3 1 2 3")
	require.NoError(t, err)
	require.Equal(t, 3, q.Size())

	v, _ := q.Front()
	assert.Equal(t, 1, v)
	v, _ = q.Back()
	assert.Equal(t, 3, v)

	require.NoError(t, q.Pop())
	v, _ = q.Front()
	assert.Equal(t, 2, v)

	_, err = ds.DeserializeQueueTextInt("bad")
	assert.Error(t, err)
}

func TestQueue_DeserializeBinary(t *testing.T) {
	data := append(makeBinHeader(3),
		append(makeBinInt(7), append(makeBinInt(8), makeBinInt(9)...)...)...)
	q, err := ds.DeserializeQueueBinaryInt(data)
	require.NoError(t, err)
	require.Equal(t, 3, q.Size())
	v, _ := q.Front()
	assert.Equal(t, 7, v)
	v, _ = q.Back()
	assert.Equal(t, 9, v)
}
