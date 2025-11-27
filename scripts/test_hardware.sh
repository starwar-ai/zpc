#!/bin/bash

# Hardware Management 功能测试脚本
# 使用方法: ./scripts/test_hardware.sh

API_BASE="http://localhost:19911/api"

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

# 测试查询磁盘
test_query_disk() {
    log_step "测试查询磁盘信息..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/hardware/queryDisk" \
        -H "Content-Type: application/json")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 磁盘查询成功！"

        DISK_COUNT=$(echo $RESPONSE | jq '.data.disks | length')
        log_info "  找到 ${DISK_COUNT} 个磁盘"

        echo ""
        echo "磁盘详情："
        echo $RESPONSE | jq -r '.data.disks[] | "  - \(.name): \(.path), 总空间: \(.size), 可用: \(.available), 使用率: \(.usedPct)%, 状态: \(.status)"'
    else
        log_error "✗ 磁盘查询失败"
    fi

    echo ""
}

# 测试查询网卡
test_query_netcard() {
    log_step "测试查询网卡信息..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/hardware/queryNetcard" \
        -H "Content-Type: application/json")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 网卡查询成功！"

        NETCARD_COUNT=$(echo $RESPONSE | jq '.data.netcards | length')
        log_info "  找到 ${NETCARD_COUNT} 个网卡"

        echo ""
        echo "网卡详情："
        echo $RESPONSE | jq -r '.data.netcards[] | "  - \(.name): MAC=\(.mac), IP=\(.ip), 状态=\(.status), MTU=\(.mtu)"'
    else
        log_error "✗ 网卡查询失败"
    fi

    echo ""
}

# 测试添加磁盘
test_add_disk() {
    log_step "测试添加磁盘..."

    # 创建测试目录
    TEST_DISK_PATH="/tmp/dlkit_test_disk"
    mkdir -p "$TEST_DISK_PATH"

    log_warn "添加测试磁盘: ${TEST_DISK_PATH}"

    RESPONSE=$(curl -s -X POST "${API_BASE}/hardware/addDisk" \
        -H "Content-Type: application/json" \
        -d "{
            \"path\": \"${TEST_DISK_PATH}\"
        }")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ 磁盘添加成功！"

        # 验证目录结构
        if [ -d "${TEST_DISK_PATH}/volumes" ]; then
            log_info "  ✓ volumes 目录已创建"
        fi
        if [ -d "${TEST_DISK_PATH}/cache" ]; then
            log_info "  ✓ cache 目录已创建"
        fi
    else
        log_error "✗ 磁盘添加失败"
    fi

    echo ""
}

# 测试创建L2缓存
test_create_l2cache() {
    log_step "测试创建L2缓存..."

    # 创建测试缓存路径
    TEST_CACHE_PATH="/tmp/dlkit_test_cache"
    TEST_CACHE_SIZE=512  # 512MB

    log_warn "创建L2缓存: ${TEST_CACHE_PATH}, 大小: ${TEST_CACHE_SIZE}MB"

    RESPONSE=$(curl -s -X POST "${API_BASE}/hardware/createL2Cache" \
        -H "Content-Type: application/json" \
        -d "{
            \"path\": \"${TEST_CACHE_PATH}\",
            \"size\": ${TEST_CACHE_SIZE}
        }")

    echo $RESPONSE | jq .

    # 检查结果
    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "success" ]; then
        log_info "✓ L2缓存创建成功！"

        # 验证缓存结构
        if [ -f "${TEST_CACHE_PATH}/cache.conf" ]; then
            log_info "  ✓ 缓存配置文件已创建"
            echo ""
            echo "缓存配置内容："
            cat "${TEST_CACHE_PATH}/cache.conf" | sed 's/^/    /'
        fi
        if [ -d "${TEST_CACHE_PATH}/index" ]; then
            log_info "  ✓ 缓存索引目录已创建"
        fi
        if [ -d "${TEST_CACHE_PATH}/data" ]; then
            log_info "  ✓ 缓存数据目录已创建"
        fi
        if [ -f "${TEST_CACHE_PATH}/data/cache.dat" ]; then
            CACHE_FILE_SIZE=$(ls -lh "${TEST_CACHE_PATH}/data/cache.dat" | awk '{print $5}')
            log_info "  ✓ 缓存文件已预分配: ${CACHE_FILE_SIZE}"
        fi
    else
        log_error "✗ L2缓存创建失败"
    fi

    echo ""
}

# 测试小缓存（应该失败）
test_create_small_cache() {
    log_step "测试创建过小的缓存（预期失败）..."

    RESPONSE=$(curl -s -X POST "${API_BASE}/hardware/createL2Cache" \
        -H "Content-Type: application/json" \
        -d '{
            "path": "/tmp/dlkit_small_cache",
            "size": 50
        }')

    echo $RESPONSE | jq .

    STATE=$(echo $RESPONSE | jq -r '.state')
    if [ "$STATE" = "failed" ]; then
        log_info "✓ 正确拒绝了过小的缓存大小"
    else
        log_warn "✗ 应该拒绝小于100MB的缓存"
    fi

    echo ""
}

# 显示硬件管理说明
show_hardware_info() {
    log_step "硬件管理功能说明"
    echo ""
    echo "1. 磁盘管理："
    echo "   - 查询系统磁盘空间和使用情况"
    echo "   - 添加新磁盘用于存储卷文件"
    echo "   - 自动创建 volumes 和 cache 目录"
    echo ""
    echo "2. 网卡管理："
    echo "   - 查询系统网络接口"
    echo "   - 获取 MAC 地址、IP 地址、状态"
    echo "   - 用于 PXE 启动和网络通信"
    echo ""
    echo "3. L2缓存管理："
    echo "   - 创建二级缓存提高性能"
    echo "   - 预分配缓存空间"
    echo "   - 自动创建索引和数据目录"
    echo ""
    log_info "硬件管理对于无盘系统的性能至关重要"
    echo ""
}

# 清理测试数据
cleanup() {
    log_step "清理测试数据..."

    if [ -d "/tmp/dlkit_test_disk" ]; then
        rm -rf "/tmp/dlkit_test_disk"
        log_info "已删除测试磁盘目录"
    fi

    if [ -d "/tmp/dlkit_test_cache" ]; then
        rm -rf "/tmp/dlkit_test_cache"
        log_info "已删除测试缓存目录"
    fi

    if [ -d "/tmp/dlkit_small_cache" ]; then
        rm -rf "/tmp/dlkit_small_cache"
        log_info "已删除小缓存目录"
    fi

    echo ""
}

# 主测试流程
main() {
    echo "======================================"
    echo "  Hardware Management 功能测试"
    echo "======================================"
    echo ""

    # 检查环境
    check_jq
    check_service

    # 显示功能说明
    show_hardware_info

    # 测试磁盘管理
    test_query_disk

    # 测试网卡管理
    test_query_netcard

    # 测试添加磁盘
    test_add_disk

    # 测试创建L2缓存
    test_create_l2cache

    # 测试边界条件
    test_create_small_cache

    # 清理测试数据
    cleanup

    echo "======================================"
    log_info "测试完成！"
    echo "======================================"
    echo ""
    echo "功能总结："
    echo "  ✓ 磁盘查询 - 自动检测系统磁盘空间"
    echo "  ✓ 磁盘添加 - 添加磁盘并初始化目录结构"
    echo "  ✓ 网卡查询 - 获取网络接口详细信息"
    echo "  ✓ L2缓存 - 创建高性能缓存系统"
    echo ""
}

# 运行测试
main
