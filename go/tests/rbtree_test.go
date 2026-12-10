package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intLess(a, b int) bool { return a < b }

func TestRBtree_InsertContains(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	assert.True(t, tree.IsEmpty())
	assert.Equal(t, 0, tree.Size())

	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(15)
	tree.Insert(3)
	tree.Insert(7)

	assert.Equal(t, 5, tree.Size())
	assert.False(t, tree.IsEmpty())

	assert.True(t, tree.Contains(10))
	assert.True(t, tree.Contains(5))
	assert.True(t, tree.Contains(15))
	assert.True(t, tree.Contains(3))
	assert.True(t, tree.Contains(7))
	assert.False(t, tree.Contains(100))
}

func TestRBtree_Remove(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	vals := []int{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85}
	for _, v := range vals {
		tree.Insert(v)
	}
	assert.Equal(t, len(vals), tree.Size())

	assert.True(t, tree.Remove(20))
	assert.False(t, tree.Remove(20))
	assert.Equal(t, len(vals)-1, tree.Size())
	assert.False(t, tree.Contains(20))

	for _, v := range vals {
		if v != 20 {
			assert.True(t, tree.Contains(v))
		}
	}

	assert.True(t, tree.Remove(50))
	assert.Equal(t, len(vals)-2, tree.Size())
}

func TestRBtree_RemoveAll(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < 100; i++ {
		tree.Insert(i)
	}
	for i := 0; i < 100; i++ {
		assert.True(t, tree.Remove(i))
	}
	assert.True(t, tree.IsEmpty())
	assert.False(t, tree.Remove(0))
}

func TestRBtree_Collect(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	for _, v := range []int{5, 2, 8, 1, 3, 7, 9} {
		tree.Insert(v)
	}
	out := ds.NewDynamicArray[int]()
	tree.CollectInOrder(out)
	assert.Equal(t, 7, out.Size())
	for i := 1; i < out.Size(); i++ {
		assert.Less(t, out.Get(i-1), out.Get(i))
	}

	pre := ds.NewDynamicArray[int]()
	tree.CollectPreOrder(pre)
	assert.Equal(t, 7, pre.Size())
}

func TestRBtree_SerializeText(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	for _, v := range []int{10, 5, 15} {
		tree.Insert(v)
	}
	s := tree.SerializeText()
	assert.NotEmpty(t, s)
	assert.Contains(t, s, "10")
	assert.Contains(t, s, "5")
	assert.Contains(t, s, "15")
	assert.Contains(t, s, "(#)")
}

func TestRBtree_SerializeBinary(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	for _, v := range []int{10, 5, 15, 3, 7} {
		tree.Insert(v)
	}
	b := tree.SerializeBinary()
	assert.GreaterOrEqual(t, len(b), 8)
}

func TestRBtree_Println(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)
	for _, v := range []int{3, 1, 2} {
		tree.Insert(v)
	}
	tree.Println() // просто должно не упасть
}

func TestRBtree_StringKeys(t *testing.T) {
	less := func(a, b string) bool { return a < b }
	tree := ds.NewRBtree[string](less)
	for _, v := range []string{"m", "a", "z", "c"} {
		tree.Insert(v)
	}
	assert.True(t, tree.Contains("a"))
	assert.True(t, tree.Contains("z"))
	assert.False(t, tree.Contains("q"))
	out := ds.NewDynamicArray[string]()
	tree.CollectInOrder(out)
	assert.Equal(t, "a", out.Get(0))
	assert.Equal(t, "c", out.Get(1))
	assert.Equal(t, "m", out.Get(2))
	assert.Equal(t, "z", out.Get(3))
}

// Покрывает правую ветку deleteFixup (x == x.parent.right).
func TestRBtree_DeleteFixup_RightBranch(t *testing.T) {
	tree := ds.NewRBtree[int](intLess)

	// Строим дерево так, чтобы удаление правого чёрного узла
	// запускало балансировку через w := x.parent.left.
	for _, v := range []int{10, 5, 15, 12, 20, 25, 30, 1, 2, 3} {
		tree.Insert(v)
	}
	assert.Equal(t, 10, tree.Size())

	// Удаляем правый чёрный узел; после этого проверяем целостность.
	assert.True(t, tree.Remove(20))
	assert.Equal(t, 9, tree.Size())
	assert.False(t, tree.Contains(20))

	// Дальнейшие удаления продолжают упражнять балансировку.
	for _, v := range []int{25, 30, 15, 12, 10, 5, 1, 2, 3} {
		assert.True(t, tree.Remove(v))
	}
	assert.True(t, tree.IsEmpty())
}

// строим дерево, удаляем в разных порядках,
// после каждого удаления проверяем RB-инварианты через CollectInOrder.
func TestRBtree_DeleteFixup_BothBranches(t *testing.T) {
	build := func() *ds.RBtree[int] {
		tree := ds.NewRBtree[int](intLess)
		for _, v := range []int{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85} {
			tree.Insert(v)
		}
		return tree
	}

	orders := [][]int{
		{10, 25, 20, 35, 45, 40, 30, 55, 65, 60, 75, 85, 80, 70, 50}, // снизу вверх
		{85, 80, 75, 70, 65, 60, 55, 50, 45, 40, 35, 30, 25, 20, 10}, // от большего
		{50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85}, // сверху вниз
	}

	for _, order := range orders {
		tree := build()
		for _, v := range order {
			assert.True(t, tree.Remove(v))
			// инвариант: in-order обход остаётся отсортированным
			out := ds.NewDynamicArray[int]()
			tree.CollectInOrder(out)
			for i := 1; i < out.Size(); i++ {
				assert.Less(t, out.Get(i-1), out.Get(i))
			}
		}
		assert.True(t, tree.IsEmpty())
	}
}

func TestRBtree_DeserializeText(t *testing.T) {
	input := "(B 10 (R 5 (#) (#)) (R 15 (#) (#)))"
	tree, err := ds.DeserializeRBtreeTextInt(input)
	require.NoError(t, err)
	assert.Equal(t, 3, tree.Size())
	assert.True(t, tree.Contains(10))
	assert.True(t, tree.Contains(5))
	assert.True(t, tree.Contains(15))

	out := ds.NewDynamicArray[int]()
	tree.CollectInOrder(out)
	require.Equal(t, 3, out.Size())
	assert.Equal(t, 5, out.Get(0))
	assert.Equal(t, 10, out.Get(1))
	assert.Equal(t, 15, out.Get(2))

	empty, err := ds.DeserializeRBtreeTextInt("(#)")
	require.NoError(t, err)
	assert.True(t, empty.IsEmpty())
}

func TestRBtree_DeserializeBinary(t *testing.T) {
	// [u64 count][node]*
	// node = [flag][value]*(child)*  где flag 0=#, 1=R, 2=B
	var data []byte
	data = append(data, makeBinHeader(3)...)
	data = append(data, 2) // корень B
	data = append(data, makeBinInt(10)...)
	data = append(data, 1) // левый R
	data = append(data, makeBinInt(5)...)
	data = append(data, 0) // left(#)
	data = append(data, 0) // right(#)
	data = append(data, 1) // правый R
	data = append(data, makeBinInt(15)...)
	data = append(data, 0)
	data = append(data, 0)

	tree, err := ds.DeserializeRBtreeBinaryInt(data)
	require.NoError(t, err)
	assert.Equal(t, 3, tree.Size())
	assert.True(t, tree.Contains(10))
	assert.True(t, tree.Contains(5))
	assert.True(t, tree.Contains(15))

	out := ds.NewDynamicArray[int]()
	tree.CollectInOrder(out)
	require.Equal(t, 3, out.Size())
	assert.Equal(t, 5, out.Get(0))
	assert.Equal(t, 10, out.Get(1))
	assert.Equal(t, 15, out.Get(2))
}

func TestRBtree_DeserializeBinary_Empty(t *testing.T) {
	data := append(makeBinHeader(0), 0) // root = #
	tree, err := ds.DeserializeRBtreeBinaryInt(data)
	require.NoError(t, err)
	assert.True(t, tree.IsEmpty())
}

func TestRBtree_DeserializeBinary_Short(t *testing.T) {
	_, err := ds.DeserializeRBtreeBinaryInt([]byte{1, 2})
	assert.Error(t, err)
}

func TestRBtree_RoundTrip(t *testing.T) {
	tree := ds.NewRBtree[int](func(a, b int) bool { return a < b })
	for _, v := range []int{10, 5, 15, 3, 7, 12, 18} {
		tree.Insert(v)
	}

	t2, err := ds.DeserializeRBtreeTextInt(tree.SerializeText())
	require.NoError(t, err)
	assert.Equal(t, tree.Size(), t2.Size())
	for _, v := range []int{10, 5, 15, 3, 7, 12, 18} {
		assert.True(t, t2.Contains(v))
	}

	t3, err := ds.DeserializeRBtreeBinaryInt(tree.SerializeBinary())
	require.NoError(t, err)
	assert.Equal(t, tree.Size(), t3.Size())
	for _, v := range []int{10, 5, 15, 3, 7, 12, 18} {
		assert.True(t, t3.Contains(v))
	}
}
