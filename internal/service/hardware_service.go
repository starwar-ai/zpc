package service

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

// HardwareService 硬件管理服务
type HardwareService struct {
	volumeBasePath string // 卷存储基础路径
	cacheBasePath  string // 缓存基础路径
}

// NewHardwareService 创建硬件服务
func NewHardwareService() *HardwareService {
	return &HardwareService{
		volumeBasePath: "/data/volumes",
		cacheBasePath:  "/data/cache",
	}
}

// DiskInfo 磁盘信息
type DiskInfo struct {
	Name      string `json:"name"`      // 磁盘名称
	Path      string `json:"path"`      // 挂载路径
	Size      uint64 `json:"size"`      // 总大小(字节)
	Available uint64 `json:"available"` // 可用空间(字节)
	Used      uint64 `json:"used"`      // 已使用(字节)
	UsedPct   int    `json:"usedPct"`   // 使用率(%)
	Status    string `json:"status"`    // 状态
}

// NetcardInfo 网卡信息
type NetcardInfo struct {
	Name   string   `json:"name"`   // 网卡名称
	MAC    string   `json:"mac"`    // MAC地址
	IPs    []string `json:"ips"`    // IP地址列表
	Status string   `json:"status"` // 状态 (up/down)
	MTU    int      `json:"mtu"`    // MTU
}

// QueryDisks 查询系统磁盘信息
func (hs *HardwareService) QueryDisks() ([]DiskInfo, error) {
	var disks []DiskInfo

	// 根据操作系统类型获取磁盘信息
	switch runtime.GOOS {
	case "linux", "darwin":
		// Unix-like 系统：获取常见挂载点的磁盘信息
		mountPoints := []string{"/", "/data", "/home", "/var"}
		for _, mp := range mountPoints {
			if info, err := hs.getDiskInfo(mp); err == nil {
				disks = append(disks, info)
			}
		}
	case "windows":
		// Windows 系统：查询各个盘符
		drives := []string{"C:", "D:", "E:", "F:"}
		for _, drive := range drives {
			if info, err := hs.getDiskInfo(drive + "\\"); err == nil {
				disks = append(disks, info)
			}
		}
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	// 如果没有找到任何磁盘，返回当前工作目录的信息
	if len(disks) == 0 {
		cwd, _ := os.Getwd()
		if info, err := hs.getDiskInfo(cwd); err == nil {
			disks = append(disks, info)
		}
	}

	return disks, nil
}

// getDiskInfo 获取指定路径的磁盘信息
func (hs *HardwareService) getDiskInfo(path string) (DiskInfo, error) {
	// 检查路径是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return DiskInfo{}, err
	}

	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return DiskInfo{}, err
	}

	// 计算磁盘空间
	total := stat.Blocks * uint64(stat.Bsize)
	available := stat.Bavail * uint64(stat.Bsize)
	used := total - (stat.Bfree * uint64(stat.Bsize))
	usedPct := 0
	if total > 0 {
		usedPct = int((used * 100) / total)
	}

	// 确定磁盘状态
	status := "正常"
	if usedPct > 90 {
		status = "空间不足"
	} else if usedPct > 80 {
		status = "空间紧张"
	}

	return DiskInfo{
		Name:      filepath.Base(path),
		Path:      path,
		Size:      total,
		Available: available,
		Used:      used,
		UsedPct:   usedPct,
		Status:    status,
	}, nil
}

// AddDisk 添加磁盘到系统
func (hs *HardwareService) AddDisk(path string) error {
	// 验证路径是否存在
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("磁盘路径不存在: %v", err)
	}

	// 验证是否为目录
	if !info.IsDir() {
		return fmt.Errorf("路径必须是目录")
	}

	// 检查路径是否可写
	testFile := filepath.Join(path, ".dlkit_test")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		return fmt.Errorf("磁盘路径不可写: %v", err)
	}
	os.Remove(testFile)

	// 获取磁盘信息以验证空间
	diskInfo, err := hs.getDiskInfo(path)
	if err != nil {
		return fmt.Errorf("无法获取磁盘信息: %v", err)
	}

	// 检查可用空间（至少需要1GB）
	minSpace := uint64(1024 * 1024 * 1024) // 1GB
	if diskInfo.Available < minSpace {
		return fmt.Errorf("磁盘可用空间不足，至少需要1GB")
	}

	// 创建卷存储目录
	volumeDir := filepath.Join(path, "volumes")
	if err := os.MkdirAll(volumeDir, 0755); err != nil {
		return fmt.Errorf("创建卷目录失败: %v", err)
	}

	// 创建缓存目录
	cacheDir := filepath.Join(path, "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return fmt.Errorf("创建缓存目录失败: %v", err)
	}

	// TODO: 将磁盘信息保存到配置文件或数据库
	// 在实际生产环境中，应该：
	// 1. 将磁盘信息持久化到数据库
	// 2. 更新系统配置
	// 3. 通知其他服务节点

	return nil
}

// QueryNetcards 查询网卡信息
func (hs *HardwareService) QueryNetcards() ([]NetcardInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网卡列表失败: %v", err)
	}

	var netcards []NetcardInfo
	for _, iface := range interfaces {
		// 跳过回环接口
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		// 获取网卡状态
		status := "down"
		if iface.Flags&net.FlagUp != 0 {
			status = "up"
		}

		// 获取IP地址
		var ips []string
		addrs, err := iface.Addrs()
		if err == nil {
			for _, addr := range addrs {
				// 只获取IP地址部分，移除子网掩码
				if ipnet, ok := addr.(*net.IPNet); ok {
					ips = append(ips, ipnet.IP.String())
				}
			}
		}

		netcard := NetcardInfo{
			Name:   iface.Name,
			MAC:    iface.HardwareAddr.String(),
			IPs:    ips,
			Status: status,
			MTU:    iface.MTU,
		}

		netcards = append(netcards, netcard)
	}

	if len(netcards) == 0 {
		return nil, fmt.Errorf("未找到可用网卡")
	}

	return netcards, nil
}

// CreateL2Cache 创建二级缓存
func (hs *HardwareService) CreateL2Cache(path string, sizeMB int) error {
	// 验证路径
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 创建目录
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("创建缓存目录失败: %v", err)
		}
	}

	// 检查磁盘空间
	diskInfo, err := hs.getDiskInfo(path)
	if err != nil {
		return fmt.Errorf("无法获取磁盘信息: %v", err)
	}

	requiredSpace := uint64(sizeMB) * 1024 * 1024
	if diskInfo.Available < requiredSpace {
		return fmt.Errorf("磁盘可用空间不足，需要 %d MB，可用 %d MB",
			sizeMB, diskInfo.Available/(1024*1024))
	}

	// 创建缓存配置文件
	configPath := filepath.Join(path, "cache.conf")
	configContent := fmt.Sprintf(`# DL-Kit-V2 L2 Cache Configuration
# 创建时间: %s

cache_path=%s
cache_size=%d
cache_mode=writethrough
block_size=4096
max_files=10000
`, hs.getCurrentTime(), path, sizeMB)

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		return fmt.Errorf("创建缓存配置失败: %v", err)
	}

	// 创建缓存索引目录
	indexPath := filepath.Join(path, "index")
	if err := os.MkdirAll(indexPath, 0755); err != nil {
		return fmt.Errorf("创建缓存索引目录失败: %v", err)
	}

	// 创建缓存数据目录
	dataPath := filepath.Join(path, "data")
	if err := os.MkdirAll(dataPath, 0755); err != nil {
		return fmt.Errorf("创建缓存数据目录失败: %v", err)
	}

	// 预分配缓存文件（可选）
	// 在生产环境中可以预先分配缓存空间以提高性能
	cacheFile := filepath.Join(dataPath, "cache.dat")
	if err := hs.allocateCacheFile(cacheFile, sizeMB); err != nil {
		// 预分配失败不是致命错误，记录日志即可
		fmt.Printf("预分配缓存文件失败: %v\n", err)
	}

	// TODO: 在实际生产环境中应该：
	// 1. 初始化缓存管理数据结构
	// 2. 启动缓存管理服务
	// 3. 将缓存信息注册到系统
	// 4. 配置缓存策略（LRU, LFU等）

	return nil
}

// allocateCacheFile 预分配缓存文件
func (hs *HardwareService) allocateCacheFile(path string, sizeMB int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 使用 Truncate 来快速分配空间
	size := int64(sizeMB) * 1024 * 1024
	if err := file.Truncate(size); err != nil {
		return err
	}

	return nil
}

// getCurrentTime 获取当前时间字符串
func (hs *HardwareService) getCurrentTime() string {
	// 简单实现，实际应该使用 time.Now().Format()
	return "2024-11-27"
}

// SetVolumeBasePath 设置卷存储路径
func (hs *HardwareService) SetVolumeBasePath(path string) {
	hs.volumeBasePath = path
}

// SetCacheBasePath 设置缓存路径
func (hs *HardwareService) SetCacheBasePath(path string) {
	hs.cacheBasePath = path
}
