package benchmarks

import (
	"ds"
	"testing"
)

func BenchmarkBinIO_WriteInt64(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var buf []byte
		ds.WriteValue(&buf, int64(i))
	}
}

func BenchmarkBinIO_WriteString(b *testing.B) {
	b.ReportAllocs()
	s := "benchmark-string-value"
	for i := 0; i < b.N; i++ {
		var buf []byte
		ds.WriteValue(&buf, s)
	}
}

func BenchmarkBinIO_ReadInt64(b *testing.B) {
	var buf []byte
	ds.WriteValue(&buf, int64(42))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pos := 0
		_ = ds.ReadValue(buf, &pos, int64(0))
	}
}

func BenchmarkBinIO_ReadString(b *testing.B) {
	var buf []byte
	ds.WriteValue(&buf, "benchmark-string-value")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pos := 0
		_ = ds.ReadValue(buf, &pos, "")
	}
}