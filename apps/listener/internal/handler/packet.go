// Package handler 处理设备侧 TCP 事件。
package handler

import (
	"sync"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/common/device"
	"micro-service-template/common/netserver"

	"github.com/panjf2000/gnet/v2"
)

// PacketHandler 在事件循环内按连接解析上行帧。
type PacketHandler struct {
	mu        sync.RWMutex      // 保护注册、提交与解绑的顺序
	addresses map[string]string // 设备 ID 对应的远端 IP:端口
}

// NewPacketHandler 创建由 TCP 和 RPC 共用的设备地址表。
func NewPacketHandler() *PacketHandler {
	return &PacketHandler{addresses: make(map[string]string)}
}

// WithAddress 在绑定有效期间调用提交函数，返回设备离线或提交错误。
// submit 只应提交异步写入，不得等待设备回执或修改绑定。
func (h *PacketHandler) WithAddress(id string, submit func(string) error) error {
	h.mu.RLock()
	defer h.mu.RUnlock()
	addr, ok := h.addresses[id]
	if !ok {
		return netserver.ErrConnNotFound
	}
	return submit(addr)
}

// OnTraffic 消费当前连接的完整帧，保留半包，遇到协议或写错误时关闭连接。
func (h *PacketHandler) OnTraffic(ctx *netserver.ConnContext) {
	defer ctx.Next()
	c := ctx.RawConn()
	for c.InboundBuffered() >= protocol.Header {
		header, err := c.Peek(protocol.Header)
		if err != nil {
			_ = c.Close()
			return
		}
		kind := header[0]
		size, err := protocol.Size(header)
		_, registered := c.Context().(string)
		if err != nil || (!registered && kind != protocol.Register) || (registered && kind != protocol.Heartbeat) {
			_ = c.Close()
			return
		}
		if c.InboundBuffered() < size {
			return
		}
		frame, err := c.Next(size)
		if err != nil || h.accept(c, kind, frame) != nil {
			_ = c.Close()
			return
		}
	}
}

// accept 校验完整注册或心跳帧并应答，返回协议或连接错误。
func (h *PacketHandler) accept(c gnet.Conn, kind byte, frame []byte) error {
	if kind == protocol.Heartbeat {
		_, err := c.Write(frame)
		return err
	}
	id := string(frame[protocol.Header:])
	if !device.ValidID(id) {
		return protocol.ErrFrame
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.addresses[id]; exists {
		return protocol.ErrFrame
	}
	if _, err := c.Write(frame); err != nil {
		return err
	}
	c.SetContext(id)
	h.addresses[id] = c.RemoteAddr().String()
	return nil
}

// OnClose 清理关闭连接的设备绑定，继续执行后续管道。
func (h *PacketHandler) OnClose(ctx *netserver.ConnContext) {
	c := ctx.RawConn()
	if id, ok := c.Context().(string); ok {
		addr := c.RemoteAddr().String()
		h.mu.Lock()
		if h.addresses[id] == addr {
			delete(h.addresses, id)
		}
		h.mu.Unlock()
	}
	ctx.Next()
}
