# NSM Gateway VPP 测试指南

本目录包含用于测试 Gateway VPP 的完整测试环境，重点验证基于纯 IP 地址的过滤功能。

## 📦 测试镜像

- **镜像**: `ifzzh520/nse-gateway-vpp:latest`
- **功能**: 基于 IP 地址的网关过滤（不涉及端口和协议）

## 🚀 快速开始

### 部署测试环境

```bash
# 部署所有组件
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 等待 Pod 就绪
kubectl wait --for=condition=ready --timeout=120s pod -l app=nse-gateway-vpp -n ns-nse-composition
kubectl wait --for=condition=ready --timeout=60s pod -l app=alpine -n ns-nse-composition

# 查看 Pod 状态
kubectl get pods -n ns-nse-composition -o wide
```

## 📋 Gateway 规则配置

当前配置的 IP 过滤规则（见 `config-file.yaml`）：

```yaml
✅ 允许内部网络（10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16）→ 任意目标
✅ 允许特定子网（172.16.1.0/24）→ 同子网（172.16.1.0/24）
❌ 拒绝其他所有流量（默认拒绝策略）
```

**关键特性：**
- 纯 IP 地址过滤（proto=0, port=0-65535）
- 支持 IPv4 和 IPv6
- 源/目标 IP 范围笛卡尔积组合
- 默认拒绝策略

## 🧪 测试步骤

### 1. 验证 Gateway 部署

```bash
# 查看 Gateway NSE 日志
kubectl logs -n ns-nse-composition deployment/nse-gateway-vpp --tail=50

# 验证 Gateway 规则加载
kubectl logs -n ns-nse-composition deployment/nse-gateway-vpp | grep -i "gateway"
kubectl logs -n ns-nse-composition deployment/nse-gateway-vpp | grep -i "Converted"
```

**预期输出：**
```
Converted X gateway rules to Y VPP ACL rules
```

### 2. 测试网络连通性

```bash
# 测试内部网络通信（应该成功 - 符合规则1）
kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100

# 测试子网内通信（应该成功 - 符合规则2）
kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100
```

### 3. 验证 ACL 规则

```bash
# 检查 VPP ACL 状态
GATEWAY_POD=$(kubectl get pod -n ns-nse-composition -l app=nse-gateway-vpp -o jsonpath='{.items[0].metadata.name}')
kubectl exec -n ns-nse-composition $GATEWAY_POD -- vppctl show acl-plugin acl

# 检查接口 ACL 绑定
kubectl exec -n ns-nse-composition $GATEWAY_POD -- vppctl show acl-plugin interface
```

### 4. 验证配置文件挂载

```bash
# 检查 Gateway 配置文件
kubectl exec -n ns-nse-composition $GATEWAY_POD -- cat /etc/gateway/config.yaml
```

**预期输出：**
```yaml
serviceName: "gateway-server"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  - name: "allow-internal-network"
    ...
```

## 🔍 故障排查

### 查看 Gateway NSE 日志

```bash
kubectl logs -n ns-nse-composition deployment/nse-gateway-vpp --tail=100
```

**关键日志内容：**
- ✅ `Converted X gateway rules to Y VPP ACL rules`
- ✅ `startup completed in ...`
- ✅ `nse: ...` (注册成功)

### 查看 Pod 详细信息

```bash
kubectl describe pod -n ns-nse-composition -l app=nse-gateway-vpp
```

### 检查网络接口

```bash
# 客户端网络接口
kubectl exec -n ns-nse-composition alpine -- ip addr show

# 服务端网络接口
kubectl exec -n ns-nse-composition deployments/nse-kernel -- ip addr show
```

### 检查 VPP 状态

```bash
GATEWAY_POD=$(kubectl get pod -n ns-nse-composition -l app=nse-gateway-vpp -o jsonpath='{.items[0].metadata.name}')

# VPP 版本
kubectl exec -n ns-nse-composition $GATEWAY_POD -- vppctl show version

# 网络接口状态
kubectl exec -n ns-nse-composition $GATEWAY_POD -- vppctl show interface

# 查看 ACL 规则
kubectl exec -n ns-nse-composition $GATEWAY_POD -- vppctl show acl-plugin acl
```

## 📊 测试验收标准

### ✅ 成功标准

1. **Gateway NSE 成功启动**
   - Pod 进入 Running 状态
   - 日志显示 "Converted X gateway rules to Y VPP ACL rules"
   - 成功注册到 NSM

2. **网络接口创建**
   - 客户端 Pod 有 `nsm-1` 接口
   - 服务端 Pod 有对应的网络接口

3. **IP 过滤规则生效**
   - 内部网络（10.x, 172.16.x, 192.168.x）可以访问任意目标
   - 子网内通信正常（172.16.1.x ↔ 172.16.1.x）
   - 其他流量被默认拒绝

4. **VPP 正常运行**
   - `vppctl show version` 返回版本信息
   - `vppctl show interface` 显示网络接口
   - `vppctl show acl-plugin acl` 显示 ACL 规则

## 🔄 与 Firewall 版本对比

| 指标 | Firewall 版本 | Gateway 版本 | 差异 |
|------|---------------|--------------|------|
| **过滤维度** | IP + 端口 + 协议 | 仅 IP 地址 | ✅ 简化 |
| **规则格式** | 底层 VPP ACL | 高层 GatewayRule | ✅ 抽象化 |
| **配置方式** | 直接 ACL 结构 | YAML 规则定义 | ✅ 易用性提升 |
| **IPv6 支持** | 部分支持 | 完整支持 | ✅ 增强 |
| **默认策略** | 无明确定义 | 显式 deny/permit | ✅ 安全性提升 |

## 📁 文件说明

```
samenode-gateway-refactored/
├── TEST_GUIDE.md                  # 本文件
├── README.md                      # 快速开始指南
├── kustomization.yaml             # Kustomize 主配置
├── nse-gateway/
│   ├── gateway.yaml               # Gateway 部署配置
│   ├── patch-nse-gateway-vpp.yaml # 节点选择器和标签
│   ├── config-patch.yaml          # 配置文件挂载
│   └── kustomization.yaml         # 子目录配置
├── config-file.yaml               # Gateway 规则配置
├── client.yaml                    # 测试客户端
├── server.yaml                    # 测试服务端
├── sfc.yaml                       # 网络服务链配置
└── ns.yaml                        # 命名空间定义
```

## 🎯 预期行为

1. **Gateway NSE 成功启动**
   - Pod 进入 Running 状态
   - 日志显示所有启动阶段完成
   - 成功注册到 NSM

2. **配置文件正确加载**
   - Gateway 规则从 `/etc/gateway/config.yaml` 加载
   - 规则转换为 VPP ACL 格式
   - 日志显示转换成功的规则数量

3. **IP 过滤规则生效**
   - 符合允许规则的流量可以通过
   - 不符合规则的流量被默认拒绝
   - VPP ACL 正确应用到接口

4. **VPP 正常运行**
   - `vppctl` 命令正常执行
   - ACL 插件正常工作
   - 接口状态正常

## 💡 提示

- Gateway 规则使用纯 IP 过滤，不关注端口和协议
- 支持 IPv4 和 IPv6，但不支持混合规则
- 默认拒绝策略提供更好的安全性
- 规则优先级决定匹配顺序（数值越大优先级越高）

## 🆘 获取帮助

如果遇到问题：

1. 检查日志中是否有 "Converted X gateway rules" 消息
2. 验证配置文件是否正确挂载到 `/etc/gateway/config.yaml`
3. 确认 NSM 基础组件正常运行（nsmgr, spire-agent 等）
4. 检查 VPP ACL 规则是否正确应用

## 🧹 清理环境

```bash
# 删除测试命名空间
kubectl delete ns ns-nse-composition
```

---

**最后更新**: 2025-11-05
**测试环境**: NSM + Kubernetes + VPP
