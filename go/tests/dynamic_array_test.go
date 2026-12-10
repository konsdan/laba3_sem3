package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDynamicArray_PushPop(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	assert.True(t, a.Empty())
	assert.Equal(t, 0, a.Size())

	for i := 0; i < 100; i++ {
		a.PushBack(i)
	}
	assert.Equal(t, 100, a.Size())
	assert.False(t, a.Empty())
	assert.Equal(t, 0, a.Front())
	assert.Equal(t, 99, a.Back())
	assert.GreaterOrEqual(t, a.Capacity(), 100)

	a.PopBack()
	assert.Equal(t, 99, a.Size())
	assert.Equal(t, 98, a.Back())

	a.PopBack()
	a.PopBack()
	assert.Equal(t, 97, a.Size())

	empty := ds.NewDynamicArray[int]()
	empty.PopBack()
	assert.True(t, empty.Empty())
}

func TestDynamicArray_At(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	a.PushBack(10)
	a.PushBack(20)
	a.PushBack(30)

	v, err := a.At(0)
	require.NoError(t, err)
	assert.Equal(t, 10, v)

	v, err = a.At(2)
	require.NoError(t, err)
	assert.Equal(t, 30, v)

	_, err = a.At(3)
	assert.Error(t, err)

	_, err = a.At(-1)
	assert.Error(t, err)
}

func TestDynamicArray_Get(t *testing.T) {
	a := ds.NewDynamicArray[string]()
	a.PushBack("a")
	a.PushBack("b")
	assert.Equal(t, "a", a.Get(0))
	assert.Equal(t, "b", a.Get(1))
}

func TestDynamicArray_ReserveResize(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	a.Reserve(50)
	assert.GreaterOrEqual(t, a.Capacity(), 50)
	assert.Equal(t, 0, a.Size())

	a.Resize(10)
	assert.Equal(t, 10, a.Size())
	for i := 0; i < 10; i++ {
		assert.Equal(t, 0, a.Get(i))
	}

	a2 := ds.NewDynamicArray[int]()
	for i := 0; i < 5; i++ {
		a2.PushBack(i)
	}
	a2.Resize(2)
	assert.Equal(t, 2, a2.Size())
	assert.Equal(t, 0, a2.Get(0))
	assert.Equal(t, 1, a2.Get(1))

	a2.Resize(5)
	assert.Equal(t, 5, a2.Size())
	assert.Equal(t, 0, a2.Get(4))
}

func TestDynamicArray_ClearSwapShrink(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	for i := 0; i < 10; i++ {
		a.PushBack(i)
	}
	a.Clear()
	assert.True(t, a.Empty())
	assert.Equal(t, 0, a.Size())

	b := ds.NewDynamicArray[int]()
	b.PushBack(1)
	b.PushBack(2)
	a.Swap(b)
	assert.Equal(t, 2, a.Size())
	assert.True(t, b.Empty())

	c := ds.NewDynamicArray[int]()
	for i := 0; i < 100; i++ {
		c.PushBack(i)
	}
	c.ShrinkToFit()
	assert.Equal(t, 100, c.Size())
	assert.Equal(t, 100, c.Capacity())
}

func TestDynamicArray_CapacityCtor(t *testing.T) {
	a := ds.NewDynamicArrayCap[int](20)
	assert.GreaterOrEqual(t, a.Capacity(), 20)
	assert.Equal(t, 0, a.Size())
	assert.True(t, a.Empty())
}

func TestDynamicArray_SerializeText(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	for i := 0; i < 5; i++ {
		a.PushBack(i * 10)
	}
	s := a.SerializeText()
	assert.NotEmpty(t, s)
	assert.Contains(t, s, "0")
	assert.Contains(t, s, "40")
}

func TestDynamicArray_SerializeBinary(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	for i := 0; i < 3; i++ {
		a.PushBack(i + 1)
	}
	b := a.SerializeBinary()
	assert.GreaterOrEqual(t, len(b), 8+3*8)
}

func TestDynamicArray_DeserializeText(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    []int
		wantErr bool
	}{
		{"empty", "0", nil, false},
		{"one", "1 42", []int{42}, false},
		{"many", "5 1 2 3 4 5", []int{1, 2, 3, 4, 5}, false},
		{"negative", "3 -1 -2 -3", []int{-1, -2, -3}, false},
		{"badCount", "abc", nil, true},
		{"shortInput", "3 1 2", nil, true},
		{"emptyString", "", nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, err := ds.DeserializeDynamicArrayTextInt(c.input)
			if c.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, len(c.want), a.Size())
			for i, v := range c.want {
				assert.Equal(t, v, a.Get(i))
			}
		})
	}
}

func makeBinInt(v int) []byte {
	b := make([]byte, 8)
	putU64(b, uint64(int64(v)))
	return b
}

func makeBinHeader(n int) []byte {
	b := make([]byte, 8)
	putU64(b, uint64(n))
	return b
}

func putU64(buf []byte, v uint64) {
	buf[0] = byte(v)
	buf[1] = byte(v >> 8)
	buf[2] = byte(v >> 16)
	buf[3] = byte(v >> 24)
	buf[4] = byte(v >> 32)
	buf[5] = byte(v >> 40)
	buf[6] = byte(v >> 48)
	buf[7] = byte(v >> 56)
}

func TestDynamicArray_DeserializeBinary(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		a, err := ds.DeserializeDynamicArrayBinaryInt(makeBinHeader(0))
		require.NoError(t, err)
		assert.True(t, a.Empty())
	})
	t.Run("three", func(t *testing.T) {
		data := append(makeBinHeader(3),
			append(makeBinInt(10), append(makeBinInt(20), makeBinInt(30)...)...)...)
		a, err := ds.DeserializeDynamicArrayBinaryInt(data)
		require.NoError(t, err)
		require.Equal(t, 3, a.Size())
		assert.Equal(t, 10, a.Get(0))
		assert.Equal(t, 20, a.Get(1))
		assert.Equal(t, 30, a.Get(2))
	})
	t.Run("short", func(t *testing.T) {
		_, err := ds.DeserializeDynamicArrayBinaryInt([]byte{1, 2, 3})
		assert.Error(t, err)
	})
	t.Run("truncatedBody", func(t *testing.T) {
		data := append(makeBinHeader(3), makeBinInt(10)...)
		_, err := ds.DeserializeDynamicArrayBinaryInt(data)
		assert.Error(t, err)
	})
}

func TestDynamicArray_RoundTrip(t *testing.T) {
	a := ds.NewDynamicArray[int]()
	for i := 0; i < 10; i++ {
		a.PushBack(i * 3)
	}

	b, err := ds.DeserializeDynamicArrayTextInt(a.SerializeText())
	require.NoError(t, err)
	require.Equal(t, a.Size(), b.Size())
	for i := 0; i < a.Size(); i++ {
		assert.Equal(t, a.Get(i), b.Get(i))
	}

	c, err := ds.DeserializeDynamicArrayBinaryInt(a.SerializeBinary())
	require.NoError(t, err)
	require.Equal(t, a.Size(), c.Size())
	for i := 0; i < a.Size(); i++ {
		assert.Equal(t, a.Get(i), c.Get(i))
	}
}
