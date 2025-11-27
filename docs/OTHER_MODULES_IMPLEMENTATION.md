# 其他模块实现指南

## 已实现模块概览

### ✅ 已完成
1. **场所管理** - `handlers/scope.go`
2. **工作站管理** - `handlers/workstation.go`
3. **工作站控制** - `handlers/workstation_ctrl.go`
4. **卷管理** - `handlers/volume.go` + `service/volume_service.go`
5. **分组管理** - `handlers/group.go`
6. **系统管理** - `handlers/system.go`
7. **硬件管理** - `handlers/hardware.go`
8. **PNP管理** - `handlers/pnp.go`
9. **操作日志** - `models/operation_log.go` + middleware

### 🔨 需要实现的核心功能
1. PXE启动服务
2. Wake-on-LAN
3. Leader/Follower同步机制
4. 网络管理（路由器、交换机、VLAN）

---

## 一、PXE启动服务实现

PXE(Preboot eXecution Environment)是无盘系统的核心，负责工作站网络启动。

### 1.1 架构设计

```
┌─────────────┐                  ┌─────────────────┐
│ 工作站(PXE) │                  │  DL-Kit-V2服务   │
│             │                  │                  │
│  1. DHCP请求│──────────────────►│  DHCP服务        │
│             │◄──────────────────│  (提供IP+TFTP)   │
│             │                  │                  │
│  2. TFTP请求│──────────────────►│  TFTP服务        │
│             │◄──────────────────│  (传输引导文件)   │
│             │                  │                  │
│  3. HTTP下载│──────────────────►│  HTTP服务        │
│             │◄══════════════════│  (传输系统镜像)   │
│             │                  │                  │
└─────────────┘                  └─────────────────┘
```

### 1.2 DHCP服务实现

创建 `internal/service/dhcp_service.go`:

```go
package service

import (
	"log"
	"net"
	"time"

	"github.com/krolaw/dhcp4"
)

// DHCPService DHCP服务
type DHCPService struct {
	serverIP    net.IP
	tftpServer  string
	bootFile    string
	leaseTime   time.Duration
	ipPool      *IPPool
}

// IPPool IP地址池
type IPPool struct {
	startIP net.IP
	endIP   net.IP
	leases  map[string]*Lease
}

// Lease 租约
type Lease struct {
	MAC       string
	IP        net.IP
	Hostname  string
	ExpiresAt time.Time
}

// NewDHCPService 创建DHCP服务
func NewDHCPService(serverIP, startIP, endIP, tftpServer string) *DHCPService {
	return &DHCPService{
		serverIP:   net.ParseIP(serverIP),
		tftpServer: tftpServer,
		bootFile:   "pxelinux.0", // PXE引导文件
		leaseTime:  24 * time.Hour,
		ipPool:     NewIPPool(startIP, endIP),
	}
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
```

### 1.3 TFTP服务实现

创建 `internal/service/tftp_service.go`:

```go
package service

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/pin/tftp"
)

// TFTPService TFTP服务
type TFTPService struct {
	rootDir string
}

// NewTFTPService 创建TFTP服务
func NewTFTPService(rootDir string) *TFTPService {
	return &TFTPService{
		rootDir: rootDir,
	}
}

// ReadHandler 处理读取请求
func (s *TFTPService) ReadHandler(filename string, rf io.ReaderFrom) error {
	// 安全检查：防止路径穿越
	fullPath := filepath.Join(s.rootDir, filename)
	if !filepath.HasPrefix(fullPath, s.rootDir) {
		log.Printf("Invalid file path: %s", filename)
		return os.ErrPermission
	}

	// 打开文件
	file, err := os.Open(fullPath)
	if err != nil {
		log.Printf("Failed to open file %s: %v", filename, err)
		return err
	}
	defer file.Close()

	log.Printf("Serving file: %s", filename)

	// 传输文件
	n, err := rf.ReadFrom(file)
	if err != nil {
		log.Printf("Failed to transfer file %s: %v", filename, err)
		return err
	}

	log.Printf("Transferred %d bytes of %s", n, filename)
	return nil
}

// Start 启动TFTP服务
func (s *TFTPService) Start(port int) error {
	server := tftp.NewServer(s.ReadHandler, nil)
	server.SetTimeout(5 * time.Second)

	log.Printf("Starting TFTP server on port %d, root: %s", port, s.rootDir)
	return server.ListenAndServe(fmt.Sprintf(":%d", port))
}
```

### 1.4 PXE启动流程配置

创建 `boot` 目录结构:

```
boot/
├── pxelinux.0              # PXE引导加载器
├── pxelinux.cfg/
│   ├── default             # 默认配置
│   └── 01-aa-bb-cc-dd-ee-ff # MAC地址特定配置
├── vmlinuz                 # Linux内核（如果使用Linux）
├── initrd.img              # 初始化RAM磁盘
└── memdisk                 # 内存盘工具
```

`pxelinux.cfg/default` 配置示例:

```
DEFAULT menu.c32
PROMPT 0
TIMEOUT 300

MENU TITLE DL-Kit-V2 无盘启动菜单

LABEL windows10
    MENU LABEL Windows 10 专业版
    KERNEL memdisk
    INITRD /images/win10.iso
    APPEND iso raw

LABEL windows11
    MENU LABEL Windows 11 专业版
    KERNEL memdisk
    INITRD /images/win11.iso
    APPEND iso raw

LABEL local
    MENU LABEL 从本地硬盘启动
    LOCALBOOT 0
```

---

## 二、Wake-on-LAN实现

唤醒工作站需要发送魔术包(Magic Packet)。

### 2.1 创建WOL服务

创建 `internal/service/wol_service.go`:

```go
package service

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

// WOLService Wake-on-LAN服务
type WOLService struct{}

// NewWOLService 创建WOL服务
func NewWOLService() *WOLService {
	return &WOLService{}
}

// Wake 唤醒指定MAC地址的工作站
func (s *WOLService) Wake(macAddr string) error {
	// 解析MAC地址
	mac, err := parseMAC(macAddr)
	if err != nil {
		return fmt.Errorf("invalid MAC address: %v", err)
	}

	// 构造魔术包
	packet := s.createMagicPacket(mac)

	// 广播魔术包
	return s.broadcast(packet)
}

// createMagicPacket 创建魔术包
// 格式: 6字节0xFF + 16次重复的MAC地址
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
	// 创建UDP连接
	conn, err := net.Dial("udp", "255.255.255.255:9")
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
func parseMAC(macAddr string) ([]byte, error) {
	// 移除分隔符
	macAddr = strings.ReplaceAll(macAddr, ":", "")
	macAddr = strings.ReplaceAll(macAddr, "-", "")
	macAddr = strings.ToUpper(macAddr)

	if len(macAddr) != 12 {
		return nil, fmt.Errorf("invalid MAC address length")
	}

	mac := make([]byte, 6)
	for i := 0; i < 6; i++ {
		b := macAddr[i*2 : i*2+2]
		var val uint16
		fmt.Sscanf(b, "%02X", &val)
		mac[i] = byte(val)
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
```

### 2.2 集成到Handler

更新 `handlers/workstation_ctrl.go` 中的 `AwakeWorkstation`:

```go
// AwakeWorkstation Wake-on-LAN 唤醒
func AwakeWorkstation(c *gin.Context) {
	var req WorkstationCtrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 获取工作站MAC地址
	var workstations []models.Workstation
	if err := database.DB.Where("guid IN ?", req.GUIDs).Find(&workstations).Error; err != nil {
		common.InternalError(c, err)
		return
	}

	// 创建WOL服务
	wolService := service.NewWOLService()

	successCount := 0
	var errors []string

	for _, ws := range workstations {
		// 发送魔术包
		if err := wolService.Wake(ws.MAC); err != nil {
			errors = append(errors, ws.WorkstationName+": "+err.Error())
		} else {
			successCount++
		}
	}

	common.Success(c, gin.H{
		"success": successCount,
		"failed":  len(errors),
		"errors":  errors,
	}, "唤醒命令已发送")
}
```

---

## 三、Leader/Follower同步机制

实现高可用的主从架构。

### 3.1 架构设计

```
┌──────────────────┐              ┌──────────────────┐
│  Leader节点      │              │  Follower节点     │
│  (读写)          │              │  (只读)           │
│                  │              │                   │
│  1. 接收写请求   │              │  1. 拒绝写请求    │
│  2. 写入本地DB   │              │  2. 转发到Leader  │
│  3. 推送变更     │─────────────►│  3. 同步数据      │
│  4. 确认完成     │◄─────────────│  4. 返回确认      │
│                  │              │                   │
└──────────────────┘              └──────────────────┘
```

### 3.2 同步服务实现

创建 `internal/service/sync_service.go`:

```go
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
)

// SyncService 数据同步服务
type SyncService struct {
	role         string
	followerURLs []string
	syncInterval time.Duration
}

// SyncEvent 同步事件
type SyncEvent struct {
	Type      string      `json:"type"`      // create, update, delete
	Table     string      `json:"table"`     // 表名
	Data      interface{} `json:"data"`      // 数据
	Timestamp time.Time   `json:"timestamp"` // 时间戳
}

// NewSyncService 创建同步服务
func NewSyncService() *SyncService {
	return &SyncService{
		role:         config.GlobalConfig.Cluster.Role,
		followerURLs: []string{}, // 从配置读取Follower列表
		syncInterval: 10 * time.Second,
	}
}

// Start 启动同步服务
func (s *SyncService) Start() {
	if s.role == "leader" {
		// Leader定期推送变更
		go s.pushChanges()
	} else {
		// Follower定期拉取变更
		go s.pullChanges()
	}
}

// pushChanges Leader推送变更到Follower
func (s *SyncService) pushChanges() {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()

	for range ticker.C {
		// 获取最近的变更（从operation_log）
		events := s.getRecentChanges()

		// 推送到所有Follower
		for _, url := range s.followerURLs {
			go s.sendToFollower(url, events)
		}
	}
}

// pullChanges Follower从Leader拉取变更
func (s *SyncService) pullChanges() {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()

	leaderURL := config.GlobalConfig.Cluster.LeaderAddr

	for range ticker.C {
		events, err := s.fetchFromLeader(leaderURL)
		if err != nil {
			log.Printf("Failed to fetch changes from leader: %v", err)
			continue
		}

		// 应用变更
		s.applyChanges(events)
	}
}

// getRecentChanges 获取最近的变更
func (s *SyncService) getRecentChanges() []SyncEvent {
	// 从operation_log获取最近的写操作
	var logs []models.OperationLog
	cutoff := time.Now().Add(-s.syncInterval)

	database.DB.Where("created_at > ?", cutoff).
		Order("created_at ASC").
		Find(&logs)

	events := []SyncEvent{}
	for _, log := range logs {
		event := SyncEvent{
			Type:      log.Action,
			Table:     log.Module,
			Timestamp: log.CreatedAt,
		}
		// 根据module和action解析数据
		// 这里需要实现具体的数据解析逻辑
		events = append(events, event)
	}

	return events
}

// sendToFollower 发送变更到Follower
func (s *SyncService) sendToFollower(url string, events []SyncEvent) error {
	data, err := json.Marshal(events)
	if err != nil {
		return err
	}

	resp, err := http.Post(
		url+"/api/sync/apply",
		"application/json",
		bytes.NewBuffer(data),
	)
	if err != nil {
		log.Printf("Failed to send to follower %s: %v", url, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("follower returned status %d", resp.StatusCode)
	}

	return nil
}

// fetchFromLeader 从Leader获取变更
func (s *SyncService) fetchFromLeader(url string) ([]SyncEvent, error) {
	resp, err := http.Get(url + "/api/sync/changes")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var events []SyncEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, err
	}

	return events, nil
}

// applyChanges 应用变更到本地数据库
func (s *SyncService) applyChanges(events []SyncEvent) {
	for _, event := range events {
		switch event.Type {
		case "create":
			s.applyCreate(event)
		case "update":
			s.applyUpdate(event)
		case "delete":
			s.applyDelete(event)
		}
	}
}

// applyCreate 应用创建操作
func (s *SyncService) applyCreate(event SyncEvent) {
	// 根据table类型创建对应的记录
	// 需要实现具体的创建逻辑
}

// applyUpdate 应用更新操作
func (s *SyncService) applyUpdate(event SyncEvent) {
	// 根据table类型更新对应的记录
}

// applyDelete 应用删除操作
func (s *SyncService) applyDelete(event SyncEvent) {
	// 根据table类型删除对应的记录
}
```

### 3.3 同步API Handler

创建 `internal/handlers/sync.go`:

```go
package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/service"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

var syncService = service.NewSyncService()

// GetChanges Leader提供变更数据
func GetChanges(c *gin.Context) {
	// 只有Leader可以提供变更
	if !isLeader() {
		common.Failed(c, "当前节点不是Leader", nil)
		return
	}

	// 获取最近的变更
	events := syncService.GetRecentChanges()

	common.Success(c, events, "获取变更成功")
}

// ApplyChanges Follower应用变更
func ApplyChanges(c *gin.Context) {
	// 只有Follower可以应用变更
	if isLeader() {
		common.Failed(c, "Leader节点不接受同步", nil)
		return
	}

	var events []service.SyncEvent
	if err := c.ShouldBindJSON(&events); err != nil {
		common.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 应用变更
	syncService.ApplyChanges(events)

	common.Success(c, nil, "应用变更成功")
}

func isLeader() bool {
	return config.GlobalConfig.Cluster.Role == "leader"
}
```

---

## 四、依赖安装

添加必要的依赖到 `go.mod`:

```bash
# DHCP服务
go get github.com/krolaw/dhcp4

# TFTP服务
go get github.com/pin/tftp
```

---

## 五、集成启动

更新 `cmd/server/main.go` 集成这些服务:

```go
func main() {
	// ... 现有代码 ...

	// 启动PXE服务（如果启用）
	if os.Getenv("ENABLE_PXE") == "true" {
		go startPXEServices()
	}

	// 启动同步服务
	syncService := service.NewSyncService()
	syncService.Start()

	// ... 现有代码 ...
}

func startPXEServices() {
	// 启动DHCP服务
	dhcpService := service.NewDHCPService(
		"192.168.1.1",      // 服务器IP
		"192.168.1.100",    // IP池开始
		"192.168.1.200",    // IP池结束
		"192.168.1.1",      // TFTP服务器
	)
	go dhcpService.Start(67)

	// 启动TFTP服务
	tftpService := service.NewTFTPService("./boot")
	go tftpService.Start(69)
}
```

---

## 六、测试指南

### 6.1 测试Wake-on-LAN

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WS-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

### 6.2 测试分组管理

```bash
# 创建分组
curl -X POST http://localhost:19911/api/group/create \
  -d '{"name": "一层机房", "scopeGuid": "{SCOPE-GUID}"}'

# 创建子分组
curl -X POST http://localhost:19911/api/group/create \
  -d '{"name": "VIP区", "parentGuid": "{PARENT-GUID}", "scopeGuid": "{SCOPE-GUID}"}'

# 查询分组树
curl -X POST http://localhost:19911/api/group/query \
  -d '{"scopeGuid": "{SCOPE-GUID}"}'
```

### 6.3 测试系统状态

```bash
# 获取系统状态
curl -X POST http://localhost:19911/api/system/status

# 获取仪表盘统计
curl -X POST http://localhost:19911/api/system/dashboard \
  -d '{"scopeGuid": "{SCOPE-GUID}"}'

# 查询操作日志
curl -X POST http://localhost:19911/api/system/log/query \
  -d '{"page": 1, "pageSize": 20}'
```

---

## 七、总结

### 已实现模块
✅ 场所管理
✅ 分组管理（树形结构）
✅ 工作站管理（CRUD + 控制）
✅ 卷管理（差分卷 + 超级模式）
✅ 系统管理（状态监控 + 操作日志）
✅ PNP管理
✅ 硬件管理

### 需要额外实现
🔨 PXE启动服务（DHCP + TFTP）
🔨 Wake-on-LAN（已提供实现方案）
🔨 Leader/Follower同步（已提供实现方案）
🔨 网络管理（路由器、交换机、VLAN - 可选）

### 下一步建议
1. 根据实际需求选择实现PXE服务
2. 实现Wake-on-LAN功能
3. 完善Leader/Follower同步机制
4. 开发前端管理界面
5. 添加单元测试和集成测试
6. 编写API文档（可使用Swagger）
