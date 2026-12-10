package tests

import (
	"ds"
	"testing"

	"github.com/stretchr/testify/assert"
)


func TestBinIO_AllTypes(t *testing.T) {
	vals := []interface{}{int(1), int32(2), int64(3), uint32(4), uint64(5), float32(1.5), float64(2.5), "hello"}
	var buf []byte
	for _, v := range vals {
		ds.WriteValue(&buf, v)
	}
	pos := 0
	assert.Equal(t, int64(1), ds.ReadValue(buf, &pos, int(0)))
	assert.Equal(t, uint32(2), ds.ReadValue(buf, &pos, int32(0)))
	assert.Equal(t, int64(3), ds.ReadValue(buf, &pos, int64(0)))
	assert.Equal(t, uint32(4), ds.ReadValue(buf, &pos, uint32(0)))
	assert.Equal(t, uint64(5), ds.ReadValue(buf, &pos, uint64(0)))
	assert.InDelta(t, 1.5, ds.ReadValue(buf, &pos, float32(0)), 1e-6)
	assert.InDelta(t, 2.5, ds.ReadValue(buf, &pos, float64(0)), 1e-9)
	assert.Equal(t, "hello", ds.ReadValue(buf, &pos, ""))
	assert.Equal(t, len(buf), pos)
}