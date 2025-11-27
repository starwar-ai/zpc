#!/bin/bash

# 卷管理测试脚本
# 使用方法: ./scripts/test_volume.sh

API_BASE="http://localhost:19911/api"
SCOPE_GUID=""
BASE_VOLUME_GUID=""
DIFF_VOLUME_GUID=""
WS_GUID=""

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 1. 创建场所
test_create_scope() {
    log_info "创建测试场所..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/scope/create" \
        -H "Content-Type: application/json" \
        -d '{
            "name": "测试网吧",
            "address": "北京市朝阳区",
            "contact": "张三",
            "phone": "13800138000"
        }')

    echo $RESPONSE | jq .

    # 提取GUID
    SCOPE_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "场所GUID: ${SCOPE_GUID}"
}

# 2. 创建基础卷（模拟）
test_create_base_volume() {
    log_info "创建基础系统卷..."

    # 创建测试卷文件
    mkdir -p ./test_volumes
    dd if=/dev/zero of=./test_volumes/win10_base.vhd bs=1M count=100 2>/dev/null

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/import" \
        -H "Content-Type: application/json" \
        -d "{
            \"sourcePath\": \"$(pwd)/test_volumes/win10_base.vhd\",
            \"name\": \"Windows 10 专业版（基础）\",
            \"type1\": 1,
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    BASE_VOLUME_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "基础卷GUID: ${BASE_VOLUME_GUID}"
}

# 3. 创建差分卷
test_create_diff_volume() {
    log_info "创建差分卷（办公配置）..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"parentGuid\": \"${BASE_VOLUME_GUID}\",
            \"name\": \"办公配置（Office + WPS）\",
            \"type1\": 1,
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    DIFF_VOLUME_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "差分卷GUID: ${DIFF_VOLUME_GUID}"
}

# 4. 查询卷树形结构
test_query_volume_tree() {
    log_info "查询卷树形结构..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/query" \
        -H "Content-Type: application/json" \
        -d "{
            \"scopeGuid\": \"${SCOPE_GUID}\",
            \"type1\": 1
        }")

    echo $RESPONSE | jq .
}

# 5. 创建工作站
test_create_workstation() {
    log_info "创建工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstation/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"workstationName\": \"PC001\",
            \"mac\": \"AA:BB:CC:DD:EE:F1\",
            \"yourAddr\": \"192.168.1.100\",
            \"scopeGuid\": \"${SCOPE_GUID}\",
            \"bootKit\": {
                \"volumeGuid1\": \"${DIFF_VOLUME_GUID}\"
            },
            \"pxe\": {
                \"subnetMask\": \"255.255.255.0\",
                \"gateRouter\": \"192.168.1.1\",
                \"dns0\": \"8.8.8.8\",
                \"dns1\": \"8.8.4.4\"
            },
            \"cacheConfig\": {
                \"cacheEnable\": 1,
                \"cacheSize\": 2048
            },
            \"resConfig\": {
                \"width\": 1920,
                \"height\": 1080,
                \"refresh\": 60
            }
        }")

    echo $RESPONSE | jq .

    WS_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "工作站GUID: ${WS_GUID}"
}

# 6. 测试超级模式
test_super_mode() {
    log_info "开启超级模式..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/startSuper" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    log_warn "超级模式已开启，模拟管理员修改系统..."
    sleep 2

    log_info "关闭超级模式并合并..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/stopSuper" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .
}

# 7. 测试卷挂载
test_mount_volume() {
    log_info "挂载基础卷..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/mount" \
        -H "Content-Type: application/json" \
        -d "{
            \"guid\": \"${BASE_VOLUME_GUID}\",
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    sleep 1

    log_info "卸载基础卷..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/unmount" \
        -H "Content-Type: application/json" \
        -d "{
            \"guid\": \"${BASE_VOLUME_GUID}\",
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .
}

# 8. 测试卷导出
test_export_volume() {
    log_info "导出基础卷..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/volume/export" \
        -H "Content-Type: application/json" \
        -d "{
            \"guid\": \"${BASE_VOLUME_GUID}\",
            \"targetPath\": \"$(pwd)/test_volumes/exported.vhd\",
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .
}

# 9. 健康检查
test_health_check() {
    log_info "检查服务状态..."

    RESPONSE=$(curl -s -X GET "http://localhost:19911/health")
    echo $RESPONSE | jq .
}

# 主测试流程
main() {
    echo "======================================"
    echo "  DL-Kit-V2 卷管理功能测试"
    echo "======================================"
    echo ""

    # 检查jq是否安装
    if ! command -v jq &> /dev/null; then
        log_error "需要安装 jq 工具: brew install jq 或 apt-get install jq"
        exit 1
    fi

    # 检查服务是否运行
    test_health_check

    if [ $? -ne 0 ]; then
        log_error "服务未运行，请先启动: go run ./cmd/server/main.go"
        exit 1
    fi

    echo ""
    log_info "开始测试..."
    echo ""

    # 按顺序执行测试
    test_create_scope
    echo ""

    test_create_base_volume
    echo ""

    test_create_diff_volume
    echo ""

    test_query_volume_tree
    echo ""

    test_create_workstation
    echo ""

    test_super_mode
    echo ""

    test_mount_volume
    echo ""

    test_export_volume
    echo ""

    echo "======================================"
    log_info "测试完成！"
    echo "======================================"
    echo ""
    echo "创建的资源："
    echo "  场所GUID: ${SCOPE_GUID}"
    echo "  基础卷GUID: ${BASE_VOLUME_GUID}"
    echo "  差分卷GUID: ${DIFF_VOLUME_GUID}"
    echo "  工作站GUID: ${WS_GUID}"
    echo ""
    echo "清理测试文件: rm -rf ./test_volumes"
}

# 运行测试
main
