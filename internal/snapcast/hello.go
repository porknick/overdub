package snapcast

import (
 "encoding/binary"
 "encoding/json"
 "fmt"
 "io"
 "time"
)

const (
 TypeCodec uint16 = 1
 TypeChunk uint16 = 2
 TypeSettings uint16 = 3
 TypeTime uint16 = 4
 TypeHello uint16 = 5
)

type Identity struct {
 ID string
 HostName string
 MAC string
 Arch string
}

func HelloPayload(i Identity) ([]byte,error) {
 if i.ID == "" || i.HostName == "" { return nil,fmt.Errorf("snapcast: missing identity") }
 p,err := json.Marshal(map[string]any{
 "ID":i.ID,"HostName":i.HostName,"MAC":i.MAC,"Arch":i.Arch,
 "OS":"Fire OS","ClientName":"EchoSnap","Version":"0.1.0",
 "Instance":1,"SnapStreamProtocolVersion":2,
 })
 if err != nil { return nil,err }
 b := make([]byte,4+len(p))
 binary.LittleEndian.PutUint32(b,uint32(len(p)))
 copy(b[4:],p)
 return b,nil
}

func WriteMessage(w io.Writer, typ,id uint16,p []byte,now time.Time) error {
 if len(p)>MaxPayload { return fmt.Errorf("snapcast: payload too large") }
 b:=make([]byte,HeaderSize+len(p))
 binary.LittleEndian.PutUint16(b[0:2],typ)
 binary.LittleEndian.PutUint16(b[2:4],id)
 binary.LittleEndian.PutUint32(b[6:10],uint32(now.Unix()))
 binary.LittleEndian.PutUint32(b[10:14],uint32(now.Nanosecond()/1000))
 binary.LittleEndian.PutUint32(b[22:26],uint32(len(p)))
 copy(b[26:],p)
 n,err:=w.Write(b)
 if err==nil && n!=len(b) { return io.ErrShortWrite }
 return err
}
