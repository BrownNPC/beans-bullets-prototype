package obj

import (
	"encoding"
	"encoding/binary"
	"fmt"
	"unsafe"
)

const handleSize = int(unsafe.Sizeof(Handle[int]{}))

var (
	_ encoding.BinaryAppender    = Handle[int]{}
	_ encoding.BinaryUnmarshaler = Handle[int]{}
	_ encoding.BinaryMarshaler   = Handle[int]{}
)

// MarshalBinary implements [encoding.BinaryMarshaler].
func (h Handle[T]) MarshalBinary() ([]byte, error) {
	return h.AppendBinary(make([]byte, 0, handleSize))
}

// UnmarshalBinary implements [encoding.BinaryUnmarshaler].
func (h Handle[T]) UnmarshalBinary(data []byte) error {
	if len(data) != handleSize {
		return fmt.Errorf("obj: handle needs %d bytes, got %d", handleSize, len(data))
	}
	h.idx = binary.LittleEndian.Uint16(data[0:2])
	h.gen = binary.LittleEndian.Uint16(data[2:4])
	return nil
}


// AppendBinary implements [encoding.BinaryAppender].
func (h Handle[T]) AppendBinary(b []byte) ([]byte, error) {
	b = binary.LittleEndian.AppendUint16(b, h.idx)
	b = binary.LittleEndian.AppendUint16(b, h.gen)
	return b, nil
}
