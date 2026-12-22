// Package handler 处理设备侧 TCP 事件。
package handler

import (
	"sync"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/common/device"
	"micro-service-template/common/netserver"
)

// PacketHandler 在事件循环内按连接解析上行帧。
type PacketHandler struct {
	mu          sync.RWMutex      // 保护设备表
	connections map[string]uint64 // 设备 ID 到连接编号，零表示注册中
}

// NewPacketHandler 创建由 TCP 和 RPC 共用的设备连接表。
func NewPacketHandler() *PacketHandler {
	return &PacketHandler{connections: make(map[string]uint64)}
}

// ConnectionID 返回已注册设备的连接编号，离线或注册中返回零。
func (h *PacketHandler) ConnectionID(id string) uint64 {
	h.mu.RLock()
	connID := h.connections[id]
	h.mu.RUnlock()
	return connID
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
		_, registered := ctx.State().Data.(string)
		if err != nil || (!registered && kind != protocol.Register) || (registered && kind != protocol.Heartbeat) {
			_ = c.Close()
			return
		}
		if c.InboundBuffered() < size {
			return
		}
		frame, err := c.Next(size)
		if err != nil || h.accept(ctx, kind, frame) != nil {
			_ = c.Close()
			return
		}
	}
}

// accept 校验完整注册或心跳帧并应答，返回协议或连接错误。
func (h *PacketHandler) accept(ctx *netserver.ConnContext, kind byte, frame []byte) error {
	c := ctx.RawConn()
	if kind == protocol.Heartbeat {
		_, err := c.Write(frame)
		return err
	}
	id := string(frame[protocol.Header:])
	if !device.ValidID(id) {
		return protocol.ErrFrame
	}
	// 先占位拒绝并发重复注册，写应答期间不能下发。
	h.mu.Lock()
	if _, exists := h.connections[id]; exists {
		h.mu.Unlock()
		return protocol.ErrFrame
	}
	h.connections[id] = 0
	h.mu.Unlock()

	_, err := c.Write(frame)
	state := ctx.State()
	h.mu.Lock()
	if err != nil {
		delete(h.connections, id)
	} else {
		state.Data = id
		h.connections[id] = state.ID()
	}
	h.mu.Unlock()
	return err
}

// OnClose 仅清理当前连接编号对应的设备绑定。
func (h *PacketHandler) OnClose(ctx *netserver.ConnContext) {
	state := ctx.State()
	if id, ok := state.Data.(string); ok {
		h.mu.Lock()
		if h.connections[id] == state.ID() {
			delete(h.connections, id)
		}
		h.mu.Unlock()
	}
	ctx.Next()
}
