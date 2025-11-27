# Wake-on-LAN 实现指南

## 一、功能概述

Wake-on-LAN (WOL) 是一种网络唤醒技术，允许通过网络远程唤醒处于关机或休眠状态的计算机。

### 1.1 工作原理

```
┌──────────────┐                    ┌──────────────┐
│  DL-Kit-V2   │                    │  工作站(关机) │
│   服务器     │                    │   主板待机    │
│              │                    │              │
│ 1.构造魔术包  │                    │              │
│ 2.UDP广播    │─────────────────► │ 3.网卡接收    │
│              │  255.255.255.255:9 │ 4.识别MAC    │
│              │                    │ 5.唤醒主板    │
│              │                    │ 6.启动系统    │
└──────────────┘                    └──────────────┘
```

### 1.2 魔术包格式

```
┌─────────────────────────────────────────────────────┐
│  6字节0xFF + 16次重复的MAC地址 = 102字节              │
└─────────────────────────────────────────────────────┘

示例（MAC: AA:BB:CC:DD:EE:FF）:
FF FF FF FF FF FF
AA BB CC DD EE FF  (重复1)
AA BB CC DD EE FF  (重复2)
...
AA BB CC DD EE FF  (重复16)
```

---

## 二、实现细节

### 2.1 核心代码

已实现的文件：
- `internal/service/wol_service.go` - WOL服务
- `internal/handlers/workstation_ctrl.go` - API处理器

### 2.2 WOL服务功能

```go
type WOLService struct {
    broadcastAddr string  // 广播地址 (默认 255.255.255.255)
    port          int     // 端口 (默认 9)
}

// 核心方法
Wake(macAddr string) error           // 唤醒单个工作站
WakeBatch(macAddrs []string) error   // 批量唤醒
SetBroadcastAddr(addr string)        // 设置广播地址
SetPort(port int)                    // 设置端口
```

### 2.3 支持的MAC地址格式

- `AA:BB:CC:DD:EE:FF` (冒号分隔，推荐)
- `AA-BB-CC-DD-EE-FF` (短横线分隔)
- `AABBCCDDEEFF` (无分隔符)
- 自动转换为大写

---

## 三、使用方法

### 3.1 API调用

#### 唤醒单个工作站

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WORKSTATION-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**成功响应**:
```json
{
  "state": "success",
  "data": {
    "total": 1,
    "success": 1,
    "failed": 0
  },
  "message": "唤醒命令已发送"
}
```

#### 批量唤醒工作站

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -H "Content-Type: application/json" \
  -d '{
    "guids": [
      "{WORKSTATION-GUID-1}",
      "{WORKSTATION-GUID-2}",
      "{WORKSTATION-GUID-3}"
    ],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**响应（含失败）**:
```json
{
  "state": "success",
  "data": {
    "total": 3,
    "success": 2,
    "failed": 1,
    "errors": [
      "PC003: 未配置MAC地址"
    ]
  },
  "message": "唤醒命令已发送，成功2个，失败1个"
}
```

### 3.2 运行测试脚本

```bash
# 确保服务运行
go run ./cmd/server/main.go

# 另一个终端运行测试
./scripts/test_wol.sh
```

测试脚本会：
1. 创建测试场所
2. 创建测试工作站
3. 发送单个唤醒命令
4. 测试批量唤醒
5. 显示详细结果

---

## 四、前置要求

### 4.1 硬件要求

**工作站主板**：
- ✓ 支持 Wake-on-LAN 功能
- ✓ BIOS中启用 WOL
- ✓ 主板需要通电（ATX电源连接）

**网卡**：
- ✓ 支持 WOL 功能
- ✓ 集成网卡或独立网卡均可
- ✓ 网线需要连接

### 4.2 BIOS设置

进入BIOS设置（通常是开机按 Del/F2/F12）：

1. 找到电源管理选项
   - Power Management
   - ACPI Configuration
   - Advanced Settings

2. 启用以下选项：
   - Wake On LAN
   - Wake On PCI-E
   - Power On By PCI-E
   - PME Event Wake Up

3. 保存并退出

### 4.3 网络要求

**同一局域网**：
- 服务器和工作站必须在同一子网
- 如果跨子网，需要路由器支持定向广播

**路由器配置**：
- 允许UDP广播包
- 允许端口 9（或 7）
- 禁用广播风暴保护（对WOL）

### 4.4 操作系统配置

**Windows系统**：

1. 打开设备管理器
2. 找到网络适配器
3. 右键 → 属性
4. 高级选项卡：
   - 启用 "Wake on Magic Packet"
   - 启用 "Wake on Pattern Match"
5. 电源管理选项卡：
   - ✓ 允许此设备唤醒计算机
   - ✓ 只允许魔术包唤醒计算机

**Linux系统**：

```bash
# 检查网卡是否支持WOL
ethtool eth0 | grep Wake-on

# 启用WOL
sudo ethtool -s eth0 wol g

# 永久启用（添加到启动脚本）
echo "ethtool -s eth0 wol g" >> /etc/rc.local
```

---

## 五、故障排查

### 5.1 唤醒失败

**问题**: 工作站未唤醒

**检查清单**：

1. ✓ BIOS中WOL已启用
2. ✓ 网卡驱动中WOL已启用
3. ✓ 主板通电（电源灯亮）
4. ✓ 网线已连接
5. ✓ MAC地址正确
6. ✓ 服务器和工作站在同一网络

**调试方法**：

```bash
# 1. 检查工作站MAC地址
curl -X POST http://localhost:19911/api/workstation/query \
  -d '{"scopeGuid": "{SCOPE-GUID}"}' | jq '.data.workstations[] | {name, mac}'

# 2. 手动发送魔术包测试（Linux）
wakeonlan AA:BB:CC:DD:EE:FF

# 3. 抓包验证（在服务器上）
sudo tcpdump -i any -XX udp port 9

# 4. 检查防火墙
sudo iptables -L -n | grep 9
```

### 5.2 跨子网唤醒

**问题**: 不同网段的工作站无法唤醒

**解决方案1 - 定向广播**：

修改WOL服务使用定向广播地址：

```go
// 例如：192.168.1.0/24 网段，使用 192.168.1.255
wolService.SetBroadcastAddr("192.168.1.255")
```

**解决方案2 - 配置路由器**：

在路由器上启用定向广播：
```bash
# Cisco路由器
interface GigabitEthernet0/1
  ip directed-broadcast
```

### 5.3 端口冲突

**问题**: 端口9被占用

**解决方案**：

```go
// 使用端口7（备选WOL端口）
wolService.SetPort(7)
```

### 5.4 常见错误信息

| 错误信息 | 原因 | 解决方法 |
|---------|------|---------|
| "未配置MAC地址" | 工作站MAC字段为空 | 更新工作站配置 |
| "invalid MAC address" | MAC地址格式错误 | 使用标准格式 AA:BB:CC:DD:EE:FF |
| "failed to broadcast" | 网络问题 | 检查网络连接和防火墙 |

---

## 六、高级用法

### 6.1 定时唤醒

结合Linux cron实现定时唤醒：

```bash
# 每天早上8点唤醒所有工作站
0 8 * * * curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -d '{"guids": ["..."], "scopeGuid": "..."}'
```

### 6.2 条件唤醒

只唤醒离线的工作站：

```bash
# 查询离线工作站
curl -X POST http://localhost:19911/api/workstation/query \
  -d '{"scopeGuid": "{SCOPE}", "online": 0}' \
  | jq -r '.data.workstations[].guid' \
  | xargs -I {} curl -X POST http://localhost:19911/api/workstationCtrl/awake \
    -d '{"guids": ["{}"], "scopeGuid": "{SCOPE}"}'
```

### 6.3 分组唤醒

按分组唤醒工作站：

```bash
# 1. 查询分组下的工作站
GUIDS=$(curl -X POST http://localhost:19911/api/workstation/query \
  -d '{"scopeGuid": "{SCOPE}", "groupGuid": "{GROUP}"}' \
  | jq -r '.data.workstations[].guid' | jq -R . | jq -s .)

# 2. 批量唤醒
curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -d "{\"guids\": $GUIDS, \"scopeGuid\": \"{SCOPE}\"}"
```

---

## 七、性能说明

### 7.1 性能指标

- **单个唤醒**: < 1ms (仅发送UDP包)
- **批量唤醒**: 线性增长，约 1ms/台
- **网络开销**: 102字节/台
- **并发支持**: 无限制（UDP广播）

### 7.2 最佳实践

**批量操作**：
- 一次性唤醒多台工作站，避免循环调用API
- 使用批量唤醒接口，减少网络往返

**错误处理**：
- 检查返回结果中的失败列表
- 对失败的工作站进行重试

**日志记录**：
- 服务器日志会记录每次魔术包发送
- 查看日志: `grep "Magic packet" logs/server.log`

---

## 八、安全考虑

### 8.1 潜在风险

- WOL包未加密
- 可被嗅探和重放
- 需要配合其他安全措施

### 8.2 安全建议

1. **网络隔离**
   - 将无盘系统部署在独立VLAN
   - 限制外部访问

2. **访问控制**
   - 使用Leader/Follower权限控制
   - 记录所有唤醒操作到日志

3. **MAC地址验证**
   - 定期核对MAC地址
   - 防止MAC地址伪造

---

## 九、总结

### 9.1 已实现功能

✅ 单个工作站唤醒
✅ 批量工作站唤醒
✅ 多种MAC地址格式支持
✅ 详细的错误报告
✅ 完整的日志记录

### 9.2 使用流程

```
1. 配置工作站BIOS启用WOL
   ↓
2. 在系统中创建工作站（配置MAC地址）
   ↓
3. 调用唤醒API
   ↓
4. 服务器发送魔术包
   ↓
5. 工作站接收并启动
```

### 9.3 快速测试

```bash
# 1. 启动服务
go run ./cmd/server/main.go

# 2. 运行测试脚本
./scripts/test_wol.sh

# 3. 查看结果
# 测试脚本会显示详细的执行过程和结果
```

---

## 十、参考资料

- [Wake-on-LAN Wiki](https://en.wikipedia.org/wiki/Wake-on-LAN)
- [Magic Packet Format](https://wiki.wireshark.org/WakeOnLAN)
- [AMD Magic Packet Technology](https://www.amd.com/system/files/TechDocs/20213.pdf)

---

**相关文档**：
- `PROJECT_STATUS.md` - 项目整体状态
- `docs/OTHER_MODULES_IMPLEMENTATION.md` - 其他模块实现
- `RUN.md` - 运行指南
