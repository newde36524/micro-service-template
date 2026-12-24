// Command tcpclient 支持单设备调试和多设备长连接压测。
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"micro-service-template/apps/listener/internal/protocol"
	"micro-service-template/common/device"
)

// options 保存单设备和压测模式的命令行配置。
type options struct {
	addr      string        // TCP 服务地址
	id        string        // 设备 ID 或压测前缀
	load      bool          // 启用多设备模式
	clients   int           // 目标设备数
	rate      int           // 每秒拨号上限
	heartbeat time.Duration // 心跳间隔
	duration  time.Duration // 总运行时间，零表示等待中断
}

// deviceID 按从一开始的序号生成重连时可复用的标识。
func (o options) deviceID(n int) string { return o.id + "_" + strconv.Itoa(n) }

// parseOptions 解析命令行，拨号前拒绝无效参数或越界的设备 ID。
func parseOptions(fs *flag.FlagSet, args []string) (options, error) {
	var o options
	fs.StringVar(&o.addr, "addr", "127.0.0.1:12001", "TCP 服务地址")
	fs.StringVar(&o.id, "id", "zsk999", "设备 ID，压测时作为前缀")
	fs.BoolVar(&o.load, "load", false, "启用多设备压测")
	fs.IntVar(&o.clients, "clients", 1, "压测设备数")
	fs.IntVar(&o.rate, "rate", 100, "压测每秒拨号上限，含重连")
	fs.DurationVar(&o.heartbeat, "heartbeat", 3*time.Second, "压测心跳间隔，小于 1m")
	fs.DurationVar(&o.duration, "duration", 0, "压测总时长，0 表示持续到中断")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() != 0 || !device.ValidID(o.id) {
		return o, fmt.Errorf("请检查参数，-id 限 1 至 64 位字母、数字、下划线或短横线")
	}
	if !o.load {
		var err error
		fs.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "clients", "rate", "heartbeat", "duration":
				err = fmt.Errorf("-%s 需要 -load", f.Name)
			}
		})
		return o, err
	}
	if o.clients <= 0 || o.rate <= 0 || o.duration < 0 || o.heartbeat <= 0 || o.heartbeat >= time.Minute {
		return o, fmt.Errorf("设备数和速率必须为正，时长不能为负，心跳间隔须在 0 和 1m 之间")
	}
	if !device.ValidID(o.deviceID(o.clients)) {
		return o, fmt.Errorf("设备 ID 加序号后超过 64 字节")
	}
	return o, nil
}

// main 根据命令行选择调试或压测模式。
func main() {
	o, err := parseOptions(flag.CommandLine, os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	if o.load {
		runLoad(o)
		return
	}
	for {
		c, err := net.DialTimeout("tcp", o.addr, 5*time.Second)
		if err == nil {
			log.Printf("[连接] %s", o.addr)
			err = serve(c, o.id, 3*time.Second)
			_ = c.Close()
		}
		log.Printf("[断线] %v，3 秒后重连", err)
		time.Sleep(3 * time.Second)
	}
}

// writeFrame 写入一帧，返回底层错误或短写错误。
func writeFrame(c net.Conn, frame []byte) error {
	n, err := c.Write(frame)
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}
	return err
}

// register 在十秒内完成注册，返回网络错误或应答不匹配错误。
func register(c net.Conn, id string) error {
	if err := c.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	if err := writeFrame(c, protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Register, Dst: protocol.Uplink}, Data: []byte(id)})); err != nil {
		return err
	}
	packet, err := protocol.Read(c, protocol.Downlink)
	if err != nil {
		return err
	}
	if packet.Code != protocol.Register || string(packet.Data) != id {
		return protocol.ErrFrame
	}
	return c.SetDeadline(time.Time{})
}

// serve 在当前连接注册指定 ID，按间隔保活并打印下发文本，协议或网络异常返回错误。
func serve(c net.Conn, id string, interval time.Duration) error {
	if err := register(c, id); err != nil {
		return err
	}
	log.Printf("[注册] %s 注册成功", id)
	done := make(chan struct{})
	defer close(done)
	go heartbeat(c, interval, done)
	for {
		if err := c.SetReadDeadline(time.Now().Add(time.Minute)); err != nil {
			return err
		}
		packet, err := protocol.Read(c, protocol.Downlink)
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
