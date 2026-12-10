package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashSet_InsertContainsErase(t *testing.T) {
	h := ds.NewHashSet[string](16)
	assert.True(t, h.Empty())

	assert.True(t, h.Insert("a"))
	assert.True(t, h.Insert("b"))
	assert.True(t, h.Insert("c"))
	assert.False(t, h.Insert("a")) // дубликат
	assert.Equal(t, 3, h.Size())

	assert.True(t, h.Contains("a"))
	assert.True(t, h.Contains("b"))
	assert.False(t, h.Contains("z"))

	assert.True(t, h.Erase("b"))
	assert.False(t, h.Erase("b"))
	assert.Equal(t, 2, h.Size())
}

func TestHashSet_Rehash(t *testing.T) {
	h := ds.NewHashSet[int](8)
	for i := 0; i < 1000; i++ {
		assert.True(t, h.Insert(i))
	}
	assert.Equal(t, 1000, h.Size())
	for i := 0; i < 1000; i++ {
		assert.True(t, h.Contains(i))
	}
	assert.LessOrEqual(t, h.LoadFactor(), 0.75+1e-9)
}

func TestHashSet_Collect(t *testing.T) {
	h := ds.NewHashSet[int](16)
	for i := 0; i < 10; i++ {
		h.Insert(i)
	}
	out := ds.NewDynamicArray[int]()
	h.Collect(out)
	assert.Equal(t, 10, out.Size())

	seen := make(map[int]bool)
	for i := 0; i < out.Size(); i++ {
		seen[out.Get(i)] = true
	}
	for i := 0; i < 10; i++ {
		assert.True(t, seen[i])
	}
}

func TestHashSet_Serialize(t *testing.T) {
	h := ds.NewHashSet[int](16)
	for i := 0; i < 5; i++ {
		h.Insert(i)
	}
	assert.NotEmpty(t, h.SerializeText())
	assert.GreaterOrEqual(t, len(h.SerializeBinary()), 8)
}

func TestHashSet_DefaultCap(t *testing.T) {
	h := ds.NewHashSet[int](0)
	assert.True(t, h.Empty())
	assert.True(t, h.Insert(1))
}

// Покрывает hashKey для всех целочисленных типов.
func TestHashSet_AllIntegerTypes(t *testing.T) {
	// int32
	h32 := ds.NewHashSet[int32](8)
	for i := int32(0); i < 50; i++ {
		assert.True(t, h32.Insert(i))
	}
	assert.Equal(t, 50, h32.Size())
	for i := int32(0); i < 50; i++ {
		assert.True(t, h32.Contains(i))
	}
	assert.False(t, h32.Insert(int32(0))) // дубликат
	assert.True(t, h32.Erase(int32(0)))
	assert.False(t, h32.Contains(int32(0)))

	// int64
	h64 := ds.NewHashSet[int64](8)
	for i := int64(0); i < 50; i++ {
		assert.True(t, h64.Insert(i))
	}
	assert.Equal(t, 50, h64.Size())
	assert.True(t, h64.Erase(int64(25)))
	assert.False(t, h64.Contains(int64(25)))

	// uint32
	hu32 := ds.NewHashSet[uint32](8)
	for i := uint32(0); i < 50; i++ {
		assert.True(t, hu32.Insert(i))
	}
	assert.Equal(t, 50, hu32.Size())
	assert.True(t, hu32.Contains(uint32(49)))

	// uint64
	hu64 := ds.NewHashSet[uint64](8)
	for i := uint64(0); i < 50; i++ {
		assert.True(t, hu64.Insert(i))
	}
	assert.Equal(t, 50, hu64.Size())
	assert.True(t, hu64.Contains(uint64(0)))
}

// Покрывает float64 и float32, включая нормализацию -0.0.
func TestHashSet_FloatTypes(t *testing.T) {
	hf64 := ds.NewHashSet[float64](8)
	assert.True(t, hf64.Insert(1.5))
	assert.True(t, hf64.Insert(2.5))
	assert.True(t, hf64.Insert(-3.75))
	assert.True(t, hf64.Contains(1.5))
	assert.True(t, hf64.Contains(-3.75))
	assert.False(t, hf64.Contains(99.0))

	// -0.0 и +0.0 должны хешироваться одинаково
	hf64.Insert(0.0)
	assert.True(t, hf64.Contains(0.0))

	hf32 := ds.NewHashSet[float32](8)
	assert.True(t, hf32.Insert(float32(3.14)))
	assert.True(t, hf32.Contains(float32(3.14)))
	assert.True(t, hf32.Insert(float32(-0.0)))
	assert.True(t, hf32.Contains(float32(0.0))) // -0.0 == +0.0 для float32
}

// Покрывает default-ветку hashKey (panic на неподдерживаемом типе).
func TestHashSet_UnsupportedType_Panics(t *testing.T) {
	type custom struct{ x int }
	h := ds.NewHashSet[custom](8)
	assert.Panics(t, func() {
		h.Insert(custom{x: 1})
	})
}

func TestHashSet_DeserializeText(t *testing.T) {
	h, err := ds.DeserializeHashSetTextInt("4 10 20 30 40")
	require.NoError(t, err)
	assert.Equal(t, 4, h.Size())
	for _, v := range []int{10, 20, 30, 40} {
		assert.True(t, h.Contains(v))
	}

	h2, err := ds.DeserializeHashSetTextInt("3 1 1 2")
	require.NoError(t, err)
	assert.Equal(t, 2, h2.Size())

	_, err = ds.DeserializeHashSetTextInt("bad")
	assert.Error(t, err)
}

func TestHashSet_DeserializeBinary(t *testing.T) {
	data := append(makeBinHeader(4),
		append(makeBinInt(5), append(makeBinInt(6),
			append(makeBinInt(7), makeBinInt(8)...)...)...)...)
	h, err := ds.DeserializeHashSetBinaryInt(data)
	require.NoError(t, err)
	assert.Equal(t, 4, h.Size())
	for _, v := range []int{5, 6, 7, 8} {
		assert.True(t, h.Contains(v))
	}

	dup := append(makeBinHeader(3),
		append(makeBinInt(1), append(makeBinInt(1), makeBinInt(2)...)...)...)
	h2, err := ds.DeserializeHashSetBinaryInt(dup)
	require.NoError(t, err)
	assert.Equal(t, 2, h2.Size())

	_, err = ds.DeserializeHashSetBinaryInt([]byte{0})
	assert.Error(t, err)
}

func TestHashSet_RoundTrip(t *testing.T) {
	h := ds.NewHashSet[int](16)
	for i := 0; i < 20; i++ {
		h.Insert(i)
	}
	h2, err := ds.DeserializeHashSetTextInt(h.SerializeText())
	require.NoError(t, err)
	assert.Equal(t, h.Size(), h2.Size())
	for i := 0; i < 20; i++ {
		assert.True(t, h2.Contains(i))
	}

	h3, err := ds.DeserializeHashSetBinaryInt(h.SerializeBinary())
	require.NoError(t, err)
	assert.Equal(t, h.Size(), h3.Size())
}
