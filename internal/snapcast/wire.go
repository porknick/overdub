// Package snapcast implements the Snapcast transport for EchoSnap.
package snapcast

import (
 "encoding/binary"
 "fmt"
 "io"
)

const HeaderSize = 26
const MaxPayload = 4 << 20

// Header is the little-endian Snapcast base message header.
type Header struct {
 Type, ID, RefersTo uint16
 SentSec, SentUsec, ReceivedSec, ReceivedUsec int32
 Size uint32
}

// ReadMessage reads one bounded protocol message. Callers must set network deadlines.
func ReadMessage(r io.Reader) (Header, []byte, error) {
 var b [HeaderSize]byte
 if _, err := io.ReadFull(r, b[:]); err != nil { return Header{}, nil, err }
 h := Header{
 Type: binary.LittleEndian.Uint16(b[0:2]),
 ID: binary.LittleEndian.Uint16(b[2:4]),
 RefersTo: binary.LittleEndian.Uint16(b[4:6]),
 SentSec: int32(binary.LittleEndian.Uint32(b[6:10])),
 SentUsec: int32(binary.LittleEndian.Uint32(b[10:14])),
 ReceivedSec: int32(binary.LittleEndian.Uint32(b[14:18])),
 ReceivedUsec: int32(binary.LittleEndian.Uint32(b[18:22])),
 Size: binary.LittleEndian.Uint32(b[22:26]),
 }
 if h.Size > MaxPayload { return h, nil, fmt.Errorf("snapcast: payload too large: %d", h.Size) }
 p := make([]byte, int(h.Size))
 if _, err := io.ReadFull(r,p); err != nil { return h,nil,err }
 return h,p,nil
}
