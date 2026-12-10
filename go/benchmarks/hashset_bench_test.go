package benchmarks

import (
	"ds"
	"fmt"
	"testing"
)

func BenchmarkHashSet_Insert(b *testing.B) {
	const keySpace = 1 << 16
	b.ReportAllocs()
	h := ds.NewHashSet[int](keySpace)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// сбрасываем между "волнами", чтобы не расти бесконечно
		if i%keySpace == 0 && i > 0 {
			b.StopTimer()
			h = ds.NewHashSet[int](keySpace)
			b.StartTimer()
		}
		h.Insert(i % keySpace)
	}
}

func BenchmarkHashSet_InsertPrealloc(b *testing.B) {
	const cap = 1 << 16 // 65536 — достаточно, чтобы не было rehash при b.N <= cap
	b.ReportAllocs()
	h := ds.NewHashSet[int](cap)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Insert(i & (cap - 1)) // ограничиваем диапазон ключей
	}
}

func BenchmarkHashSet_Contains(b *testing.B) {
	const n = 1 << 14
	h := ds.NewHashSet[int](n * 2)
	for i := 0; i < n; i++ {
		h.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Contains(i & (n - 1))
	}
}

func BenchmarkHashSet_ContainsMissing(b *testing.B) {
	const n = 1 << 14
	h := ds.NewHashSet[int](n * 2)
	for i := 0; i < n; i++ {
		h.Insert(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Contains(-1)
	}
}

func BenchmarkHashSet_Erase(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		h := ds.NewHashSet[int](1024)
		for j := 0; j < 512; j++ {
			h.Insert(j)
		}
		b.StartTimer()
		h.Erase(i & 511)
	}
}

func BenchmarkHashSet_StringKeys(b *testing.B) {
	b.ReportAllocs()
	h := ds.NewHashSet[string](1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Insert(fmt.Sprintf("key-%d", i&1023))
	}
}

func BenchmarkHashSet_RehashGrowth(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := ds.NewHashSet[int](8)
		for j := 0; j < 1024; j++ {
			h.Insert(j)
		}
	}
}

// Sub-benchmark по размеру начальной таблицы  видно, как load factor
// влияет на скорость вставки.
func BenchmarkHashSet_Insert_ByCapacity(b *testing.B) {
	for _, cap := range []int{16, 256, 4096, 65536} {
		b.Run(fmt.Sprintf("cap=%d", cap), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				h := ds.NewHashSet[int](cap)
				for j := 0; j < 1024; j++ {
					h.Insert(j)
				}
			}
		})
	}
}