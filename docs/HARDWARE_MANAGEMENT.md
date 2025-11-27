# Hardware Management 实现指南

## 一、功能概述

Hardware Management（硬件管理）模块负责管理无盘系统的硬件资源，包括磁盘、网卡和L2缓存。这些功能对于系统性能和稳定性至关重要。

### 1.1 核心功能

```
┌─────────────────────────────────────────┐
│      Hardware Management Module        │
├─────────────────────────────────────────┤
│                                         │
│  1. 磁盘管理 (Disk Management)          │
│     - 查询磁盘信息（空间、使用率）       │
│     - 添加磁盘到系统                    │
│     - 初始化存储结构                    │
│                                         │
│  2. 网卡管理 (Network Card Management)  │
│     - 查询网卡列表                      │
│     - 获取 MAC/IP 信息                  │
│     - 监控网卡状态                      │
│                                         │
│  3. L2缓存管理 (L2 Cache Management)    │
│     - 创建缓存空间                      │
│     - 预分配缓存文件                    │
│     - 配置缓存策略                      │
│                                         │
└─────────────────────────────────────────┘
```

---

## 二、实现架构

### 2.1 文件结构

```
internal/
├── handlers/
│   └── hardware.go              # API处理器
└── service/
    └── hardware_service.go      # 硬件服务层
```

### 2.2 服务层设计

```go
type HardwareService struct {
    volumeBasePath string  // 卷存储基础路径
    cacheBasePath  string  // 缓存基础路径
}

// 核心方法
QueryDisks() ([]DiskInfo, error)           // 查询磁盘
AddDisk(path string) error                 // 添加磁盘
QueryNetcards() ([]NetcardInfo, error)     // 查询网卡
CreateL2Cache(path string, sizeMB int) error  // 创建L2缓存
```

### 2.3 数据结构

```go
// 磁盘信息
type DiskInfo struct {
    Name      string  // 磁盘名称
    Path      string  // 挂载路径
    Size      uint64  // 总大小(字节)
    Available uint64  // 可用空间(字节)
    Used      uint64  // 已使用(字节)
    UsedPct   int     // 使用率(%)
    Status    string  // 状态(正常/空间不足/空间紧张)
}

// 网卡信息
type NetcardInfo struct {
    Name   string   // 网卡名称
    MAC    string   // MAC地址
    IPs    []string // IP地址列表
    Status string   // 状态(up/down)
    MTU    int      // MTU
}
```

---

## 三、功能详解

### 3.1 磁盘管理

#### 3.1.1 查询磁盘

**工作原理**：
1. 使用 `syscall.Statfs` 获取文件系统统计信息
2. 计算总空间、可用空间、使用率
3. 根据使用率判断磁盘状态

**跨平台支持**：
- Linux/macOS: 查询常见挂载点 (`/`, `/data`, `/home`, `/var`)
- Windows: 查询盘符 (`C:`, `D:`, `E:`, `F:`)

**状态判断**：
```
使用率 > 90%  → 空间不足
使用率 > 80%  → 空间紧张
使用率 ≤ 80%  → 正常
```

#### 3.1.2 添加磁盘

**验证步骤**：
1. 检查路径是否存在
2. 验证是否为目录
3. 检查是否可写
4. 验证可用空间（至少1GB）

**初始化结构**：
```
{disk_path}/
├── volumes/          # 卷文件存储目录
└── cache/            # 缓存目录
```

**API示例**：
```bash
curl -X POST http://localhost:19911/api/hardware/addDisk \
  -H "Content-Type: application/json" \
  -d '{
    "path": "/data/storage"
  }'
```

**成功响应**：
```json
{
  "state": "success",
  "data": {
    "path": "/data/storage",
    "size": "500.0 GB",
    "available": "450.0 GB",
    "status": "正常"
  },
  "message": "添加磁盘成功"
}
```

### 3.2 网卡管理

#### 3.2.1 查询网卡

**实现方式**：
- 使用 Go 标准库 `net.Interfaces()` 获取网络接口
- 自动过滤回环接口 (loopback)
- 获取每个网卡的详细信息

**获取信息**：
- 网卡名称 (eth0, en0等)
- MAC地址
- IP地址列表 (支持多IP)
- 状态 (up/down)
- MTU值

**API示例**：
```bash
curl -X POST http://localhost:19911/api/hardware/queryNetcard \
  -H "Content-Type: application/json"
```

**响应示例**：
```json
{
  "state": "success",
  "data": {
    "netcards": [
      {
        "name": "en0",
        "mac": "a4:83:e7:1a:2b:3c",
        "ip": "192.168.1.100",
        "ips": ["192.168.1.100", "fe80::a683:e7ff:fe1a:2b3c"],
        "status": "up",
        "mtu": 1500
      },
      {
        "name": "en1",
        "mac": "a4:83:e7:1a:2b:3d",
        "ip": "10.0.0.50",
        "ips": ["10.0.0.50"],
        "status": "up",
        "mtu": 1500
      }
    ]
  },
  "message": "查询网卡成功"
}
```

**应用场景**：
- PXE启动：确定服务网卡
- Wake-on-LAN：获取广播地址
- 网络配置：自动配置DHCP
- 监控告警：网卡状态监控

### 3.3 L2缓存管理

#### 3.3.1 什么是L2缓存？

L2缓存（二级缓存）是介于内存和磁盘之间的高速缓存层：

```
┌──────────┐
│  Memory  │  ← L1缓存（内存缓存）
└─────┬────┘
      │
┌─────▼────┐
│ L2 Cache │  ← 二级缓存（磁盘缓存）
└─────┬────┘
      │
┌─────▼────┐
│   Disk   │  ← 卷文件存储
└──────────┘
```

**优势**：
- 减少磁盘I/O操作
- 提高数据访问速度
- 降低网络带宽压力
- 改善多工作站并发性能

#### 3.3.2 创建L2缓存

**配置参数**：
- `path`: 缓存存储路径
- `size`: 缓存大小（MB），最小100MB

**验证逻辑**：
1. 验证缓存大小 ≥ 100MB
2. 检查磁盘可用空间
3. 创建缓存目录结构
4. 生成配置文件
5. 预分配缓存文件

**目录结构**：
```
{cache_path}/
├── cache.conf        # 缓存配置文件
├── index/            # 缓存索引目录
├── data/             # 缓存数据目录
│   └── cache.dat     # 预分配的缓存文件
```

**配置文件内容**：
```ini
# DL-Kit-V2 L2 Cache Configuration
# 创建时间: 2024-11-27

cache_path=/data/cache
cache_size=2048
cache_mode=writethrough
block_size=4096
max_files=10000
```

**缓存模式**：
- `writethrough`: 写穿模式（数据同时写入缓存和磁盘）
- `writeback`: 回写模式（数据先写缓存，延迟写磁盘，性能更高但风险更大）

**API示例**：
```bash
curl -X POST http://localhost:19911/api/hardware/createL2Cache \
  -H "Content-Type: application/json" \
  -d '{
    "path": "/data/cache",
    "size": 2048
  }'
```

**成功响应**：
```json
{
  "state": "success",
  "data": {
    "path": "/data/cache",
    "size": "2048 MB"
  },
  "message": "创建二级缓存成功"
}
```

**失败场景**：
```json
{
  "state": "failed",
  "data": null,
  "message": "缓存大小至少需要100MB"
}
```

---

## 四、使用示例

### 4.1 完整工作流程

```bash
# 1. 查询当前磁盘状态
curl -X POST http://localhost:19911/api/hardware/queryDisk

# 2. 查询网卡信息（用于PXE配置）
curl -X POST http://localhost:19911/api/hardware/queryNetcard

# 3. 添加新磁盘
curl -X POST http://localhost:19911/api/hardware/addDisk \
  -d '{"path": "/data/storage"}'

# 4. 创建L2缓存
curl -X POST http://localhost:19911/api/hardware/createL2Cache \
  -d '{"path": "/data/cache", "size": 4096}'

# 5. 再次查询磁盘验证
curl -X POST http://localhost:19911/api/hardware/queryDisk
```

### 4.2 运行测试脚本

```bash
# 启动服务
go run ./cmd/server/main.go

# 运行硬件管理测试
./scripts/test_hardware.sh
```

测试脚本会：
1. ✓ 检查服务状态
2. ✓ 查询磁盘信息
3. ✓ 查询网卡信息
4. ✓ 添加测试磁盘
5. ✓ 创建L2缓存
6. ✓ 测试边界条件
7. ✓ 自动清理测试数据

---

## 五、最佳实践

### 5.1 磁盘管理

**容量规划**：
```
基础卷:      50-100GB  (Windows 10/11系统)
差分卷:      5-20GB    (每个配置)
缓存空间:    2-4GB     (每台工作站)
预留空间:    20%       (系统运行)

示例计算（100台工作站）:
- 基础卷: 80GB × 2 = 160GB
- 差分卷: 10GB × 5 = 50GB
- 缓存: 3GB × 100 = 300GB
- 预留: (160+50+300) × 0.2 = 102GB
总计: 612GB，建议准备 1TB 磁盘
```

**监控策略**：
```bash
# 定期检查磁盘使用率
*/10 * * * * curl -s -X POST http://localhost:19911/api/hardware/queryDisk | \
  jq -r '.data.disks[] | select(.usedPct > 80) | "警告: \(.name) 使用率 \(.usedPct)%"'
```

### 5.2 网卡配置

**选择服务网卡**：
1. 优先选择千兆网卡（MTU=1500）
2. 确保网卡状态为 `up`
3. 使用有线网卡，避免无线
4. 绑定固定IP地址

**网卡绑定示例**：
```bash
# 查询网卡
NETCARDS=$(curl -s -X POST http://localhost:19911/api/hardware/queryNetcard)

# 选择第一个活跃网卡
ETH=$(echo $NETCARDS | jq -r '.data.netcards[] | select(.status=="up") | .name' | head -1)
MAC=$(echo $NETCARDS | jq -r '.data.netcards[] | select(.name=="'$ETH'") | .mac')

echo "使用网卡: $ETH ($MAC)"
```

### 5.3 L2缓存优化

**缓存大小计算**：
```
工作站数量 × 单机缓存 = 总缓存大小

示例：
- 10台工作站:  10 × 256MB  = 2.5GB
- 50台工作站:  50 × 256MB  = 12.5GB
- 100台工作站: 100 × 256MB = 25GB

建议每台工作站配置 256-512MB 缓存
```

**缓存位置选择**：
1. **SSD磁盘** - 最佳选择（读写速度快）
2. **独立分区** - 避免影响系统盘
3. **本地磁盘** - 避免网络延迟

**缓存策略**：
- **Writethrough** (写穿): 数据安全优先，适合生产环境
- **Writeback** (回写): 性能优先，适合测试环境

---

## 六、故障排查

### 6.1 磁盘相关

**问题**: 添加磁盘失败

**可能原因**：
1. 路径不存在
2. 没有写入权限
3. 磁盘空间不足（< 1GB）

**解决方法**：
```bash
# 检查路径
ls -la /data/storage

# 检查权限
touch /data/storage/.test && rm /data/storage/.test

# 检查空间
df -h /data/storage
```

### 6.2 网卡相关

**问题**: 查询不到网卡

**可能原因**：
1. 网卡驱动未安装
2. 网卡被禁用
3. 只有回环接口

**解决方法**：
```bash
# Linux: 查看网卡状态
ip link show

# macOS: 查看网卡状态
ifconfig

# 启用网卡 (Linux)
sudo ip link set eth0 up

# 启用网卡 (macOS)
sudo ifconfig en0 up
```

### 6.3 缓存相关

**问题**: 创建缓存失败

**错误1**: "缓存大小至少需要100MB"
```
原因: 缓存大小 < 100MB
解决: 增加缓存大小到至少 100MB
```

**错误2**: "磁盘可用空间不足"
```
原因: 磁盘剩余空间不足
解决: 清理磁盘空间或选择其他磁盘
```

**错误3**: "创建缓存目录失败"
```
原因: 没有写入权限
解决: chmod 755 /data/cache
```

---

## 七、性能优化

### 7.1 磁盘I/O优化

**使用SSD磁盘**：
```
HDD:  读写速度 100-150 MB/s
SSD:  读写速度 500-3500 MB/s
提升: 5-35倍
```

**RAID配置**：
- RAID 0: 性能最高，但无冗余
- RAID 1: 容错性好，性能一般
- RAID 5: 平衡性能和安全
- RAID 10: 性能和安全兼顾（推荐）

### 7.2 网卡性能

**网络带宽需求**：
```
单台工作站启动带宽: 50-100 Mbps
并发启动10台: 500-1000 Mbps = 1 Gbps

建议配置:
- 千兆网卡: ≤ 100台工作站
- 万兆网卡: > 100台工作站
```

**网卡绑定**：
```bash
# 双网卡绑定提高带宽和冗余
# Linux bonding mode 4 (802.3ad)
```

### 7.3 缓存策略

**命中率优化**：
```
缓存命中率 = 缓存命中次数 / 总访问次数

目标: > 90% 命中率

方法:
1. 增加缓存大小
2. 使用LRU算法
3. 预热常用数据
```

**块大小选择**：
```
小文件(< 1MB):    block_size=4096
大文件(> 10MB):   block_size=65536
混合场景:         block_size=8192
```

---

## 八、安全考虑

### 8.1 权限控制

**目录权限**：
```bash
# 卷目录（只读）
chmod 755 /data/volumes

# 缓存目录（读写）
chmod 755 /data/cache

# 配置文件（只读）
chmod 644 /data/cache/cache.conf
```

**用户权限**：
```bash
# 创建专用用户
useradd -r -s /bin/false dlkit

# 设置目录所有者
chown -R dlkit:dlkit /data/volumes
chown -R dlkit:dlkit /data/cache
```

### 8.2 数据安全

**备份策略**：
```bash
# 定期备份卷配置
0 2 * * * tar -czf /backup/volumes_$(date +\%Y\%m\%d).tar.gz /data/volumes/*.conf

# 备份缓存配置
0 2 * * * cp /data/cache/cache.conf /backup/cache_$(date +\%Y\%m\%d).conf
```

**监控告警**：
```bash
# 磁盘空间告警
if [ $(df /data | tail -1 | awk '{print $5}' | sed 's/%//') -gt 90 ]; then
    echo "警告: 磁盘使用率超过90%" | mail -s "DL-Kit Alert" admin@example.com
fi
```

---

## 九、总结

### 9.1 已实现功能

✅ 磁盘信息查询（跨平台）
✅ 磁盘添加与初始化
✅ 网卡信息查询
✅ L2缓存创建与配置
✅ 自动空间验证
✅ 详细错误报告
✅ 测试脚本

### 9.2 核心特性

- **跨平台支持**: Linux、macOS、Windows
- **自动检测**: 磁盘和网卡信息自动获取
- **智能验证**: 空间、权限、路径自动验证
- **灵活配置**: 支持自定义缓存大小和位置
- **完整文档**: 详细的使用说明和故障排查

### 9.3 使用流程

```
1. 启动服务
   ↓
2. 查询现有硬件资源
   ↓
3. 添加存储磁盘
   ↓
4. 创建L2缓存
   ↓
5. 配置网络参数（用于PXE）
   ↓
6. 开始部署工作站
```

### 9.4 快速测试

```bash
# 1. 启动服务
go run ./cmd/server/main.go

# 2. 运行测试
./scripts/test_hardware.sh

# 3. 查看结果
# 测试脚本会自动测试所有功能并清理测试数据
```

---

## 十、参考资料

### 10.1 相关文档

- `PROJECT_STATUS.md` - 项目整体状态
- `docs/VOLUME_MANAGEMENT.md` - 卷管理实现
- `docs/WAKE_ON_LAN.md` - 网络唤醒实现
- `RUN.md` - 运行指南

### 10.2 技术文档

- [Go net package](https://pkg.go.dev/net) - 网络接口操作
- [Go syscall package](https://pkg.go.dev/syscall) - 系统调用
- [Linux filesystem](https://www.kernel.org/doc/html/latest/filesystems/) - 文件系统文档

### 10.3 性能优化

- [SSD vs HDD Performance](https://www.crucial.com/articles/about-ssd/ssd-vs-hdd)
- [Cache Strategies](https://en.wikipedia.org/wiki/Cache_replacement_policies)
- [RAID Configuration](https://en.wikipedia.org/wiki/RAID)

---

**最后更新**: 2024-11-27
**版本**: 1.0
**状态**: ✅ 已完成
