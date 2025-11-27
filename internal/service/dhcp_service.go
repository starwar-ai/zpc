package service

import (
	"log"
	"net"
	"sync"
	"time"

	"github.com/krolaw/dhcp4"
)

// DHCPService DHCP服务
type DHCPService struct {
	serverIP   net.IP
	tftpServer string
	bootFile   string
	leaseTime  time.Duration
	ipPool     *IPPool
}

// IPPool IP地址池
type IPPool struct {
	startIP net.IP
	endIP   net.IP
	leases  map[string]*Lease
	mutex   sync.Mutex
}

// Lease 租约
type Lease struct {
	MAC       string
	IP        net.IP
	Hostname  string
	ExpiresAt time.Time
}

// NewDHCPService 创建DHCP服务
func NewDHCPService(serverIP, startIP, endIP, tftpServer, bootFile string) *DHCPService {
	return &DHCPService{
		serverIP:   net.ParseIP(serverIP),
		tftpServer: tftpServer,
		bootFile:   bootFile, // PXE引导文件
		leaseTime:  24 * time.Hour,
		ipPool:     NewIPPool(startIP, endIP),
	}
}

// NewIPPool 创建IP池
func NewIPPool(startIP, endIP string) *IPPool {
	return &IPPool{
		startIP: net.ParseIP(startIP),
		endIP:   net.ParseIP(endIP),
		leases:  make(map[string]*Lease),
	}
}

// Allocate 分配IP
func (pool *IPPool) Allocate(mac string) net.IP {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()

	// 检查是否已有租约
	if lease, exists := pool.leases[mac]; exists {
		// 续约
		lease.ExpiresAt = time.Now().Add(24 * time.Hour)
		return lease.IP
	}

	// 查找可用IP
	// 简单实现：遍历范围
	// 注意：这里需要更健壮的IP运算逻辑
	ip := make(net.IP, len(pool.startIP))
	copy(ip, pool.startIP)

	for {
		// 检查IP是否已被分配
		assigned := false
		for _, lease := range pool.leases {
			if lease.IP.Equal(ip) {
				assigned = true
				break
			}
		}

		if !assigned {
			// 创建新租约
			pool.leases[mac] = &Lease{
				MAC:       mac,
				IP:        make(net.IP, len(ip)),
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}
			copy(pool.leases[mac].IP, ip)
			return pool.leases[mac].IP
		}

		// 下一个IP
		inc(ip)
		if bytesCompare(ip, pool.endIP) > 0 {
			break
		}
	}

	return nil
}

// Release 释放IP
func (pool *IPPool) Release(mac string) {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	delete(pool.leases, mac)
}

// IsAllocated 检查IP是否分配给MAC
func (pool *IPPool) IsAllocated(mac string, ip net.IP) bool {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	if lease, exists := pool.leases[mac]; exists {
		return lease.IP.Equal(ip)
	}
	return false
}

// ServeDHCP 处理DHCP请求
func (s *DHCPService) ServeDHCP(p dhcp4.Packet, msgType dhcp4.MessageType, options dhcp4.Options) dhcp4.Packet {
	mac := p.CHAddr().String()

	switch msgType {
	case dhcp4.Discover:
		log.Printf("DHCP Discover from %s", mac)
		return s.handleDiscover(p, options)

	case dhcp4.Request:
		log.Printf("DHCP Request from %s", mac)
		return s.handleRequest(p, options)

	case dhcp4.Release:
		log.Printf("DHCP Release from %s", mac)
		s.ipPool.Release(mac)
		return nil

	default:
		return nil
	}
}

// handleDiscover 处理DHCP Discover
func (s *DHCPService) handleDiscover(p dhcp4.Packet, options dhcp4.Options) dhcp4.Packet {
	mac := p.CHAddr().String()

	// 分配IP
	ip := s.ipPool.Allocate(mac)
	if ip == nil {
		log.Printf("No available IP for %s", mac)
		return nil
	}

	// 构造Offer响应
	return dhcp4.ReplyPacket(p, dhcp4.Offer, s.serverIP, ip, s.leaseTime,
		s.getDHCPOptions(ip).SelectOrderOrAll(options[dhcp4.OptionParameterRequestList]))
}

// handleRequest 处理DHCP Request
func (s *DHCPService) handleRequest(p dhcp4.Packet, options dhcp4.Options) dhcp4.Packet {
	mac := p.CHAddr().String()
	requestedIP := net.IP(options[dhcp4.OptionRequestedIPAddress])

	// 验证请求的IP是否分配给该MAC
	if !s.ipPool.IsAllocated(mac, requestedIP) {
		return dhcp4.ReplyPacket(p, dhcp4.NAK, s.serverIP, nil, 0, nil)
	}

	// 返回ACK
	return dhcp4.ReplyPacket(p, dhcp4.ACK, s.serverIP, requestedIP, s.leaseTime,
		s.getDHCPOptions(requestedIP).SelectOrderOrAll(options[dhcp4.OptionParameterRequestList]))
}

// getDHCPOptions 获取DHCP选项
func (s *DHCPService) getDHCPOptions(ip net.IP) dhcp4.Options {
	return dhcp4.Options{
		dhcp4.OptionSubnetMask:       []byte{255, 255, 255, 0},
		dhcp4.OptionRouter:           []byte(s.serverIP),
		dhcp4.OptionDomainNameServer: []byte(s.serverIP),
		dhcp4.OptionBootFileName:     []byte(s.bootFile),
		dhcp4.OptionTFTPServerName:   []byte(s.tftpServer),
		dhcp4.OptionVendorClassIdentifier: []byte("PXEClient"),
	}
}

// Start 启动DHCP服务
func (s *DHCPService) Start(port int) error {
	log.Printf("Starting DHCP server on port %d", port)
	return dhcp4.ListenAndServe(s)
}

// inc IP递增工具函数
func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// bytesCompare 比较字节数组
func bytesCompare(a, b []byte) int {
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	for i := 0; i < len(a); i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

