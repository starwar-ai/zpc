package service

import (
	"fmt"
	"log"
	"net"
	"strings"
)

// WOLService Wake-on-LAN服务
type WOLService struct {
	broadcastAddr string
	port          int
}

// NewWOLService 创建WOL服务
func NewWOLService() *WOLService {
	return &WOLService{
		broadcastAddr: "255.255.255.255",
		port:          9, // Wake-on-LAN 标准端口
	}
}

// Wake 唤醒指定MAC地址的工作站
func (s *WOLService) Wake(macAddr string) error {
	// 解析MAC地址
	mac, err := s.parseMAC(macAddr)
	if err != nil {
		return fmt.Errorf("invalid MAC address %s: %v", macAddr, err)
	}

	// 构造魔术包
	packet := s.createMagicPacket(mac)

	// 广播魔术包
	if err := s.broadcast(packet); err != nil {
		return fmt.Errorf("failed to broadcast magic packet: %v", err)
	}

	log.Printf("Magic packet sent to %s", macAddr)
	return nil
}

// createMagicPacket 创建魔术包
// 魔术包格式: 6字节0xFF + 16次重复的MAC地址 = 102字节
func (s *WOLService) createMagicPacket(mac []byte) []byte {
	packet := make([]byte, 102)

	// 前6字节填充0xFF
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}

	// 后面重复16次MAC地址
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], mac)
	}

	return packet
}

// broadcast 广播魔术包
func (s *WOLService) broadcast(packet []byte) error {
	// 解析广播地址
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", s.broadcastAddr, s.port))
	if err != nil {
		return fmt.Errorf("failed to resolve UDP address: %v", err)
	}

	// 创建UDP连接
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("failed to create UDP connection: %v", err)
	}
	defer conn.Close()

	// 发送魔术包
	n, err := conn.Write(packet)
	if err != nil {
		return fmt.Errorf("failed to send magic packet: %v", err)
	}

	if n != len(packet) {
		return fmt.Errorf("incomplete packet sent: %d/%d bytes", n, len(packet))
	}

	return nil
}

// parseMAC 解析MAC地址
// 支持格式: AA:BB:CC:DD:EE:FF 或 AA-BB-CC-DD-EE-FF 或 AABBCCDDEEFF
func (s *WOLService) parseMAC(macAddr string) ([]byte, error) {
	// 标准化：移除分隔符并转大写
	macAddr = strings.ReplaceAll(macAddr, ":", "")
	macAddr = strings.ReplaceAll(macAddr, "-", "")
	macAddr = strings.ReplaceAll(macAddr, ".", "")
	macAddr = strings.ToUpper(macAddr)

	// 验证长度
	if len(macAddr) != 12 {
		return nil, fmt.Errorf("invalid MAC address length: expected 12 chars, got %d", len(macAddr))
	}

	// 转换为字节数组
	mac := make([]byte, 6)
	for i := 0; i < 6; i++ {
		hexByte := macAddr[i*2 : i*2+2]
		var val uint8
		_, err := fmt.Sscanf(hexByte, "%02X", &val)
		if err != nil {
			return nil, fmt.Errorf("invalid hex byte %s: %v", hexByte, err)
		}
		mac[i] = val
	}

	return mac, nil
}

// WakeBatch 批量唤醒工作站
func (s *WOLService) WakeBatch(macAddrs []string) map[string]error {
	results := make(map[string]error)

	for _, mac := range macAddrs {
		err := s.Wake(mac)
		results[mac] = err
	}

	return results
}

// SetBroadcastAddr 设置广播地址（可选）
// 默认使用 255.255.255.255
// 如果需要定向广播到特定子网，可以设置如 192.168.1.255
func (s *WOLService) SetBroadcastAddr(addr string) {
	s.broadcastAddr = addr
}

// SetPort 设置端口（可选）
// 默认使用端口 9，部分设备可能使用端口 7
func (s *WOLService) SetPort(port int) {
	s.port = port
}
