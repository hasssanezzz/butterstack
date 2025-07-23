package main

import "encoding/binary"

func intToBytes(a int) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(a))
	return buf
}
