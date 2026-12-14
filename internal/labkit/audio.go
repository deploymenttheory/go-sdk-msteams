package labkit

import (
	"bytes"
	"encoding/binary"
)

// SilentWAV returns a quarter second of 16 kHz mono 16-bit PCM silence. The
// service stores uploads transcoded, so exported bytes are not compared to it.
func SilentWAV() []byte {
	const size = 8000
	samples := make([]byte, size)
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	out.WriteString("RIFF")
	write(uint32(36 + size))
	out.WriteString("WAVEfmt ")
	write(uint32(16))
	write(uint16(1))
	write(uint16(1))
	write(uint32(16000))
	write(uint32(32000))
	write(uint16(2))
	write(uint16(16))
	out.WriteString("data")
	write(uint32(size))
	out.Write(samples)
	return out.Bytes()
}
