// Command tcpclient 模拟一台注册并接收文本的硬件设备。
package main

import (
	"flag"
	"log"
	"net"
	"time"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/common/device"
)

// main 读取地址和设备 ID，断线后按固定间隔重新注册。
func main() {
	addr := flag.String("addr", "127.0.0.1:12001", "TCP 服务地址")
	id := flag.String("id", "zsk999", "")
	flag.Parse()
	if !device.ValidID(*id) {
		log.Fatal("请用 -id 指定 1 至 64 位字母、数字、下划线或短横线")
	}
	for {
		c, err := net.DialTimeout("tcp", *addr, 5*time.Second)
		if err == nil {
			log.Printf("[连接] %s", *addr)
			err = serve(c, *id, 3*time.Second)
			_ = c.Close()
		}
		log.Printf("[断线] %v，3 秒后重连", err)
		time.Sleep(3 * time.Second)
	}
}

// serve 在当前连接注册指定 ID，按间隔保活并打印下发文本，协议或网络异常返回错误。
func serve(c net.Conn, id string, interval time.Duration) error {
	if err := c.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	if _, err := c.Write(protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Register, Dst: protocol.Uplink}, Data: []byte(id)})); err != nil {
		return err
	}
	packet, err := protocol.Read(c, protocol.Downlink)
	if err != nil {
		return err
	}
	if packet.Code != protocol.Register || string(packet.Data) != id {
		return protocol.ErrFrame
	}
	log.Printf("[注册] %s 注册成功", id)
	done := make(chan struct{})
	defer close(done)
	go heartbeat(c, interval, done)
	for {
		if err = c.SetReadDeadline(time.Now().Add(time.Minute)); err != nil {
			return err
		}
		packet, err = protocol.Read(c, protocol.Downlink)
		if err != nil {
			return err
		}
		switch packet.Code {
		case protocol.Heartbeat:
			log.Print("[心跳] 收到应答")
		case protocol.Data:
			log.Printf("[下发] %q", packet.Data)
		default:
			return protocol.ErrFrame
		}
	}
}

// heartbeat 按间隔写入心跳，结束信号停止计时，写失败关闭连接以触发重连。
func heartbeat(c net.Conn, interval time.Duration, done <-chan struct{}) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
			err := c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err == nil {
				_, err = c.Write(protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Heartbeat, Dst: protocol.Uplink}}))
			}
			if err != nil {
				_ = c.Close()
				return
			}
		}
	}
}
