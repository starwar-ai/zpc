# DL-Kit-V2 运行指南

## 前置要求

- Go 1.18+ ([下载地址](https://golang.org/dl/))
- SQLite3 (默认) 或 MySQL (可选)

## 安装依赖

```bash
go mod download
```

## 配置

### 环境变量配置 (可选)

创建 `.env` 文件或设置环境变量:

```bash
# 数据库配置
DB_TYPE=sqlite           # sqlite 或 mysql
DB_FILE=./dlkit.db       # SQLite文件路径
DB_HOST=localhost        # MySQL主机
DB_PORT=3306             # MySQL端口
DB_USER=root             # MySQL用户名
DB_PASSWORD=             # MySQL密码
DB_NAME=dlkit_v2         # MySQL数据库名

# 服务器配置
SERVER_HOST=0.0.0.0      # 监听地址
SERVER_PORT=19911        # 监听端口

# 集群配置
CLUSTER_ROLE=leader      # leader 或 follower
LEADER_ADDR=             # Follower节点需配置Leader地址
SYNC_PORT=7778           # 数据同步端口
```

### 默认配置

如果不设置环境变量,系统将使用以下默认配置:

- 数据库: SQLite (`./dlkit.db`)
- 服务器: `0.0.0.0:19911`
- 角色: Leader

## 编译

```bash
go build -o dlkit-v2 ./cmd/server
```

## 运行

### 方式1: 直接运行 (开发模式)

```bash
go run ./cmd/server/main.go
```

### 方式2: 编译后运行

```bash
./dlkit-v2
```

### 方式3: 以Follower角色运行

```bash
CLUSTER_ROLE=follower LEADER_ADDR=http://192.168.20.200:19911 go run ./cmd/server/main.go
```

## 验证运行

### 健康检查

```bash
curl http://localhost:19911/health
```

预期响应:
```json
{
  "status": "ok",
  "role": "leader"
}
```

### 创建场所

```bash
curl -X POST http://localhost:19911/api/scope/create \
  -H "Content-Type: application/json" \
  -d '{
    "name": "总部机房",
    "address": "北京市朝阳区",
    "contact": "张三",
    "phone": "13800138000"
  }'
```

### 查询场所

```bash
curl -X POST http://localhost:19911/api/scope/query \
  -H "Content-Type: application/json" \
  -d '{}'
```

### 创建工作站

```bash
curl -X POST http://localhost:19911/api/workstation/create \
  -H "Content-Type: application/json" \
  -d '{
    "workstationName": "PC001",
    "mac": "AA:BB:CC:DD:EE:FF",
    "yourAddr": "192.168.1.100",
    "scopeGuid": "{场所GUID}",
    "pxe": {
      "subnetMask": "255.255.255.0",
      "gateRouter": "192.168.1.1",
      "dns0": "8.8.8.8",
      "dns1": "8.8.4.4"
    },
    "cacheConfig": {
      "cacheEnable": 1,
      "cacheSize": 2048
    },
    "resConfig": {
      "width": 1920,
      "height": 1080,
      "refresh": 60
    }
  }'
```

## 目录结构

```
dlkit-v2/
├── cmd/
│   └── server/
│       └── main.go              # 主入口
├── internal/
│   ├── models/                  # 数据模型
│   │   ├── scope.go
│   │   ├── group.go
│   │   ├── volume.go
│   │   ├── workstation.go
│   │   └── pnp.go
│   ├── handlers/                # API处理器
│   │   ├── routes.go
│   │   ├── scope.go
│   │   ├── workstation.go
│   │   ├── workstation_ctrl.go
│   │   ├── volume.go
│   │   ├── hardware.go
│   │   └── pnp.go
│   ├── middleware/              # 中间件
│   │   ├── cors.go
│   │   ├── leader_check.go
│   │   ├── recover.go
│   │   └── operation_record.go
│   └── database/                # 数据库连接
│       └── database.go
├── pkg/
│   └── common/                  # 公共工具
│       ├── response.go
│       └── utils.go
├── config/
│   └── config.go                # 配置管理
├── go.mod
├── go.sum
├── README.md                    # 项目设计文档
└── RUN.md                       # 本文件
```

## API文档

详细的API文档请参考 `README.md` 中的"附录:API端点汇总"章节。

主要API端点:

- 场所管理: `/api/scope/*`
- 工作站管理: `/api/workstation/*`
- 工作站控制: `/api/workstationCtrl/*`
- 卷管理: `/api/volume/*`
- 硬件管理: `/api/hardware/*`
- PNP管理: `/api/pnp/*`

## 常见问题

### 1. 端口被占用

如果19911端口被占用,可以通过环境变量修改:

```bash
SERVER_PORT=19912 go run ./cmd/server/main.go
```

### 2. 数据库连接失败

检查数据库配置和权限,确保:
- SQLite: 文件路径可写
- MySQL: 数据库已创建,用户有权限

### 3. Follower节点无法写入

这是正常的。Follower节点只有只读权限,所有写操作需要在Leader节点执行。

## 开发建议

### 启用调试日志

修改 `config/config.go` 中的 `Mode` 为 `"debug"`:

```go
Server: ServerConfig{
    Mode: "debug",
}
```

### 热重载

推荐使用 [air](https://github.com/cosmtrek/air) 实现热重载:

```bash
go install github.com/cosmtrek/air@latest
air
```

## 下一步

- 实现前端管理界面 (第三阶段)
- 完善Leader/Follower同步机制 (第五阶段)
- 实现PXE启动服务 (集成DHCP/TFTP)
- 实现超级模式的差分卷管理
- 添加单元测试和集成测试

## 技术支持

如有问题,请参考:
- 项目设计文档: `README.md`
- API文档: `无盘api文档.html`
