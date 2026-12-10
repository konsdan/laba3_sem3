package benchmarks

import (
	"ds"
	"fmt"
	"math/rand"
	"testing"
)

func intLess(a, b int) bool { return a < b }

func BenchmarkRBtree_Insert(b *testing.B) {
	b.ReportAllocs()
	tree := ds.NewRBtree[int](intLess)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Insert(i)
	}
}

func BenchmarkRBtree_Contains(b *testing.B) {
	const n = 1 << 14
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Contains(i & (n - 1))
	}
}

func BenchmarkRBtree_ContainsMissing(b *testing.B) {
	const n = 1 << 14
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Contains(-1)
	}
}

func BenchmarkRBtree_Remove(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		tree := ds.NewRBtree[int](intLess)
		for j := 0; j < 1024; j++ {
			tree.Insert(j)
		}
		b.StartTimer()
		tree.Remove(i & 1023)
	}
}

func BenchmarkRBtree_InsertRandom(b *testing.B) {
	rng := rand.New(rand.NewSource(42))
	keys := make([]int, b.N)
	for i := range keys {
		keys[i] = rng.Int()
	}
	b.ReportAllocs()
	b.ResetTimer()
	tree := ds.NewRBtree[int](intLess)
	for _, k := range keys {
		tree.Insert(k)
	}
}

func BenchmarkRBtree_CollectInOrder(b *testing.B) {
	const n = 1024
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out := ds.NewDynamicArray[int]()
		tree.CollectInOrder(out)
	}
}

func BenchmarkRBtree_SerializeBinary(b *testing.B) {
	const n = 1024
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tree.SerializeBinary()
	}
}

func BenchmarkRBtree_SerializeText(b *testing.B) {
	const n = 1024
	tree := ds.NewRBtree[int](intLess)
	for i := 0; i < n; i++ {
		tree.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tree.SerializeText()
	}
}

// Сравнение с map[int]struct{} как базовой линией — видно накладные расходы.
func BenchmarkRBtree_vs_Map_Insert(b *testing.B) {
	b.Run("rbtree", func(b *testing.B) {
		b.ReportAllocs()
		tree := ds.NewRBtree[int](intLess)
		for i := 0; i < b.N; i++ {
			tree.Insert(i)
		}
	})
	b.Run("map", func(b *testing.B) {
		b.ReportAllocs()
		m := make(map[int]struct{}, b.N)
		for i := 0; i < b.N; i++ {
			m[i] = struct{}{}
		}
	})
}

func BenchmarkRBtree_BySize(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			rng := rand.New(rand.NewSource(42))
			keys := make([]int, n)
			for i := range keys {
				keys[i] = rng.Int()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tree := ds.NewRBtree[int](intLess)
				for _, k := range keys {
					tree.Insert(k)
				}
			}
		})
	}
}