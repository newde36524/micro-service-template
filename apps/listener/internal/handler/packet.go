// Package handler 处理设备侧 TCP 事件。
package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/common/device"
	"micro-service-template/common/netserver"

	"github.com/zeromicro/go-zero/core/logx"
)

var _ netserver.OnTraffic = (*PacketHandler)(nil)
var _ netserver.OnClose = (*PacketHandler)(nil)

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
	if _, err := ctx.ReadAll(h.readAndAccept); err != nil {
		logx.Errorf("[PacketHandler] 连接 %d 处理设备帧失败: %v", ctx.State().ID(), err)
		ctx.Terminate()
	}
}

// readAndAccept 每次消费一帧并在下一帧之前更新注册状态。半包返回 false，读取或处理失败立即返回错误。
func (h *PacketHandler) readAndAccept(ctx *netserver.ConnContext) ([]byte, bool, error) {
	headerData, ok, err := ctx.TryRead(protocol.HeadLen, false)
	if err != nil || !ok {
		return nil, false, err
	}
	header, err := protocol.ParseHeader(headerData, protocol.Uplink)
	if err != nil {
		return nil, false, err
	}
	_, registered := ctx.State().Data.(string)
	if (!registered && header.Code != protocol.Register) || (registered && header.Code != protocol.Heartbeat) {
		return nil, false, fmt.Errorf("[PacketHandler] %w: 功能码 0x%04X 与注册状态 %t 不符", protocol.ErrFrame, header.Code, registered)
	}
	frame, ok, err := ctx.TryRead(protocol.HeadLen+int(header.BodyLen), true)
	if err != nil || !ok {
		return nil, false, err
	}
	packet := protocol.Packet{Header: header, Data: frame[protocol.HeadLen:]}
	if err := h.accept(ctx, packet); err != nil {
		return nil, false, err
	}
	// 心跳已应答，继续拆包，跳过序列化和队列投递。
	if packet.Code == protocol.Heartbeat {
		return frame, true, nil
	}

	id := ctx.State().Data.(string)
	payload, err := json.Marshal(packet)
	if err != nil {
		return nil, false, err
	}
	if err := ctx.PushQueue(id, string(payload)); err != nil {
		return nil, false, err
	}
	return frame, true, nil
}

// writeAck 应答保留功能码和正文，短写也视为失败。
func writeAck(ctx *netserver.ConnContext, packet protocol.Packet) error {
	packet.Dst = protocol.Downlink
	frame := protocol.Encode(packet)
	n, err := ctx.RawConn().Write(frame)
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}
	return err
}

// accept 校验注册正文，成功写应答后才发布设备绑定。
func (h *PacketHandler) accept(ctx *netserver.ConnContext, packet protocol.Packet) error {
	if packet.Code == protocol.Heartbeat {
		return writeAck(ctx, packet)
	}
	state := ctx.State()
	if packet.Code != protocol.Register || state.Data != nil {
		return protocol.ErrFrame
	}
	id := string(packet.Data)
	if !device.ValidID(id) {
		return fmt.Errorf("[PacketHandler] %w: 设备 ID 格式错误", protocol.ErrFrame)
	}
	// 先占位拒绝并发重复注册，写应答期间不能下发。
	h.mu.Lock()
	if _, exists := h.connections[id]; exists {
		h.mu.Unlock()
		return fmt.Errorf("[PacketHandler] %w: 设备 ID 已被占用", protocol.ErrFrame)
	}
	h.connections[id] = 0
	h.mu.Unlock()

	// 应答失败或 panic 时撤销占位。占位期间其他连接不能取得此 ID。
	published := false
	defer func() {
		if !published {
			h.mu.Lock()
			delete(h.connections, id)
			h.mu.Unlock()
		}
	}()
	if err := writeAck(ctx, packet); err != nil {
		return err
	}
	h.mu.Lock()
	state.Data = id
	h.connections[id] = state.ID()
	published = true
	h.mu.Unlock()

	return nil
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
