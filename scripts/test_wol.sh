#!/bin/bash

# Wake-on-LAN 功能测试脚本
# 使用方法: ./scripts/test_wol.sh

API_BASE="http://localhost:19911/api"
SCOPE_GUID=""
WS_GUID=""

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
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

log_step() {
    echo -e "${BLUE}[STEP]${NC} $1"
}

# 检查jq是否安装
check_jq() {
    if ! command -v jq &> /dev/null; then
        log_error "需要安装 jq 工具"
        echo "  macOS: brew install jq"
        echo "  Ubuntu: sudo apt-get install jq"
        echo "  CentOS: sudo yum install jq"
        exit 1
    fi
}

# 检查服务是否运行
check_service() {
    log_step "检查服务状态..."
    RESPONSE=$(curl -s -X GET "http://localhost:19911/health")

    if [ $? -ne 0 ]; then
        log_error "服务未运行，请先启动: go run ./cmd/server/main.go"
        exit 1
    fi

    echo $RESPONSE | jq .
    log_info "服务运行正常"
    echo ""
}

# 创建测试场所
create_scope() {
    log_step "创建测试场所..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/scope/create" \
        -H "Content-Type: application/json" \
        -d '{
            "name": "WOL测试场所",
            "address": "测试地址",
            "contact": "测试联系人",
            "phone": "13800138000"
        }')

    echo $RESPONSE | jq .

    SCOPE_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "场所GUID: ${SCOPE_GUID}"
    echo ""
}

# 创建测试工作站
create_workstation() {
    log_step "创建测试工作站..."

    # 使用真实的MAC地址格式（可以修改为实际的MAC地址）
    TEST_MAC="AA:BB:CC:DD:EE:F1"

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstation/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"workstationName\": \"WOL测试机\",
            \"mac\": \"${TEST_MAC}\",
            \"yourAddr\": \"192.168.1.100\",
            \"scopeGuid\": \"${SCOPE_GUID}\",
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
    log_info "工作站MAC: ${TEST_MAC}"
    echo ""
}

# 测试Wake-on-LAN
test_wake_on_lan() {
    log_step "测试Wake-on-LAN唤醒..."

    log_warn "准备发送魔术包到工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/awake" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 魔术包发送成功！"

        SUCCESS=$(echo $RESPONSE | jq -r '.data.success')
        FAILED=$(echo $RESPONSE | jq -r '.data.failed')

        log_info "  成功: ${SUCCESS}个"
        log_info "  失败: ${FAILED}个"

        if [ "$FAILED" != "0" ]; then
            log_warn "失败原因:"
            echo $RESPONSE | jq -r '.data.errors[]' | while read error; do
                echo "    - $error"
            done
        fi
    else
        log_error "✗ 魔术包发送失败"
    fi

    echo ""
}

# 测试批量唤醒
test_batch_wake() {
    log_step "测试批量唤醒..."

    # 创建第二个工作站
    log_info "创建第二个测试工作站..."

    RESPONSE2=$(curl -s -X POST "${API_BASE}/workstation/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"workstationName\": \"WOL测试机2\",
            \"mac\": \"AA:BB:CC:DD:EE:F2\",
            \"yourAddr\": \"192.168.1.101\",
            \"scopeGuid\": \"${SCOPE_GUID}\",
            \"pxe\": {
                \"subnetMask\": \"255.255.255.0\",
                \"gateRouter\": \"192.168.1.1\",
                \"dns0\": \"8.8.8.8\",
                \"dns1\": \"8.8.4.4\"
            }
        }")

    WS_GUID2=$(echo $RESPONSE2 | jq -r '.data.guid')
    log_info "第二个工作站GUID: ${WS_GUID2}"
    echo ""

    # 批量唤醒
    log_warn "批量唤醒两个工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/awake" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\", \"${WS_GUID2}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    SUCCESS=$(echo $RESPONSE | jq -r '.data.success')
    log_info "✓ 批量唤醒完成，成功${SUCCESS}个工作站"
    echo ""
}

# 查看魔术包格式说明
show_magic_packet_info() {
    log_step "Wake-on-LAN 魔术包格式说明"
    echo ""
    echo "魔术包 (Magic Packet) 格式："
    echo "  ┌─────────────────────────────────────────────────┐"
    echo "  │ 6字节0xFF + 16次重复的MAC地址 = 102字节          │"
    echo "  └─────────────────────────────────────────────────┘"
    echo ""
    echo "示例（MAC地址 AA:BB:CC:DD:EE:FF）："
    echo "  FF FF FF FF FF FF"
    echo "  AA BB CC DD EE FF  (重复1)"
    echo "  AA BB CC DD EE FF  (重复2)"
    echo "  ..."
    echo "  AA BB CC DD EE FF  (重复16)"
    echo ""
    echo "广播方式："
    echo "  - 协议: UDP"
    echo "  - 端口: 9 (标准端口，部分设备使用7)"
    echo "  - 目标: 255.255.255.255 (广播地址)"
    echo ""
    log_info "魔术包会被广播到整个子网，目标主机根据MAC地址唤醒"
    echo ""
}

# 主测试流程
main() {
    echo "======================================"
    echo "  Wake-on-LAN 功能测试"
    echo "======================================"
    echo ""

    # 检查环境
    check_jq
    check_service

    # 显示魔术包信息
    show_magic_packet_info

    # 创建测试数据
    create_scope
    create_workstation

    # 测试单个唤醒
    test_wake_on_lan

    # 测试批量唤醒
    test_batch_wake

    echo "======================================"
    log_info "测试完成！"
    echo "======================================"
    echo ""
    echo "重要说明："
    echo "  1. Wake-on-LAN 需要工作站主板支持并启用WOL功能"
    echo "  2. 工作站需要通电（即使关机状态）"
    echo "  3. 服务器和工作站需要在同一局域网"
    echo "  4. 部分路由器可能阻止广播包，需要配置允许"
    echo "  5. 如果不在同一子网，需要配置定向广播"
    echo ""
    echo "创建的资源："
    echo "  场所GUID: ${SCOPE_GUID}"
    echo "  工作站GUID: ${WS_GUID}"
    echo ""
}

# 运行测试
main
