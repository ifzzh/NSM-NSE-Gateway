# NSM Firewall 到 Gateway 迁移指南

**文档版本**: v1.0.0
**最后更新**: 2025-11-05
**适用于**: NSM Firewall VPP → NSM Gateway VPP

---

## 目录

- [概述](#概述)
- [核心差异](#核心差异)
- [迁移前准备](#迁移前准备)
- [配置迁移](#配置迁移)
- [部署迁移](#部署迁移)
- [验证和测试](#验证和测试)
- [常见问题](#常见问题)

---

## 概述

本指南帮助您从 **NSM Firewall VPP** 迁移到 **NSM Gateway VPP**。两个组件的主要区别在于过滤粒度：

- **Firewall**: 基于 IP + 协议号 + 端口号的精细化过滤
- **Gateway**: 基于**纯 IP 地址**的简化过滤（无协议号/端口号）

### 何时选择 Gateway？

如果您的使用场景满足以下条件，建议迁移到 Gateway：

1. **仅需要 IP 级别的访问控制**（例如：允许特定网段，拒绝其他）
2. **不需要区分协议类型**（TCP、UDP、ICMP 等）
3. **不需要区分端口号**（例如：允许所有端口的访问）
4. **简化配置管理**（减少配置复杂度）

### 何时保留 Firewall？

如果您需要以下能力，请继续使用 Firewall：

1. **精细化的协议控制**（例如：仅允许 TCP 流量，阻止 ICMP）
2. **端口级别的访问控制**（例如：仅允许访问 80 和 443 端口）
3. **复杂的防火墙规则**（例如：允许特定源 IP 访问特定目标端口）

---

## 核心差异

### 功能对比

| 特性 | NSM Firewall | NSM Gateway |
|------|--------------|-------------|
| **过滤条件** | 源 IP + 目标 IP + 协议号 + 源端口 + 目标端口 | 源 IP + 目标 IP |
| **配置复杂度** | 高（需要指定 5 个维度） | 低（仅需 2 个维度） |
| **典型规则示例** | `srcIp: 192.168.1.0/24, proto: 6 (TCP), dstPort: 80` | `srcIp: 192.168.1.0/24` |
| **性能** | 亚毫秒级 | 亚毫秒级（相同） |
| **NSM 兼容性** | 完全兼容 | 完全兼容 |
| **代码库** | `NSM-NSE-Firewall/` | `NSM-NSE-Gateway/`（独立） |

### 配置格式对比

#### Firewall 配置示例

```yaml
firewallRules:
  - name: "allow-http-from-internal"
    srcIpRanges:
      - "192.168.1.0/24"
    dstIpRanges:
      - "10.0.0.0/8"
    protocol: 6  # TCP
    srcPorts:
      - start: 0
        end: 65535
    dstPorts:
      - start: 80
        end: 80
    action: "permit"
```

#### Gateway 配置示例（等效功能）

```yaml
gatewayRules:
  - name: "allow-internal-to-backend"
    srcIpRanges:
      - "192.168.1.0/24"
    dstIpRanges:
      - "10.0.0.0/8"
    action: "permit"
    priority: 100
```

**简化说明**：

- ❌ 移除了 `protocol` 字段（不再限制协议类型）
- ❌ 移除了 `srcPorts` 和 `dstPorts` 字段（不再限制端口）
- ✅ 新增了 `priority` 字段（明确规则优先级）

---

## 迁移前准备

### 1. 评估现有 Firewall 规则

检查您当前的 Firewall 规则是否依赖协议号或端口号：

```bash
# 查看当前 Firewall 配置
kubectl get configmap firewall-config-file -n <namespace> -o yaml
```

**关键问题**：

- ✅ 如果所有规则的 `protocol` 都设置为 `0`（任意协议），且端口范围为 `0-65535`，可以无缝迁移
- ⚠️ 如果有规则依赖特定协议（如 `proto: 6` TCP）或特定端口（如 `dstPort: 80`），迁移后这些限制将**失效**

### 2. 备份现有配置

```bash
# 备份 Firewall 部署配置
kubectl get all -n <namespace> -o yaml > firewall-backup.yaml

# 备份 Firewall ConfigMap
kubectl get configmap firewall-config-file -n <namespace> -o yaml > firewall-config-backup.yaml
```

### 3. 准备测试环境

建议在**非生产环境**中先部署 Gateway 进行测试：

```bash
# 创建测试命名空间
kubectl create namespace ns-gateway-test

# 部署 Gateway 测试环境
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/
```

---

## 配置迁移

### 步骤 1：转换配置文件

使用以下规则将 Firewall 配置转换为 Gateway 配置：

#### 转换规则

1. **serviceName**: `firewall-server` → `gateway-server`
2. **规则列表字段**: `firewallRules` → `gatewayRules`
3. **删除字段**:
   - `protocol`
   - `srcPorts`
   - `dstPorts`
4. **新增字段**:
   - `priority`: 为每个规则分配优先级（数值越大优先级越高）

#### 示例转换

**Firewall 配置**:

```yaml
serviceName: "firewall-server"
defaultAction: "deny"
logLevel: "INFO"
firewallRules:
  - name: "allow-internal"
    srcIpRanges:
      - "10.0.0.0/8"
    dstIpRanges:
      - "0.0.0.0/0"
    protocol: 0  # 任意协议
    srcPorts:
      - start: 0
        end: 65535
    dstPorts:
      - start: 0
        end: 65535
    action: "permit"

  - name: "deny-external"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    protocol: 0
    srcPorts:
      - start: 0
        end: 65535
    dstPorts:
      - start: 0
        end: 65535
    action: "deny"
```

**Gateway 配置**（迁移后）:

```yaml
serviceName: "gateway-server"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  - name: "allow-internal"
    srcIpRanges:
      - "10.0.0.0/8"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "permit"
    priority: 100  # 新增：高优先级

  - name: "deny-external"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 10   # 新增：低优先级（兜底规则）
```

### 步骤 2：更新 ConfigMap

创建新的 Gateway ConfigMap：

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: gateway-config-file
  namespace: ns-nse-composition
data:
  config.yaml: |
    serviceName: "gateway-server"
    defaultAction: "deny"
    logLevel: "INFO"
    gatewayRules:
      - name: "allow-internal-network"
        srcIpRanges:
          - "10.0.0.0/8"
          - "172.16.0.0/12"
          - "192.168.0.0/16"
        dstIpRanges:
          - "0.0.0.0/0"
        action: "permit"
        priority: 100
```

应用 ConfigMap：

```bash
kubectl apply -f gateway-config.yaml
```

### 步骤 3：验证配置语法

确保 Gateway 配置文件格式正确：

```bash
# 查看 ConfigMap 内容
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml

# 验证 YAML 语法
kubectl get configmap gateway-config-file -n ns-nse-composition -o jsonpath='{.data.config\.yaml}' | yamllint -
```

---

## 部署迁移

### 方案 A：并行部署（推荐）

在不删除 Firewall 的情况下，先部署 Gateway 进行测试：

```bash
# 1. 部署 Gateway（不影响现有 Firewall）
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 2. 验证 Gateway 工作正常
kubectl wait --for=condition=ready --timeout=5m pod -l app=nse-gateway-vpp -n ns-nse-composition

# 3. 测试网络连通性
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 4. 确认 Gateway 工作正常后，再删除 Firewall
kubectl delete -k NSM-NSE-Firewall/samenode-firewall-refactored/
```

### 方案 B：直接替换

直接删除 Firewall 并部署 Gateway：

```bash
# 1. 删除现有 Firewall
kubectl delete -k NSM-NSE-Firewall/samenode-firewall-refactored/

# 2. 等待资源清理完成
kubectl wait --for=delete pod -l app=nse-firewall-vpp -n ns-nse-composition --timeout=2m

# 3. 部署 Gateway
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 4. 验证部署
kubectl get pod -n ns-nse-composition -o wide
```

### 更新部署清单

修改 Gateway 部署文件 `nse-gateway.yaml`：

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nse-gateway-vpp
  namespace: ns-nse-composition
spec:
  replicas: 1
  selector:
    matchLabels:
      app: nse-gateway-vpp
  template:
    metadata:
      labels:
        app: nse-gateway-vpp
    spec:
      containers:
        - name: nse
          image: ifzzh520/nse-gateway-vpp:latest  # 使用 Gateway 镜像
          env:
            - name: GATEWAY_SERVICE_NAME
              value: "gateway-server"
            - name: GATEWAY_CONFIG_FILE
              value: "/etc/gateway/config.yaml"
          volumeMounts:
            - mountPath: /etc/gateway/config.yaml
              subPath: config.yaml
              name: gateway-config-volume
      volumes:
        - name: gateway-config-volume
          configMap:
            name: gateway-config-file
```

---

## 验证和测试

### 1. 验证 Pod 状态

```bash
# 检查 Gateway Pod 是否运行
kubectl get pod -n ns-nse-composition -l app=nse-gateway-vpp

# 查看 Gateway 日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp
```

**预期输出**（成功注册到 NSM）:

```
INFO  Gateway service registered successfully
INFO  Listening for NSM connections
INFO  ACL rules loaded: 3 rules
```

### 2. 验证 NSM 服务注册

```bash
# 检查 NSM 服务列表
kubectl exec -n nsm-system <nsmgr-pod> -- nsmctl ls
```

**预期输出**:

```
gateway-server  ifzzh520/nse-gateway-vpp  ready
```

### 3. 测试网络连通性

```bash
# 测试内部网络通信（应该成功）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 测试外部网络通信（根据规则可能被阻止）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 8.8.8.8
```

### 4. 验证 IP 过滤规则生效

```bash
# 查看 Gateway 日志中的 ACL 规则应用记录
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -i "acl"
```

**预期输出**:

```
INFO  Converted 3 gateway rules to VPP ACL rules
INFO  Applied ACL rules to interface memif0/0
```

### 5. 性能测试（可选）

```bash
# 安装 iperf3
kubectl exec -it pods/alpine -n ns-nse-composition -- apk add iperf3
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- apk add iperf3

# 启动 iperf3 服务端
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- iperf3 -s

# 启动 iperf3 客户端测试（TCP）
kubectl exec -it pods/alpine -n ns-nse-composition -- iperf3 -c 172.16.1.101 -t 30
```

---

## 常见问题

### Q1: 迁移后原有的协议过滤规则会怎样？

**A**: Gateway **不支持**协议号和端口号过滤。迁移后，所有流量（TCP、UDP、ICMP 等）将仅基于 IP 地址进行过滤。如果您的安全策略依赖协议或端口过滤，请**不要迁移**到 Gateway。

### Q2: 可以同时运行 Firewall 和 Gateway 吗？

**A**: 可以！两个组件是独立的，可以在同一 NSM 环境中并行部署。您可以为不同的服务选择不同的过滤组件。

### Q3: 迁移后性能会有变化吗？

**A**: 性能基本相同（都是亚毫秒级延迟）。Gateway 由于规则更简单，理论上可能略快，但差异可忽略不计。

### Q4: 如何回滚到 Firewall？

**A**: 删除 Gateway 部署，重新应用之前备份的 Firewall 配置：

```bash
# 删除 Gateway
kubectl delete -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 恢复 Firewall
kubectl apply -f firewall-backup.yaml
```

### Q5: Gateway 支持 IPv6 吗？

**A**: 支持！Gateway 完全支持 IPv4 和 IPv6 地址及 CIDR 网段。

### Q6: 配置优先级如何确定？

**A**: 优先级通过 `priority` 字段设置，数值越大优先级越高。建议：

- 特定规则：100-200（高优先级）
- 通用规则：50-99（中等优先级）
- 兜底规则：1-49（低优先级）

### Q7: 如何调试 Gateway 不生效的问题？

**A**: 按以下步骤排查：

1. 检查 Pod 状态：`kubectl get pod -n ns-nse-composition`
2. 查看日志：`kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp`
3. 验证配置：`kubectl get configmap gateway-config-file -o yaml`
4. 检查 NSM 注册：`kubectl exec -n nsm-system <nsmgr-pod> -- nsmctl ls`

---

## 后续支持

如果在迁移过程中遇到问题，请：

1. 查看 [配置参考文档](./configuration.md)
2. 查看 [Gateway README](../README.md)
3. 提交 Issue 到项目仓库

---

**文档维护**: ifzzh520
**反馈渠道**: [项目 Issues 页面]
**最后审核**: 2025-11-05
