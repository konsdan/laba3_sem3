package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDLL_PushPop(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	assert.True(t, l.Empty())

	l.PushBack(1)
	l.PushBack(2)
	l.PushFront(0)
	assert.Equal(t, 3, l.Size())

	v, _ := l.GetFirst()
	assert.Equal(t, 0, v)
	v, _ = l.GetLast()
	assert.Equal(t, 2, v)

	l.DelFirst()
	assert.Equal(t, 2, l.Size())
	l.DelLast()
	assert.Equal(t, 1, l.Size())
	l.DelLast()
	assert.True(t, l.Empty())
	l.DelFirst() // no-op
	l.DelLast()  // no-op
}

func TestDLL_Get(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < 10; i++ {
		l.PushBack(i)
	}
	for i := 0; i < 10; i++ {
		v, err := l.Get(i)
		require.NoError(t, err)
		assert.Equal(t, i, v)
	}
	_, err := l.Get(10)
	assert.Error(t, err)
	_, err = l.Get(-1)
	assert.Error(t, err)
}

func TestDLL_GetEmpty(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	_, err := l.GetFirst()
	assert.Error(t, err)
	_, err = l.GetLast()
	assert.Error(t, err)
}

func TestDLL_PushAfterBefore(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	l.PushBack(1)
	l.PushBack(3)
	assert.True(t, l.PushAfter(1, 2))
	assert.False(t, l.PushAfter(999, 0))

	assert.True(t, l.PushBefore(3, 25))
	assert.False(t, l.PushBefore(999, 0))

	assert.Equal(t, 4, l.Size())
}

func TestDLL_DelAfterBefore(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}
	v, ok := l.DelAfter(2)
	assert.True(t, ok)
	assert.Equal(t, 3, v)

	v, ok = l.DelBefore(5)
	assert.True(t, ok)
	assert.Equal(t, 4, v)

	_, ok = l.DelAfter(999)
	assert.False(t, ok)
	_, ok = l.DelBefore(1)
	assert.False(t, ok)
}

func TestDLL_DelValueClear(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}
	l.DelValue(3)
	assert.Equal(t, 4, l.Size())
	l.DelValue(999)
	assert.Equal(t, 4, l.Size())
	l.Clear()
	assert.True(t, l.Empty())
}

func TestDLL_Serialize(t *testing.T) {
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < 3; i++ {
		l.PushBack(i)
	}
	assert.NotEmpty(t, l.SerializeText())
	assert.GreaterOrEqual(t, len(l.SerializeBinary()), 8)
}

func TestDoublyLinkedList_DeserializeText(t *testing.T) {
	l, err := ds.DeserializeDoublyLinkedListTextInt("3 5 6 7")
	require.NoError(t, err)
	require.Equal(t, 3, l.Size())
	for i, v := range []int{5, 6, 7} {
		got, err := l.Get(i)
		require.NoError(t, err)
		assert.Equal(t, v, got)
	}

	empty, err := ds.DeserializeDoublyLinkedListTextInt("0")
	require.NoError(t, err)
	assert.True(t, empty.Empty())

	_, err = ds.DeserializeDoublyLinkedListTextInt("bad")
	assert.Error(t, err)
}

func TestDoublyLinkedList_DeserializeBinary(t *testing.T) {
	data := append(makeBinHeader(2), append(makeBinInt(100), makeBinInt(200)...)...)
	l, err := ds.DeserializeDoublyLinkedListBinaryInt(data)
	require.NoError(t, err)
	require.Equal(t, 2, l.Size())
	v, _ := l.GetFirst()
	assert.Equal(t, 100, v)
	v, _ = l.GetLast()
	assert.Equal(t, 200, v)

	_, err = ds.DeserializeDoublyLinkedListBinaryInt(nil)
	assert.Error(t, err)
}
