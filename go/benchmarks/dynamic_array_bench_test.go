package benchmarks

import (
	"ds"
	"strconv"
	"testing"
)

func BenchmarkDynamicArray_PushBack(b *testing.B) {
	b.ReportAllocs()
	a := ds.NewDynamicArray[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.PushBack(i)
	}
}

func BenchmarkDynamicArray_PushBack_Prealloc(b *testing.B) {
	b.ReportAllocs()
	a := ds.NewDynamicArrayCap[int](b.N)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.PushBack(i)
	}
}

func BenchmarkDynamicArray_PopBack(b *testing.B) {
	const n = 1 << 14 // 16384 — фиксированный размер, не зависит от b.N
	a := ds.NewDynamicArrayCap[int](n)
	for i := 0; i < n; i++ {
		a.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// защита от опустошения: перезаполняем, когда кончилось
		if a.Empty() {
			b.StopTimer()
			for j := 0; j < n; j++ {
				a.PushBack(j)
			}
			b.StartTimer()
		}
		a.PopBack()
	}
}

func BenchmarkDynamicArray_Get(b *testing.B) {
	const n = 1 << 14
	a := ds.NewDynamicArray[int]()
	for i := 0; i < n; i++ {
		a.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.Get(i & (n - 1))
	}
}

func BenchmarkDynamicArray_Reserve(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a := ds.NewDynamicArray[int]()
		a.Reserve(1024)
	}
}

func BenchmarkDynamicArray_SerializeBinary(b *testing.B) {
	const n = 1024
	a := ds.NewDynamicArray[int]()
	for i := 0; i < n; i++ {
		a.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.SerializeBinary()
	}
}

func BenchmarkDynamicArray_SerializeText(b *testing.B) {
	const n = 1024
	a := ds.NewDynamicArray[int]()
	for i := 0; i < n; i++ {
		a.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = a.SerializeText()
	}
}

// Sub-benchmarks по размеру — удобно для построения графиков.
func BenchmarkDynamicArray_PushBack_BySize(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				a := ds.NewDynamicArray[int]()
				for j := 0; j < n; j++ {
					a.PushBack(j)
				}
			}
		})
	}
}