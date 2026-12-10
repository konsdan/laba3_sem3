package ds

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// WriteValue пишет значение T в буфер в бинарном виде.
// Поддерживаются int32/int64/uint32/uint64/float32/float64/string.
func WriteValue(buf *[]byte, v interface{}) {
	switch x := v.(type) {
	case int:
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(int64(x)))
		*buf = append(*buf, b[:]...)
	case int32:
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(x))
		*buf = append(*buf, b[:]...)
	case int64:
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(x))
		*buf = append(*buf, b[:]...)
	case uint32:
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], x)
		*buf = append(*buf, b[:]...)
	case uint64:
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], x)
		*buf = append(*buf, b[:]...)
	case float32:
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], math.Float32bits(x))
		*buf = append(*buf, b[:]...)
	case float64:
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(x))
		*buf = append(*buf, b[:]...)
	case string:
		var lb [8]byte
		binary.LittleEndian.PutUint64(lb[:], uint64(len(x)))
		*buf = append(*buf, lb[:]...)
		*buf = append(*buf, x...)
	default:
		panic(fmt.Sprintf("binio: unsupported type %T", v))
	}
}

// ReadValue читает значение типа, определяемого по образцу proto (nil-указатель нужного типа).
// Возвращает interface{} и новую позицию.
func ReadValue(data []byte, pos *int, proto interface{}) interface{} {
	switch proto.(type) {
	case int, int64:
		v := binary.LittleEndian.Uint64(data[*pos:])
		*pos += 8
		return int64(v)
	case int32, uint32:
		v := binary.LittleEndian.Uint32(data[*pos:])
		*pos += 4
		return uint32(v)
	case uint64:
		v := binary.LittleEndian.Uint64(data[*pos:])
		*pos += 8
		return v
	case float32:
		v := binary.LittleEndian.Uint32(data[*pos:])
		*pos += 4
		return math.Float32frombits(v)
	case float64:
		v := binary.LittleEndian.Uint64(data[*pos:])
		*pos += 8
		return math.Float64frombits(v)
	case string:
		n := binary.LittleEndian.Uint64(data[*pos:])
		*pos += 8
		s := string(data[*pos : *pos+int(n)])
		*pos += int(n)
		return s
	default:
		panic(fmt.Sprintf("binio: unsupported proto %T", proto))
	}
}

func readI64(data []byte, pos *int) (int64, error) {
	if *pos+8 > len(data) {
		return 0, errors.New("binio: short read i64")
	}
	v := int64(readU64(data[*pos:]))
	*pos += 8
	return v, nil
}

func readBinString(data []byte, pos *int) (string, error) {
	if *pos+8 > len(data) {
		return "", errors.New("binio: short read string len")
	}
	n := int(readU64(data[*pos:]))
	*pos += 8
	if n < 0 || *pos+n > len(data) {
		return "", errors.New("binio: short read string body")
	}
	s := string(data[*pos : *pos+n])
	*pos += n
	return s, nil
}

func readBinInt(data []byte, pos *int) (int, error) {
	if *pos+8 > len(data) {
		return 0, errors.New("deserialize: short read int")
	}
	v := int(int64(readU64(data[*pos:])))
	*pos += 8
	return v, nil
}
