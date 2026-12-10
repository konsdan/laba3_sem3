package benchmarks

import (
	"ds"
	"testing"
)

func BenchmarkStack_Push(b *testing.B) {
	b.ReportAllocs()
	s := ds.NewStack[int]()
	for i := 0; i < b.N; i++ {
		s.Push(i)
	}
}

func BenchmarkStack_PushPop(b *testing.B) {
	b.ReportAllocs()
	s := ds.NewStack[int]()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Push(i)
		_ = s.Pop()
	}
}

func BenchmarkStack_Top(b *testing.B) {
	s := ds.NewStack[int]()
	s.Push(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = s.Top()
	}
}

func BenchmarkStack_FillDrain_BySize(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		b.Run(testName(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				s := ds.NewStack[int]()
				for j := 0; j < n; j++ {
					s.Push(j)
				}
				for j := 0; j < n; j++ {
					_ = s.Pop()
				}
			}
		})
	}
}