package benchmarks

import (
	"ds"
	"testing"
)

func BenchmarkDLL_PushBack(b *testing.B) {
	b.ReportAllocs()
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < b.N; i++ {
		l.PushBack(i)
	}
}

func BenchmarkDLL_PushFront(b *testing.B) {
	b.ReportAllocs()
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < b.N; i++ {
		l.PushFront(i)
	}
}
func BenchmarkDLL_DelFirst(b *testing.B) {
	l := ds.NewDoublyLinkedList[int]()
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

func BenchmarkDLL_DelLast(b *testing.B) {
	l := ds.NewDoublyLinkedList[int]()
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

func BenchmarkDLL_Get(b *testing.B) {
	const n = 1 << 12
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = l.Get(i & (n - 1))
	}
}

func BenchmarkDLL_GetTail(b *testing.B) {
	const n = 1 << 10
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = l.Get(n - 1) // идёт с хвоста — O(1)
	}
}

func BenchmarkDLL_PushAfter(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		l := ds.NewDoublyLinkedList[int]()
		l.PushBack(0)
		l.PushAfter(0, 1)
	}
}

func BenchmarkDLL_SerializeBinary(b *testing.B) {
	const n = 1024
	l := ds.NewDoublyLinkedList[int]()
	for i := 0; i < n; i++ {
		l.PushBack(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = l.SerializeBinary()
	}
}