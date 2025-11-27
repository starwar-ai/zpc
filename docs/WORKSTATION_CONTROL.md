# Workstation Control 实现指南

## 一、功能概述

Workstation Control（工作站控制）模块负责远程管理工作站的电源状态和运行状态，是无盘系统集中管理的核心功能。

### 1.1 核心功能

```
┌─────────────────────────────────────────┐
│    Workstation Control Module           │
├─────────────────────────────────────────┤
│                                         │
│  1. 关机控制 (Shutdown)                  │
│     - 远程关机命令                       │
│     - 在线状态检查                       │
│     - 延迟关机支持                       │
│                                         │
│  2. 重启控制 (Restart)                   │
│     - 远程重启命令                       │
│     - 在线验证                          │
│     - 批量重启支持                       │
│                                         │
│  3. 状态管理                             │
│     - 禁用/启用工作站                    │
│     - 在线状态更新                       │
│     - 批量操作                          │
│                                         │
└─────────────────────────────────────────┘
```

### 1.2 工作原理

```
┌──────────────┐                    ┌──────────────┐
│  DL-Kit-V2   │                    │  工作站       │
│   服务器     │                    │  (Client)    │
│              │                    │              │
│ 1.发送命令    │                    │              │
│ 2.HTTP POST  │─────────────────► │ 3.接收命令    │
│              │  :19912/api/ctrl  │ 4.执行操作    │
│              │                    │ 5.返回结果    │
│ 6.更新状态    │◄───────────────── │              │
│              │                    │              │
└──────────────┘                    └──────────────┘
```

---

## 二、实现架构

### 2.1 文件结构

```
internal/
├── handlers/
│   └── workstation_ctrl.go           # API处理器
└── service/
    └── workstation_control_service.go # 工作站控制服务
```

### 2.2 服务层设计

```go
type WorkstationControlService struct {
    clientPort    int           // 客户端端口 (默认19912)
    timeout       time.Duration // 请求超时时间
    retryAttempts int           // 重试次数
}

// 核心方法
Shutdown(ip string, force bool, delay int) error
Restart(ip string, force bool, delay int) error
CheckOnline(ip string) bool
ShutdownBatch(ipList []string, force bool, delay int) map[string]error
RestartBatch(ipList []string, force bool, delay int) map[string]error
```

### 2.3 命令格式

```go
type ControlCommand struct {
    Action    string                 // 操作: shutdown, restart, hibernate
    Params    map[string]interface{} // 参数
    Timestamp int64                  // 时间戳
}

type ControlResponse struct {
    Success bool   // 是否成功
    Message string // 消息
    Error   string // 错误信息
}
```

---

## 三、功能详解

### 3.1 关机控制

#### 3.1.1 工作流程

```
1. 接收关机请求
   ↓
2. 查询工作站信息
   ↓
3. 验证工作站状态
   - 是否存在
   - 是否禁用
   - 是否有IP地址
   ↓
4. 检查在线状态
   ↓
5. 发送关机命令
   - HTTP POST到工作站
   - 包含延迟参数
   - 支持重试
   ↓
6. 更新工作站状态
   - 设置为离线
   ↓
7. 返回操作结果
```

#### 3.1.2 API使用

**请求**：
```bash
curl -X POST http://localhost:19911/api/workstationCtrl/shutdown \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WORKSTATION-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**成功响应**：
```json
{
  "state": "success",
  "data": {
    "total": 1,
    "success": 1,
    "failed": 0
  },
  "message": "关机命令已发送"
}
```

**部分失败响应**：
```json
{
  "state": "success",
  "data": {
    "total": 3,
    "success": 1,
    "failed": 2,
    "errors": [
      "PC002: 工作站已被禁用",
      "PC003: 未配置IP地址"
    ],
    "offline": ["PC001"]
  },
  "message": "关机命令已发送，成功1个，失败2个"
}
```

#### 3.1.3 关机参数

```go
// 发送到工作站的命令
{
  "action": "shutdown",
  "params": {
    "force": false,  // 是否强制关机（不保存数据）
    "delay": 10      // 延迟时间（秒）
  },
  "timestamp": 1701234567
}
```

**参数说明**：
- `force`:
  - `false` - 正常关机，允许用户保存数据
  - `true` - 强制关机，立即关闭
- `delay`:
  - 延迟关机时间（秒）
  - 默认 10 秒，给用户保存数据的时间
  - 0 表示立即关机

### 3.2 重启控制

#### 3.2.1 工作流程

```
1. 接收重启请求
   ↓
2. 查询工作站信息
   ↓
3. 验证工作站状态
   ↓
4. 检查在线状态（必须在线）
   ↓
5. 发送重启命令
   ↓
6. 返回操作结果
   （不更新状态，工作站会自动重新上线）
```

#### 3.2.2 API使用

**请求**：
```bash
curl -X POST http://localhost:19911/api/workstationCtrl/restart \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WORKSTATION-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**响应**：
```json
{
  "state": "success",
  "data": {
    "total": 2,
    "success": 1,
    "failed": 1,
    "errors": [
      "PC002: 工作站离线，无法重启"
    ],
    "offline": ["PC002"]
  },
  "message": "重启命令已发送，成功1个，失败1个"
}
```

#### 3.2.3 重启参数

```go
{
  "action": "restart",
  "params": {
    "force": false,  // 是否强制重启
    "delay": 10      // 延迟时间（秒）
  },
  "timestamp": 1701234567
}
```

### 3.3 在线检查

#### 3.3.1 检查机制

```go
func CheckOnline(ip string) bool {
    // 发送健康检查请求
    url := fmt.Sprintf("http://%s:19912/health", ip)

    // 超时3秒
    client := &http.Client{
        Timeout: 3 * time.Second,
    }

    // 返回结果
    resp, err := client.Get(url)
    return err == nil && resp.StatusCode == 200
}
```

#### 3.3.2 在线状态更新

- **关机后**: 自动设置为离线 (`online = 0`)
- **重启时**: 不更新状态（会短暂离线后重新上线）
- **唤醒时**: 工作站启动后主动报告在线状态

### 3.4 禁用/启用工作站

#### 3.4.1 禁用工作站

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/forbid \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WORKSTATION-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**效果**：
- 设置 `forbid = 1`
- 无法执行关机/重启/唤醒操作
- 无法分配系统卷
- 用于维护或故障隔离

#### 3.4.2 启用工作站

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/allow \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WORKSTATION-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**效果**：
- 设置 `forbid = 0`
- 恢复所有正常功能

---

## 四、客户端Agent实现

### 4.1 客户端架构

工作站需要运行一个客户端Agent来接收和执行命令。

```
┌─────────────────────────────────┐
│  Workstation Client Agent       │
├─────────────────────────────────┤
│                                 │
│  1. HTTP Server (端口19912)     │
│     - /api/control              │
│     - /health                   │
│                                 │
│  2. 命令处理器                   │
│     - shutdown 处理              │
│     - restart 处理               │
│     - hibernate 处理             │
│                                 │
│  3. 系统接口                     │
│     - Windows: shutdown.exe     │
│     - Linux: systemctl          │
│                                 │
└─────────────────────────────────┘
```

### 4.2 客户端示例代码（Go）

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os/exec"
    "time"
)

type ControlCommand struct {
    Action    string                 `json:"action"`
    Params    map[string]interface{} `json:"params"`
    Timestamp int64                  `json:"timestamp"`
}

type ControlResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Error   string `json:"error"`
}

func handleControl(w http.ResponseWriter, r *http.Request) {
    var cmd ControlCommand
    if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
        respondError(w, "Invalid request")
        return
    }

    switch cmd.Action {
    case "shutdown":
        go executeShutdown(cmd.Params)
        respondSuccess(w, "Shutdown command received")
    case "restart":
        go executeRestart(cmd.Params)
        respondSuccess(w, "Restart command received")
    case "hibernate":
        go executeHibernate()
        respondSuccess(w, "Hibernate command received")
    default:
        respondError(w, "Unknown action")
    }
}

func executeShutdown(params map[string]interface{}) {
    delay := int(params["delay"].(float64))
    force := params["force"].(bool)

    // 延迟执行
    time.Sleep(time.Duration(delay) * time.Second)

    // Windows
    if force {
        exec.Command("shutdown", "/s", "/f", "/t", "0").Run()
    } else {
        exec.Command("shutdown", "/s", "/t", "0").Run()
    }

    // Linux
    // exec.Command("shutdown", "-h", "now").Run()
}

func executeRestart(params map[string]interface{}) {
    delay := int(params["delay"].(float64))
    time.Sleep(time.Duration(delay) * time.Second)

    // Windows
    exec.Command("shutdown", "/r", "/t", "0").Run()

    // Linux
    // exec.Command("reboot").Run()
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
    http.HandleFunc("/api/control", handleControl)
    http.HandleFunc("/health", handleHealth)

    log.Println("Client agent started on :19912")
    log.Fatal(http.ListenAndServe(":19912", nil))
}
```

### 4.3 客户端部署

#### Windows部署

```batch
REM 1. 编译客户端
go build -o dlkit-client.exe

REM 2. 安装为Windows服务
sc create DLKitClient binPath= "C:\dlkit\dlkit-client.exe"
sc config DLKitClient start= auto

REM 3. 启动服务
net start DLKitClient
```

#### Linux部署

```bash
# 1. 编译客户端
go build -o dlkit-client

# 2. 创建systemd服务
cat > /etc/systemd/system/dlkit-client.service <<EOF
[Unit]
Description=DL-Kit Client Agent
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/dlkit-client
Restart=on-failure

[Install]
WantedBy=multi-user.target
EOF

# 3. 启动服务
systemctl enable dlkit-client
systemctl start dlkit-client
```

---

## 五、安全考虑

### 5.1 访问控制

**问题**: 任何人都可以发送关机命令？

**解决方案**：

1. **客户端认证**：
```go
// 客户端验证服务器身份
func handleControl(w http.ResponseWriter, r *http.Request) {
    // 检查请求来源IP
    if !isAuthorizedServer(r.RemoteAddr) {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // 检查令牌
    token := r.Header.Get("X-Auth-Token")
    if !validateToken(token) {
        http.Error(w, "Invalid token", http.StatusForbidden)
        return
    }

    // 处理命令...
}
```

2. **命令签名**：
```go
type ControlCommand struct {
    Action    string
    Params    map[string]interface{}
    Timestamp int64
    Signature string  // HMAC签名
}

func validateSignature(cmd ControlCommand, secret string) bool {
    // 验证HMAC签名
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write([]byte(cmd.Action + fmt.Sprint(cmd.Timestamp)))
    expectedMAC := hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(cmd.Signature), []byte(expectedMAC))
}
```

### 5.2 网络安全

**推荐配置**：

1. **VLAN隔离**：
   - 将无盘系统部署在独立VLAN
   - 限制外部访问19912端口

2. **防火墙规则**：
```bash
# 只允许服务器IP访问
iptables -A INPUT -p tcp --dport 19912 -s 192.168.1.100 -j ACCEPT
iptables -A INPUT -p tcp --dport 19912 -j DROP
```

3. **HTTPS加密**：
```go
// 使用TLS加密通信
http.ListenAndServeTLS(":19912", "cert.pem", "key.pem", nil)
```

### 5.3 操作日志

记录所有控制操作：

```go
func logControlOperation(action, ip, user string) {
    log.Printf("[CONTROL] Action=%s IP=%s User=%s Time=%s",
        action, ip, user, time.Now().Format(time.RFC3339))
}
```

---

## 六、故障排查

### 6.1 常见问题

#### 问题1: 关机/重启命令无响应

**可能原因**：
1. 工作站客户端未运行
2. 网络不通
3. 防火墙阻止
4. 客户端端口错误

**排查步骤**：
```bash
# 1. 检查工作站是否在线
ping 192.168.1.100

# 2. 检查客户端端口
curl http://192.168.1.100:19912/health

# 3. 检查防火墙
telnet 192.168.1.100 19912

# 4. 查看服务器日志
grep "发送.*命令" logs/server.log
```

#### 问题2: 提示"工作站离线"

**原因**: 工作站未运行客户端或网络中断

**解决**：
```bash
# 1. 登录工作站检查客户端状态
# Windows
sc query DLKitClient

# Linux
systemctl status dlkit-client

# 2. 重启客户端
# Windows
net stop DLKitClient
net start DLKitClient

# Linux
systemctl restart dlkit-client
```

#### 问题3: 批量操作部分失败

**原因**: 不同工作站状态不一致

**处理**：
- 检查失败列表中的错误信息
- 针对不同错误分别处理
- 对离线工作站使用Wake-on-LAN唤醒后再重试

### 6.2 调试模式

启用详细日志：

```go
// 服务端
wsCtrlService.SetTimeout(30 * time.Second)  // 增加超时
wsCtrlService.SetRetryAttempts(5)           // 增加重试

// 客户端
log.SetFlags(log.LstdFlags | log.Lshortfile)
log.Println("Received command:", cmd.Action)
```

---

## 七、最佳实践

### 7.1 批量操作策略

**场景1**: 网吧营业结束，批量关机

```bash
# 1. 查询所有在线工作站
ONLINE_WS=$(curl -X POST http://localhost:19911/api/workstation/query \
  -d '{"scopeGuid": "{SCOPE}", "online": 1}' \
  | jq -r '.data.workstations[].guid')

# 2. 批量关机
curl -X POST http://localhost:19911/api/workstationCtrl/shutdown \
  -d "{\"guids\": $ONLINE_WS, \"scopeGuid\": \"{SCOPE}\"}"
```

**场景2**: 系统更新后批量重启

```bash
# 1. 分批重启（避免网络拥堵）
# 第一批
curl -X POST http://localhost:19911/api/workstationCtrl/restart \
  -d '{"guids": ["guid1", "guid2", "guid3"], "scopeGuid": "{SCOPE}"}'

# 等待5分钟
sleep 300

# 第二批
curl -X POST http://localhost:19911/api/workstationCtrl/restart \
  -d '{"guids": ["guid4", "guid5", "guid6"], "scopeGuid": "{SCOPE}"}'
```

### 7.2 定时任务

使用cron实现自动化管理：

```bash
# 每天凌晨2点自动关机
0 2 * * * curl -X POST http://localhost:19911/api/workstationCtrl/shutdown \
  -d '{"guids": [...], "scopeGuid": "{SCOPE}"}'

# 每天早上8点自动唤醒
0 8 * * * curl -X POST http://localhost:19911/api/workstationCtrl/awake \
  -d '{"guids": [...], "scopeGuid": "{SCOPE}"}'
```

### 7.3 错误处理

```bash
# 处理关机失败的工作站
RESULT=$(curl -s -X POST http://localhost:19911/api/workstationCtrl/shutdown \
  -d '{"guids": [...], "scopeGuid": "{SCOPE}"}')

FAILED=$(echo $RESULT | jq -r '.data.failed')
if [ "$FAILED" != "0" ]; then
    # 记录失败
    echo $RESULT | jq -r '.data.errors[]' >> /var/log/shutdown_failures.log

    # 发送告警
    echo "关机失败: $FAILED 个工作站" | mail -s "DL-Kit Alert" admin@example.com
fi
```

---

## 八、总结

### 8.1 已实现功能

✅ 远程关机控制
✅ 远程重启控制
✅ 在线状态检查
✅ 批量操作支持
✅ 禁用/启用工作站
✅ 详细错误报告
✅ 重试机制
✅ 测试脚本

### 8.2 核心特性

- **双向通信**: 服务器发送命令，客户端返回结果
- **安全验证**: IP白名单、令牌认证、命令签名
- **状态管理**: 自动更新工作站在线状态
- **批量支持**: 高效处理大量工作站
- **错误处理**: 详细的错误信息和重试机制

### 8.3 部署要求

**服务端**：
- DL-Kit-V2 服务器
- 端口 19911 (API服务)

**客户端**：
- 工作站客户端Agent
- 端口 19912 (命令接收)
- 管理员权限（执行关机/重启）

### 8.4 快速测试

```bash
# 1. 启动服务
go run ./cmd/server/main.go

# 2. 运行测试
./scripts/test_workstation_control.sh
```

---

## 九、参考资料

### 9.1 相关文档

- `PROJECT_STATUS.md` - 项目状态
- `docs/WAKE_ON_LAN.md` - 唤醒功能
- `docs/HARDWARE_MANAGEMENT.md` - 硬件管理
- `RUN.md` - 运行指南

### 9.2 技术参考

- [Windows Shutdown Command](https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/shutdown)
- [Linux systemctl](https://www.freedesktop.org/software/systemd/man/systemctl.html)
- [HTTP Client in Go](https://pkg.go.dev/net/http)

---

**最后更新**: 2024-11-27
**版本**: 1.0
**状态**: ✅ 已完成
