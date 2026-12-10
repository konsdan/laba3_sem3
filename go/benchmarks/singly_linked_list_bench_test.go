package benchmarks

import (
	"ds"
	"strconv"
	"testing"
)

func BenchmarkSLL_PushBack(b *testing.B) {
	b.ReportAllocs()
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
	}
}

func BenchmarkSLL_PushFront(b *testing.B) {
	b.ReportAllocs()
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < b.N; i++ {
		l.PushFront(i)
	}
}

const listPreloadSize = 1024 // фиксированный размер; подберите под память

func BenchmarkSLL_DelFirst(b *testing.B) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < listPreloadSize; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if l.Empty() {
			b.StopTimer()
			for j := 0; j < listPreloadSize; j++ {
				l.PushBack(j)
			}
			b.StartTimer()
		}
		l.DelFirst()
	}
}

func BenchmarkSLL_DelLast(b *testing.B) {
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < listPreloadSize; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if l.Empty() {
			b.StopTimer()
			for j := 0; j < listPreloadSize; j++ {
				l.PushBack(j)
			}
			b.StartTimer()
		}
		l.DelLast()
	}
}

func BenchmarkSLL_Get(b *testing.B) {
	const n = 1 << 12
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = l.Get(i & (n - 1))
	}
}

func BenchmarkSLL_GetHead(b *testing.B) {
	l := ds.NewSinglyLinkedList[int]()
	l.PushBack(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = l.Get(0)
	}
}

func BenchmarkSLL_Find(b *testing.B) {
	const n = 1 << 10
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = l.Find(i & (n - 1))
	}
}

func BenchmarkSLL_FindMissing(b *testing.B) {
	const n = 1 << 10
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = l.Find(-1)
	}
}

func BenchmarkSLL_PushAfter(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := ds.NewSinglyLinkedList[int]()
		l.PushBack(0)
		l.PushAfter(0, 1)
	}
}

func BenchmarkSLL_SerializeBinary(b *testing.B) {
	const n = 1024
	l := ds.NewSinglyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = l.SerializeBinary()
	}
}

func BenchmarkSLL_PushBack_BySize(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				l := ds.NewSinglyLinkedList[int]()
				for j := 0; j < n; j++ {
					l.PushBack(j)
				}
			}
		})
	}
}