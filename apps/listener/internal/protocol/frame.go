// Package protocol 提供硬件和监听端共用的帧格式。
package protocol

import (
	"encoding/binary"
	"errors"
	"io"

	"micro-service-template/common/device"
)

const (
	Register  uint16 = 0x0001 // 注册与注册应答
	Heartbeat uint16 = 0x0002 // 心跳与心跳应答
	Data      uint16 = 0x0003 // 服务端下发

	Uplink   byte = 0 // 设备发往服务端
	Downlink byte = 1 // 服务端发往设备
)

const (
	BodySize = 2 // 数据区长度
	CodeSize = 2 // 功能码
	FlagSize = 1 // 功能码下 细节标志数据
	DstSize  = 1 // 数据方向 or 加密--

	HeadLen = BodySize + CodeSize + FlagSize + DstSize
)

type Header struct {
	BodyLen uint16 // 正文字节数，不含帧头
	Code    uint16 // 功能码
	Flag    byte   // 保留标志，当前必须为零
	Dst     byte   // 传输方向
}

// Packet 表示设备协议帧，两个多字节字段均使用大端序。
type Packet struct {
	Header        //头信息
	Data   []byte // 正文
}

// ErrFrame 表示帧头或正文不符合设备协议。
var ErrFrame = errors.New("非法设备帧")

// ParseHeader 在读取正文前校验帧头和预期方向，返回的包尚未填充正文。
func ParseHeader(h []byte, dst byte) (Header, error) {
	if len(h) < HeadLen {
		return Header{}, io.ErrUnexpectedEOF
	}
	p := Header{BodyLen: binary.BigEndian.Uint16(h[:2]), Code: binary.BigEndian.Uint16(h[2:4]), Flag: h[4], Dst: h[5]}
	if p.Flag != 0 || p.Dst != dst || p.Dst > Downlink {
		return Header{}, ErrFrame
	}
	switch p.Code {
	case Register:
		if p.BodyLen == 0 || p.BodyLen > device.MaxID {
			return Header{}, ErrFrame
		}
	case Heartbeat:
		if p.BodyLen != 0 {
			return Header{}, ErrFrame
		}
	case Data:
		if p.Dst != Downlink || p.BodyLen == 0 || p.BodyLen > device.MaxData {
			return Header{}, ErrFrame
		}
	default:
		return Header{}, ErrFrame
	}
	return p, nil
}

// Parse 解析恰好一帧，正文与传入的完整帧共享存储。
func Parse(frame []byte, dst byte) (Packet, error) {
	header, err := ParseHeader(frame, dst)
	if err != nil {
		return Packet{}, err
	}
	if len(frame) != HeadLen+int(header.BodyLen) {
		return Packet{}, ErrFrame
	}
	return Packet{
		Header: header,
		Data:   frame[HeadLen:],
	}, nil
}

// Size 返回包含固定帧头的总字节数。
func (p Packet) Size() int { return HeadLen + int(p.BodyLen) }

// Encode 按实际正文字节数填写长度，返回独立的完整帧。
func Encode(p Packet) []byte {
	b := make([]byte, 0, HeadLen+len(p.Data))
	b = binary.BigEndian.AppendUint16(b, uint16(len(p.Data)))
	b = binary.BigEndian.AppendUint16(b, p.Code)
	b = append(b, p.Flag, p.Dst)
	return append(b, p.Data...)
}

// Read 从流中读取指定方向的完整帧，截断或格式异常时返回错误。
func Read(r io.Reader, dst byte) (Packet, error) {
	var h [HeadLen]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return Packet{}, err
	}
	header, err := ParseHeader(h[:], dst)
	if err != nil {
		return Packet{}, err
	}
	p := Packet{
		Header: header,
		Data:   make([]byte, header.BodyLen),
	}
	if _, err = io.ReadFull(r, p.Data); err != nil {
		return Packet{}, err
	}
	if p.Code == Register && !device.ValidID(string(p.Data)) || p.Code == Data && !device.ValidData(string(p.Data)) {
		return Packet{}, ErrFrame
	}
	return p, nil
}
