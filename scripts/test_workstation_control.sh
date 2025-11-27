#!/bin/bash

# Workstation Control 功能测试脚本
# 使用方法: ./scripts/test_workstation_control.sh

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
            "name": "工作站控制测试场所",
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

    TEST_MAC="AA:BB:CC:DD:EE:F5"
    TEST_IP="192.168.1.105"

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstation/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"workstationName\": \"控制测试机\",
            \"mac\": \"${TEST_MAC}\",
            \"yourAddr\": \"${TEST_IP}\",
            \"scopeGuid\": \"${SCOPE_GUID}\",
            \"pxe\": {
                \"subnetMask\": \"255.255.255.0\",
                \"gateRouter\": \"192.168.1.1\",
                \"dns0\": \"8.8.8.8\",
                \"dns1\": \"8.8.4.4\"
            }
        }")

    echo $RESPONSE | jq .

    WS_GUID=$(echo $RESPONSE | jq -r '.data.guid')
    log_info "工作站GUID: ${WS_GUID}"
    log_info "工作站IP: ${TEST_IP}"
    echo ""
}

# 测试关机命令
test_shutdown() {
    log_step "测试关机命令..."

    log_warn "准备发送关机命令..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/shutdown" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 关机命令发送成功！"

        TOTAL=$(echo $RESPONSE | jq -r '.data.total')
        SUCCESS=$(echo $RESPONSE | jq -r '.data.success')
        FAILED=$(echo $RESPONSE | jq -r '.data.failed')

        log_info "  总数: ${TOTAL}"
        log_info "  成功: ${SUCCESS}"
        log_info "  失败: ${FAILED}"

        if [ "$FAILED" != "0" ] && [ "$FAILED" != "null" ]; then
            log_warn "失败原因:"
            echo $RESPONSE | jq -r '.data.errors[]' 2>/dev/null | while read error; do
                echo "    - $error"
            done
        fi
    else
        log_error "✗ 关机命令发送失败"
    fi

    echo ""
}

# 测试重启命令
test_restart() {
    log_step "测试重启命令..."

    log_warn "准备发送重启命令..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/restart" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 重启命令发送成功！"

        TOTAL=$(echo $RESPONSE | jq -r '.data.total')
        SUCCESS=$(echo $RESPONSE | jq -r '.data.success')
        FAILED=$(echo $RESPONSE | jq -r '.data.failed')

        log_info "  总数: ${TOTAL}"
        log_info "  成功: ${SUCCESS}"
        log_info "  失败: ${FAILED}"

        if [ "$FAILED" != "0" ] && [ "$FAILED" != "null" ]; then
            log_warn "失败原因:"
            echo $RESPONSE | jq -r '.data.errors[]' 2>/dev/null | while read error; do
                echo "    - $error"
            done
        fi
    else
        log_error "✗ 重启命令发送失败"
    fi

    echo ""
}

# 测试禁用工作站
test_forbid() {
    log_step "测试禁用工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/forbid" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 工作站禁用成功"
    else
        log_error "✗ 工作站禁用失败"
    fi

    echo ""
}

# 测试禁用后无法关机
test_shutdown_forbidden() {
    log_step "测试禁用后无法关机（预期失败）..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/shutdown" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    # 应该失败
    FAILED=$(echo $RESPONSE | jq -r '.data.failed')
    if [ "$FAILED" != "0" ]; then
        log_info "✓ 正确拒绝了对禁用工作站的关机操作"
    else
        log_warn "✗ 应该拒绝对禁用工作站的操作"
    fi

    echo ""
}

# 测试启用工作站
test_allow() {
    log_step "测试启用工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/allow" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 工作站启用成功"
    else
        log_error "✗ 工作站启用失败"
    fi

    echo ""
}

# 测试批量操作
test_batch_control() {
    log_step "测试批量控制..."

    # 创建第二个工作站
    log_info "创建第二个测试工作站..."

    RESPONSE2=$(curl -s -X POST "${API_BASE}/workstation/create" \
        -H "Content-Type: application/json" \
        -d "{
            \"workstationName\": \"控制测试机2\",
            \"mac\": \"AA:BB:CC:DD:EE:F6\",
            \"yourAddr\": \"192.168.1.106\",
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    WS_GUID2=$(echo $RESPONSE2 | jq -r '.data.guid')
    log_info "第二个工作站GUID: ${WS_GUID2}"
    echo ""

    # 批量关机
    log_warn "批量关机两个工作站..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/workstationCtrl/shutdown" \
        -H "Content-Type: application/json" \
        -d "{
            \"guids\": [\"${WS_GUID}\", \"${WS_GUID2}\"],
            \"scopeGuid\": \"${SCOPE_GUID}\"
        }")

    echo $RESPONSE | jq .

    SUCCESS=$(echo $RESPONSE | jq -r '.data.success')
    log_info "✓ 批量关机命令已发送，目标${SUCCESS}个工作站"
    echo ""
}

# 显示工作站控制说明
show_control_info() {
    log_step "工作站控制功能说明"
    echo ""
    echo "工作站控制命令："
    echo "  ┌──────────────────────────────────────┐"
    echo "  │ 1. shutdown - 关机                    │"
    echo "  │ 2. restart  - 重启                    │"
    echo "  │ 3. forbid   - 禁用工作站              │"
    echo "  │ 4. allow    - 启用工作站              │"
    echo "  └──────────────────────────────────────┘"
    echo ""
    echo "控制方式："
    echo "  - HTTP API: 通过REST API发送命令"
    echo "  - 客户端Agent: 工作站运行客户端接收命令"
    echo "  - 端口: 默认 19912"
    echo ""
    echo "安全检查："
    echo "  ✓ 验证工作站是否在线"
    echo "  ✓ 检查工作站是否被禁用"
    echo "  ✓ 验证IP地址配置"
    echo "  ✓ 支持批量操作"
    echo ""
    log_info "工作站控制功能对于集中管理至关重要"
    echo ""
}

# 主测试流程
main() {
    echo "========================================"
    echo "  Workstation Control 功能测试"
    echo "========================================"
    echo ""

    # 检查环境
    check_jq
    check_service

    # 显示功能说明
    show_control_info

    # 创建测试数据
    create_scope
    create_workstation

    # 测试关机
    test_shutdown

    # 测试重启
    test_restart

    # 测试禁用/启用
    test_forbid
    test_shutdown_forbidden
    test_allow

    # 测试批量操作
    test_batch_control

    echo "========================================"
    log_info "测试完成！"
    echo "========================================"
    echo ""
    echo "重要说明："
    echo "  1. 工作站需要运行客户端Agent才能接收命令"
    echo "  2. 客户端默认监听端口 19912"
    echo "  3. 关机命令有10秒延迟，给用户保存数据的时间"
    echo "  4. 重启命令只对在线工作站有效"
    echo "  5. 禁用的工作站无法执行任何控制操作"
    echo ""
    echo "创建的资源："
    echo "  场所GUID: ${SCOPE_GUID}"
    echo "  工作站GUID: ${WS_GUID}"
    echo ""
}

# 运行测试
main
