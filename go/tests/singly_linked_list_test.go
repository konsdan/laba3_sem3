package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSLL_PushPop(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	assert.True(t, l.Empty())
	assert.Equal(t, 0, l.Size())

	l.PushBack(1)
	l.PushBack(2)
	l.PushFront(0)
	assert.Equal(t, 3, l.Size())

	v, err := l.GetFirst()
	require.NoError(t, err)
	assert.Equal(t, 0, v)

	v, err = l.GetLast()
	require.NoError(t, err)
	assert.Equal(t, 2, v)

	l.DelFirst()
	assert.Equal(t, 2, l.Size())
	v, _ = l.GetFirst()
	assert.Equal(t, 1, v)

	l.DelLast()
	assert.Equal(t, 1, l.Size())
	v, _ = l.GetLast()
	assert.Equal(t, 1, v)

	l.DelLast()
	assert.True(t, l.Empty())
	l.DelFirst() // no-op
	assert.True(t, l.Empty())
}

func TestSLL_Get(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < 5; i++ {
		l.PushBack(i * 10)
	}
	for i := 0; i < 5; i++ {
		v, err := l.Get(i)
		require.NoError(t, err)
		assert.Equal(t, i*10, v)
	}
	_, err := l.Get(5)
	assert.Error(t, err)
}

func TestSLL_GetEmpty(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	_, err := l.GetFirst()
	assert.Error(t, err)
	_, err = l.GetLast()
	assert.Error(t, err)
}

func TestSLL_PushAfterBefore(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	l.PushBack(1)
	l.PushBack(3)
	assert.True(t, l.PushAfter(1, 2))
	v, _ := l.Get(1)
	assert.Equal(t, 2, v)

	assert.False(t, l.PushAfter(999, 0))

	assert.True(t, l.PushBefore(3, 25))
	v, _ = l.Get(2)
	assert.Equal(t, 25, v)

	assert.False(t, l.PushBefore(999, 0))
}

func TestSLL_DelAfterBefore(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}

	v, ok := l.DelAfter(2)
	assert.True(t, ok)
	assert.Equal(t, 3, v)
	assert.Equal(t, 4, l.Size())

	v, ok = l.DelBefore(5)
	assert.True(t, ok)
	assert.Equal(t, 4, v)
	assert.Equal(t, 3, l.Size())

	_, ok = l.DelAfter(999)
	assert.False(t, ok)

	_, ok = l.DelBefore(1)
	assert.False(t, ok)
}

func TestSLL_DelValueFind(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}
	assert.Equal(t, 2, l.Find(3))
	assert.Equal(t, l.Size(), l.Find(999))

	l.DelValue(3)
	assert.Equal(t, 4, l.Size())
	assert.Equal(t, l.Size(), l.Find(3))

	l.DelValue(999) // no-op
	assert.Equal(t, 4, l.Size())
}

func TestSLL_ClearSerialize(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < 5; i++ {
		l.PushBack(i)
	}
	s := l.SerializeText()
	assert.NotEmpty(t, s)
	b := l.SerializeBinary()
	assert.GreaterOrEqual(t, len(b), 8)

	l.Clear()
	assert.True(t, l.Empty())
}

func TestSinglyLinkedList_DeserializeText(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    []int
		wantErr bool
	}{
		{"empty", "0", nil, false},
		{"one", "1 7", []int{7}, false},
		{"many", "4 10 20 30 40", []int{10, 20, 30, 40}, false},
		{"badHeader", "x", nil, true},
		{"short", "5 1 2", nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, err := ds.DeserializeSinglyLinkedListTextInt(c.input)
			if c.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, len(c.want), l.Size())
			for i, v := range c.want {
				got, err := l.Get(i)
				require.NoError(t, err)
				assert.Equal(t, v, got)
			}
		})
	}
}

func TestSinglyLinkedList_DeserializeBinary(t *testing.T) {
	data := append(makeBinHeader(3),
		append(makeBinInt(1), append(makeBinInt(2), makeBinInt(3)...)...)...)
	l, err := ds.DeserializeSinglyLinkedListBinaryInt(data)
	require.NoError(t, err)
	require.Equal(t, 3, l.Size())
	for i, v := range []int{1, 2, 3} {
		got, _ := l.Get(i)
		assert.Equal(t, v, got)
	}

	_, err = ds.DeserializeSinglyLinkedListBinaryInt([]byte{1, 2})
	assert.Error(t, err)
}

func TestSinglyLinkedList_RoundTrip(t *testing.T) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < 5; i++ {
		l.PushBack(i)
	}
	l2, err := ds.DeserializeSinglyLinkedListTextInt(l.SerializeText())
	require.NoError(t, err)
	assert.Equal(t, l.Size(), l2.Size())

	l3, err := ds.DeserializeSinglyLinkedListBinaryInt(l.SerializeBinary())
	require.NoError(t, err)
	assert.Equal(t, l.Size(), l3.Size())
}
