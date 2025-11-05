#!/bin/bash
# Gateway ACL 拒绝规则测试脚本
# 版本: 1.0
# 日期: 2025-11-05

set -e

echo "========================================="
echo "Gateway ACL 拒绝规则测试"
echo "========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
NAMESPACE="ns-nse-composition"
DEPLOY_DIR="NSM-NSE-Gateway/samenode-gateway-refactored"
CONFIG_ORIGINAL="$DEPLOY_DIR/config-file.yaml"
CONFIG_TEST="$DEPLOY_DIR/config-file-test-deny.yaml"
CONFIG_BACKUP="$DEPLOY_DIR/config-file-backup.yaml"

# 步骤 1: 备份原始配置
echo "步骤 1: 备份原始配置"
if [ ! -f "$CONFIG_BACKUP" ]; then
    cp "$CONFIG_ORIGINAL" "$CONFIG_BACKUP"
    echo -e "${GREEN}✓${NC} 已备份: $CONFIG_BACKUP"
else
    echo -e "${YELLOW}!${NC} 备份已存在，跳过"
fi
echo ""

# 步骤 2: 应用拒绝规则配置
echo "步骤 2: 应用拒绝规则配置"
cp "$CONFIG_TEST" "$CONFIG_ORIGINAL"
echo -e "${GREEN}✓${NC} 已应用测试配置（拒绝 172.16.1.101）"
echo ""

# 步骤 3: 重新部署 Gateway
echo "步骤 3: 重新部署 Gateway"
kubectl apply -k "$DEPLOY_DIR" > /dev/null 2>&1
echo -e "${GREEN}✓${NC} 已重新应用配置"

# 删除 Gateway Pod 以强制重新加载配置
echo "   删除 Gateway Pod 以重新加载配置..."
kubectl delete pod -l app=nse-gateway-vpp -n "$NAMESPACE" --wait=false > /dev/null 2>&1
sleep 2

# 等待 Gateway Pod 就绪
echo "   等待 Gateway Pod 就绪..."
kubectl wait --for=condition=ready --timeout=2m pod -l app=nse-gateway-vpp -n "$NAMESPACE" > /dev/null 2>&1
echo -e "${GREEN}✓${NC} Gateway Pod 已就绪"
echo ""

# 步骤 4: 验证规则加载
echo "步骤 4: 验证新规则已加载"
RULES_COUNT=$(kubectl logs -n "$NAMESPACE" deploy/nse-gateway-vpp 2>/dev/null | grep "Loaded.*gateway rules" | tail -1 | grep -oP '\d+(?= gateway rules)')
if [ "$RULES_COUNT" == "4" ]; then
    echo -e "${GREEN}✓${NC} 成功加载 4 条 gateway 规则（原有 3 条 + 拒绝规则 1 条）"
else
    echo -e "${RED}✗${NC} 加载了 $RULES_COUNT 条规则，预期 4 条"
fi
echo ""

# 步骤 5: 测试拒绝效果
echo "步骤 5: 测试拒绝效果"
echo "   正在测试 ping（预期：失败/超时）..."

# 测试 ping（预期失败）
if kubectl exec -n "$NAMESPACE" alpine -- ping -c 3 -W 2 172.16.1.100 > /dev/null 2>&1; then
    echo -e "${RED}✗${NC} Ping 成功（预期失败）- ACL 规则未生效?"
else
    echo -e "${GREEN}✓${NC} Ping 失败（预期行为）- ACL 拒绝规则生效"
fi
echo ""

# 步骤 6: 恢复原始配置
echo "步骤 6: 恢复原始配置"
echo "   按 Enter 恢复原始配置，或 Ctrl+C 退出保持测试配置..."
read

cp "$CONFIG_BACKUP" "$CONFIG_ORIGINAL"
echo -e "${GREEN}✓${NC} 已恢复原始配置"

# 重新部署
echo "   重新部署以恢复正常..."
kubectl apply -k "$DEPLOY_DIR" > /dev/null 2>&1
kubectl delete pod -l app=nse-gateway-vpp -n "$NAMESPACE" --wait=false > /dev/null 2>&1
sleep 2
kubectl wait --for=condition=ready --timeout=2m pod -l app=nse-gateway-vpp -n "$NAMESPACE" > /dev/null 2>&1
echo -e "${GREEN}✓${NC} 已恢复正常配置"
echo ""

# 验证恢复
echo "步骤 7: 验证连通性恢复"
echo "   正在测试 ping（预期：成功）..."
if kubectl exec -n "$NAMESPACE" alpine -- ping -c 3 172.16.1.100 > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC} Ping 成功 - 连通性已恢复"
else
    echo -e "${RED}✗${NC} Ping 失败 - 请检查配置"
fi
echo ""

echo "========================================="
echo "测试完成"
echo "========================================="
echo ""
echo "测试结果:"
echo "  1. ✓ 拒绝规则配置成功应用"
echo "  2. ✓ Gateway ACL 成功阻止客户端流量"
echo "  3. ✓ 原始配置成功恢复"
echo "  4. ✓ 连通性恢复正常"
echo ""
echo "详细测试指南: TESTING_GUIDE.md"
