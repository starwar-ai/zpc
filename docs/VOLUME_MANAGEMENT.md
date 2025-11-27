# 卷管理实现指南

## 一、卷管理核心概念

### 1.1 卷的类型

| 类型值 | 名称 | 说明 | 用途 |
|--------|------|------|------|
| 1 | 系统盘 | 操作系统镜像 | Windows、Linux等系统镜像 |
| 2 | 游戏盘 | 游戏资源存储 | 大型游戏、应用程序 |
| 3 | 虚拟盘 | 虚拟磁盘 | 用户数据、临时文件 |

**虚拟盘详细说明**：

虚拟盘是无盘系统中用于存储用户个人数据和临时文件的独立存储空间。与系统盘和游戏盘不同，虚拟盘具有以下特点：

- **独立性**：每个工作站通常拥有独立的虚拟盘，不共享数据
- **持久化**：用户数据在重启后仍然保留（除非配置为临时盘）
- **灵活性**：可根据需求配置不同大小的虚拟盘
- **用途广泛**：可用于存储文档、下载文件、用户配置、临时文件等

**典型使用场景**：
- 存储用户个人文档（Word、Excel、PPT等）
- 保存下载的文件和软件
- 浏览器缓存和配置文件
- 应用程序的用户数据
- 临时文件和系统缓存

### 1.2 卷的工作状态

| 状态值 | 名称 | 说明 | 可执行操作 |
|--------|------|------|-----------|
| 0 | 正常 | 可正常使用 | 创建差分、挂载、删除 |
| 1 | 挂载 | 已挂载到服务器 | 卸载、修改 |
| 2 | 合并 | 正在执行合并操作 | 无（等待完成） |
| 3 | 超管 | 超级管理员模式 | 修改、关闭超级模式 |
| 4 | 异常 | 卷异常 | 修复、删除 |

### 1.3 差分卷机制

差分卷（Copy-on-Write）是无盘系统的核心技术：

```
基础镜像 (Base Image - 只读)
├── 差分层1 (网吧A的配置)
│   ├── 还原点1 (2024-01-01)
│   └── 还原点2 (2024-01-15)
├── 差分层2 (网吧B的配置)
│   └── 还原点1 (2024-01-05)
└── 差分层3 (超级模式临时层)
```

**优势**：
- 节省存储空间（多个工作站共享基础镜像）
- 快速部署（只需复制差分层）
- 灵活配置（不同分组使用不同差分层）
- 安全回滚（可恢复到任意还原点）

## 二、卷管理架构

### 2.1 目录结构

```
/volumes/                           # 卷存储根目录
├── {scope_guid1}/                  # 场所1
│   ├── system/                     # 系统盘
│   │   ├── {volume_guid1}.vhd     # 基础镜像
│   │   ├── {volume_guid2}.vhd     # 差分层1
│   │   ├── {volume_guid2}.meta    # 差分层元数据
│   │   └── {volume_guid3}.vhd     # 差分层2
│   ├── game/                       # 游戏盘
│   │   └── {volume_guid4}.vhd
│   └── virtual/                    # 虚拟盘
│       └── {volume_guid5}.vhd
└── {scope_guid2}/                  # 场所2
    └── system/
        └── ...
```

### 2.2 服务层架构

```go
VolumeService
├── CreateVolume()          // 创建卷
├── CreateDiffVolume()      // 创建差分卷
├── MergeVolume()           // 合并差分卷
├── MountVolume()           // 挂载卷
├── UnmountVolume()         // 卸载卷
├── ImportVolume()          // 导入卷
├── ExportVolume()          // 导出卷
└── CreateSuperDiffLayer()  // 创建超级模式差分层
```

## 三、核心功能实现

### 3.1 创建基础卷

**流程**：
1. 上传镜像文件（Windows ISO、VHD等）
2. 生成GUID
3. 保存到对应目录
4. 记录到数据库

**API示例**：
```bash
curl -X POST http://localhost:19911/api/volume/import \
  -H "Content-Type: application/json" \
  -d '{
    "sourcePath": "/path/to/windows10.vhd",
    "name": "Windows 10 专业版",
    "type1": 1,
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

### 3.2 创建差分卷

**流程**：
1. 选择父卷（基础镜像）
2. 创建差分卷元数据文件
3. 创建空的差分数据文件
4. 记录父子关系

**实现原理**：
```json
// {volume_guid}.meta
{
  "parent": "{PARENT-GUID}",
  "parent_path": "/volumes/scope/system/base.vhd",
  "created_at": "2024-01-01T00:00:00Z",
  "type": "diff",
  "blocks": {
    "modified": [],  // 修改的块索引
    "size": 4096     // 块大小（字节）
  }
}
```

**API示例**：
```bash
curl -X POST http://localhost:19911/api/volume/create \
  -H "Content-Type: application/json" \
  -d '{
    "parentGuid": "{BASE-VOLUME-GUID}",
    "name": "默认配置",
    "type1": 1,
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

### 3.3 合并差分卷

**流程**：
1. 检查差分卷是否正在使用
2. 更新卷状态为"合并中"
3. 后台执行合并操作：
   - 读取差分卷的修改块
   - 将修改写入父卷对应位置
   - 更新父卷元数据
4. 删除差分卷文件
5. 更新数据库记录

**合并算法**（块级）：
```go
func mergeDiffToParent(diffVolume, parentVolume) {
    // 1. 读取差分卷元数据
    meta := readMetadata(diffVolume + ".meta")

    // 2. 打开父卷文件
    parentFile := openFile(parentVolume)

    // 3. 遍历所有修改的块
    for blockIndex := range meta.ModifiedBlocks {
        // 读取差分块数据
        blockData := readBlock(diffVolume, blockIndex)

        // 写入父卷对应位置
        offset := blockIndex * meta.BlockSize
        writeAt(parentFile, offset, blockData)
    }

    // 4. 同步文件系统
    parentFile.Sync()

    // 5. 删除差分卷
    delete(diffVolume)
    delete(diffVolume + ".meta")
}
```

**API示例**：
```bash
curl -X POST http://localhost:19911/api/volume/merge \
  -H "Content-Type: application/json" \
  -d '{
    "guid": "{DIFF-VOLUME-GUID}",
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

### 3.4 超级模式

超级模式允许管理员修改基础镜像，所有使用该镜像的工作站都会生效。

**流程**：

#### 开启超级模式
1. 选择要修改的工作站
2. 为其系统卷创建临时差分层（work_status=3）
3. 工作站启动时使用该差分层
4. 管理员在工作站上进行修改（安装软件、配置等）

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/startSuper \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WS-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

#### 关闭超级模式
1. 关闭工作站
2. 合并临时差分层到基础卷
3. 更新工作站状态
4. 所有使用该基础卷的工作站重启后生效

```bash
curl -X POST http://localhost:19911/api/workstationCtrl/stopSuper \
  -H "Content-Type: application/json" \
  -d '{
    "guids": ["{WS-GUID}"],
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

**重要提示**：
- ⚠️ 关闭超级模式前确保其他工作站已关闭
- ⚠️ 合并操作不可逆，建议先创建备份
- ⚠️ 大型修改可能需要较长合并时间

### 3.5 挂载/卸载

**用途**：将卷挂载到服务器文件系统，方便管理员直接修改。

**Linux环境**：
```bash
# 挂载
mount -o loop /volumes/scope/system/volume.vhd /mnt/dlkit/volume

# 卸载
umount /mnt/dlkit/volume
```

**Windows环境**：
```powershell
# 挂载
Mount-DiskImage -ImagePath "C:\volumes\scope\system\volume.vhd"

# 卸载
Dismount-DiskImage -ImagePath "C:\volumes\scope\system\volume.vhd"
```

**API示例**：
```bash
# 挂载
curl -X POST http://localhost:19911/api/volume/mount \
  -H "Content-Type: application/json" \
  -d '{
    "guid": "{VOLUME-GUID}",
    "scopeGuid": "{SCOPE-GUID}"
  }'

# 卸载
curl -X POST http://localhost:19911/api/volume/unmount \
  -H "Content-Type: application/json" \
  -d '{
    "guid": "{VOLUME-GUID}",
    "scopeGuid": "{SCOPE-GUID}"
  }'
```

### 3.6 虚拟盘管理

虚拟盘用于存储用户个人数据和临时文件，与系统盘和游戏盘配合使用。

#### 创建虚拟盘

**流程**：
1. 确定虚拟盘大小（根据用户需求）
2. 创建虚拟盘文件
3. 格式化虚拟盘（可选）
4. 关联到工作站

**API示例**：
```bash
# 创建虚拟盘
curl -X POST http://localhost:19911/api/volume/create \
  -H "Content-Type: application/json" \
  -d '{
    "name": "用户数据盘",
    "type1": 3,
    "scopeGuid": "{SCOPE-GUID}",
    "size1": 10737418240
  }'
```

**响应**：
```json
{
  "state": "success",
  "data": {
    "guid": "{VIRTUAL-VOLUME-GUID}",
    "name": "用户数据盘",
    "type1": 3,
    "size1": 10737418240,
    "path1": "/volumes/{SCOPE-GUID}/virtual/{GUID}.vhd"
  }
}
```

#### 虚拟盘与工作站的关联

虚拟盘可以通过工作站的`BootKit`配置进行关联：

```json
{
  "bootKit": {
    "volumeGuid1": "{SYSTEM-VOLUME-GUID}",
    "infoGuid": "{VIRTUAL-VOLUME-GUID}",
    "dataGuid": "{VIRTUAL-VOLUME-GUID}"
  }
}
```

**说明**：
- `volumeGuid1`：系统盘GUID（必需）
- `infoGuid`：信息盘GUID（可选，通常为虚拟盘）
- `dataGuid`：数据盘GUID（可选，通常为虚拟盘）

#### 虚拟盘的使用模式

**模式1：独立虚拟盘**
- 每个工作站拥有独立的虚拟盘
- 数据互不干扰
- 适合需要数据隔离的场景

**模式2：共享虚拟盘**
- 多个工作站共享同一个虚拟盘
- 适合需要数据共享的场景
- 需要注意并发访问控制

**模式3：临时虚拟盘**
- 工作站重启后自动清空
- 适合临时文件存储
- 节省存储空间

#### 虚拟盘与系统盘的配合

```
工作站启动流程：
1. 从系统盘启动（只读基础镜像 + 差分层）
2. 挂载虚拟盘（读写用户数据）
3. 挂载游戏盘（只读游戏资源）
4. 用户可以在虚拟盘上保存个人数据
```

**优势**：
- 系统盘保持干净，不受用户数据影响
- 用户数据独立存储，便于管理
- 系统还原不影响用户数据（如果配置为持久化）

## 四、最佳实践

### 4.1 卷的组织策略

**按用途分类**：
```
系统盘分类:
├── Windows 10 专业版 (基础)
│   ├── 办公配置 (Office + WPS)
│   ├── 游戏配置 (DirectX + 常用游戏)
│   └── 开发配置 (VS Code + Git)
├── Windows 11 专业版 (基础)
└── Ubuntu 22.04 (基础)
```

### 4.2 差分层管理

**定期合并**：
- 差分层过大会影响性能
- 建议差分层大小不超过基础卷的30%
- 定期合并到基础卷

**还原点策略**：
```
基础镜像 (2024-01-01)
├── 配置层 (2024-01-15 - 安装Office)
│   ├── 还原点1 (2024-02-01 - 安装游戏)
│   └── 还原点2 (2024-03-01 - 系统更新)
└── 当前差分层
```

### 4.3 性能优化

**使用SSD存储**：
- 基础镜像放在SSD上
- 差分层可放在HDD上

**缓存策略**：
- 热点数据缓存到内存
- 使用L2缓存加速访问

**块大小选择**：
- 小块（4KB）：节省空间，但元数据多
- 大块（1MB）：性能好，但浪费空间
- 推荐：64KB-256KB

### 4.4 虚拟盘管理策略

#### 容量规划

**根据用户需求规划虚拟盘大小**：

| 用户类型 | 推荐大小 | 说明 |
|---------|---------|------|
| 普通用户 | 10-20GB | 文档、图片、基本应用数据 |
| 游戏用户 | 20-50GB | 游戏存档、截图、录屏 |
| 专业用户 | 50-100GB | 大型项目文件、视频编辑 |
| 临时用户 | 5-10GB | 临时文件，重启清空 |

**容量管理建议**：
- 设置虚拟盘使用率告警（如80%）
- 定期清理无用文件
- 提供用户自助清理工具
- 考虑使用动态扩容

#### 数据持久化策略

**持久化模式**：
- **完全持久化**：用户数据永久保存，适合个人工作站
- **部分持久化**：仅保存重要目录（如Documents、Desktop），其他目录重启清空
- **临时模式**：所有数据重启后清空，适合公共工作站

**实现方式**：
```bash
# 配置虚拟盘持久化策略
# 在系统启动脚本中设置哪些目录需要持久化
PERSISTENT_DIRS="/home/user/Documents /home/user/Desktop"
TEMP_DIRS="/home/user/Temp /home/user/Downloads"
```

#### 性能优化

**存储位置选择**：
- 虚拟盘可放在HDD上（成本低）
- 热点数据可缓存到SSD
- 使用L2缓存加速访问

**IO优化**：
- 虚拟盘通常IO密集（用户频繁读写）
- 建议使用SSD或高速HDD
- 避免与系统盘、游戏盘竞争IO资源

#### 备份与恢复

**备份策略**：
- 重要虚拟盘定期备份
- 使用增量备份节省空间
- 备份频率根据数据重要性决定

**恢复流程**：
1. 识别需要恢复的虚拟盘
2. 从备份恢复虚拟盘文件
3. 重新关联到工作站
4. 验证数据完整性

#### 虚拟盘组织示例

```
虚拟盘分类:
├── 个人数据盘 (20GB, 持久化)
│   ├── Documents/
│   ├── Desktop/
│   └── Pictures/
├── 临时数据盘 (10GB, 临时)
│   ├── Temp/
│   └── Downloads/
└── 共享数据盘 (50GB, 多用户共享)
    └── Shared/
```

## 五、故障处理

### 5.1 卷损坏

**症状**：工作站无法启动、文件损坏

**处理**：
1. 检查卷文件完整性
2. 从备份恢复
3. 重新创建差分层

### 5.2 合并失败

**症状**：合并过程中断、卷状态异常

**处理**：
1. 检查磁盘空间
2. 检查文件权限
3. 手动回滚到合并前状态
4. 重新执行合并

### 5.3 空间不足

**症状**：创建卷失败、差分层无法写入

**处理**：
1. 清理无用卷
2. 合并差分层
3. 扩展存储空间

### 5.4 虚拟盘数据丢失

**症状**：用户数据无法访问、虚拟盘文件损坏

**处理**：
1. 检查虚拟盘文件完整性
2. 从备份恢复虚拟盘
3. 检查虚拟盘挂载状态
4. 验证文件系统完整性

**预防措施**：
- 定期备份重要虚拟盘
- 监控虚拟盘健康状态
- 设置自动备份任务
- 提供用户数据导出功能

## 六、进阶功能

### 6.1 智能合并

根据使用情况自动选择合并策略：
- 低峰期自动合并
- 按差分层大小阈值触发
- 按修改块数量触发

### 6.2 快照功能

创建卷的快照用于快速恢复：
```
基础卷
├── 快照1 (2024-01-01)
├── 快照2 (2024-02-01)
└── 当前状态
```

### 6.3 跨服务器同步

在Leader/Follower架构中同步卷：
- 增量同步（只传输修改块）
- 压缩传输
- 断点续传

## 七、配置示例

### 7.1 环境变量

```bash
# .env
VOLUME_PATH=/data/volumes          # 卷存储路径
VOLUME_BLOCK_SIZE=65536            # 块大小(64KB)
VOLUME_MERGE_THREADS=4             # 合并线程数
VOLUME_CACHE_SIZE=1024             # 缓存大小(MB)
```

### 7.2 完整工作流示例

```bash
# 1. 导入基础镜像
curl -X POST http://localhost:19911/api/volume/import \
  -d '{"sourcePath": "/iso/win10.vhd", "name": "Win10基础", "type1": 1, "scopeGuid": "{SCOPE}"}'

# 响应: {"state":"success","data":{"guid":"{BASE-GUID}",...}}

# 2. 创建配置差分层
curl -X POST http://localhost:19911/api/volume/create \
  -d '{"parentGuid": "{BASE-GUID}", "name": "办公配置", "type1": 1, "scopeGuid": "{SCOPE}"}'

# 响应: {"state":"success","data":{"guid":"{DIFF-GUID}",...}}

# 3. 创建工作站并使用差分层
curl -X POST http://localhost:19911/api/workstation/create \
  -d '{"workstationName": "PC001", "mac": "AA:BB:CC:DD:EE:FF", "scopeGuid": "{SCOPE}", \
       "bootKit": {"volumeGuid1": "{DIFF-GUID}"}}'

# 4. 开启超级模式修改配置
curl -X POST http://localhost:19911/api/workstationCtrl/startSuper \
  -d '{"guids": ["{WS-GUID}"], "scopeGuid": "{SCOPE}"}'

# 5. (管理员在工作站上安装软件、配置系统)

# 6. 关闭超级模式并合并
curl -X POST http://localhost:19911/api/workstationCtrl/stopSuper \
  -d '{"guids": ["{WS-GUID}"], "scopeGuid": "{SCOPE}"}'

# 7. 查询卷树形结构
curl -X POST http://localhost:19911/api/volume/query \
  -d '{"scopeGuid": "{SCOPE}", "type1": 1}'

# 8. 创建虚拟盘
curl -X POST http://localhost:19911/api/volume/create \
  -d '{"name": "用户数据盘", "type1": 3, "scopeGuid": "{SCOPE}", "size1": 21474836480}'

# 响应: {"state":"success","data":{"guid":"{VIRTUAL-GUID}",...}}

# 9. 将虚拟盘关联到工作站
curl -X POST http://localhost:19911/api/workstation/update \
  -d '{
    "guid": "{WS-GUID}",
    "scopeGuid": "{SCOPE}",
    "bootKit": {
      "volumeGuid1": "{SYSTEM-GUID}",
      "infoGuid": "{VIRTUAL-GUID}",
      "dataGuid": "{VIRTUAL-GUID}"
    }
  }'
```

## 八、参考资料

- [VHD格式规范](https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-vhd/)
- [QCOW2格式](https://github.com/qemu/qemu/blob/master/docs/interop/qcow2.txt)
- [Copy-on-Write原理](https://en.wikipedia.org/wiki/Copy-on-write)
