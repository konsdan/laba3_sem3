package benchmarks

import (
	"ds"
	"testing"
)

func BenchmarkQueue_Push(b *testing.B) {
	b.ReportAllocs()
	q := ds.NewQueue[int]()
	for i := 0; i < b.N; i++ {
		q.Push(i)
	}
}

func BenchmarkQueue_PushPop(b *testing.B) {
	b.ReportAllocs()
	q := ds.NewQueue[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		q.Push(i)
		_ = q.Pop()
	}
}

func BenchmarkQueue_Front(b *testing.B) {
	q := ds.NewQueue[int]()
	q.Push(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = q.Front()
	}
}

func BenchmarkQueue_Back(b *testing.B) {
	q := ds.NewQueue[int]()
	q.Push(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = q.Back()
	}
}

func BenchmarkQueue_FillDrain_BySize(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		b.Run(testName(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				q := ds.NewQueue[int]()
				for j := 0; j < n; j++ {
					q.Push(j)
				}
				for j := 0; j < n; j++ {
					_ = q.Pop()
				}
			}
		})
	}
}