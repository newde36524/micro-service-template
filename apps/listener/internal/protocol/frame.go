// Package protocol 提供硬件和监听端共用的帧格式。
package protocol

import (
	"encoding/binary"
	"errors"
	"io"

	"micro-service-template/common/device"
)

const (
	Register  byte = 1 // 注册与注册应答
	Heartbeat byte = 2 // 心跳与心跳应答
	Data      byte = 3 // 服务端下发
	Header         = 3 // 帧头字节数
)

// ErrFrame 表示方向、长度或正文非法。
var ErrFrame = errors.New("非法设备帧")

// Size 从完整帧头得到总字节数，非法类型或长度返回错误。
func Size(h []byte) (int, error) {
	if len(h) < Header {
		return 0, io.ErrUnexpectedEOF
	}
	n := int(binary.BigEndian.Uint16(h[1:]))
	switch h[0] {
	case Register:
		if n == 0 || n > device.MaxID {
			return 0, ErrFrame
		}
	case Heartbeat:
		if n != 0 {
			return 0, ErrFrame
		}
	case Data:
		if n == 0 || n > device.MaxData {
			return 0, ErrFrame
		}
	default:
		return 0, ErrFrame
	}
	return Header + n, nil
}

// Encode 将已校验的类型和正文编码成独立的大端帧。
func Encode(kind byte, body string) []byte {
	b := make([]byte, Header+len(body))
	b[0] = kind
	binary.BigEndian.PutUint16(b[1:], uint16(len(body)))
	copy(b[Header:], body)
	return b
}

// Read 从流中读取一个完整帧，返回类型和正文，截断或格式异常返回错误。
func Read(r io.Reader) (byte, string, error) {
	var h [Header]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, "", err
	}
	n, err := Size(h[:])
	if err != nil {
		return 0, "", err
	}
	b := make([]byte, n-Header)
	if _, err = io.ReadFull(r, b); err != nil {
		return 0, "", err
	}
	body := string(b)
	if h[0] == Register && !device.ValidID(body) || h[0] == Data && !device.ValidData(body) {
		return 0, "", ErrFrame
	}
	return h[0], body, nil
}
