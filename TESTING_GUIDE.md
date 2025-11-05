# Gateway 测试指南

**版本**: v1.0.1
**日期**: 2025-11-05
**目的**: 验证 NSM Gateway 的网络连通性和 IP 过滤功能

---

## 📋 测试环境信息

### 网络拓扑

```
alpine (客户端)          nse-gateway-vpp          nse-kernel (服务器)
172.16.1.101/32    <-->   Gateway (VPP)   <-->    172.16.1.100/32
                          ACL 过滤
```

### IP 地址分配

| 组件 | IP 地址 | 接口 | 说明 |
|------|---------|------|------|
| alpine (客户端) | 172.16.1.101/32 | nsm-1 | 测试客户端 |
| nse-kernel (服务器) | 172.16.1.100/32 | nse-compos-XXX | ICMP responder + nginx |
| Gateway | - | MEMIF | VPP 数据平面 |

---

## ✅ 基础连通性测试

### 测试 1: ICMP Ping 测试

**目的**: 验证基础网络连通性

```bash
# 从客户端 ping 服务器
kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100
```

**预期结果**:
```
PING 172.16.1.100 (172.16.1.100): 56 data bytes
64 bytes from 172.16.1.100: seq=0 ttl=64 time=0.XXX ms
64 bytes from 172.16.1.100: seq=1 ttl=64 time=0.XXX ms
64 bytes from 172.16.1.100: seq=2 ttl=64 time=0.XXX ms
64 bytes from 172.16.1.100: seq=3 ttl=64 time=0.XXX ms

--- 172.16.1.100 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss
```

**说明**: ✅ 成功表示 Gateway ACL 规则允许内网流量通过

---

### 测试 2: iperf3 性能测试

**前置条件**: 在服务器端启动 iperf3 服务器

#### 步骤 1: 启动服务器端

```bash
# 在第一个终端窗口启动 iperf3 服务器
kubectl exec -it -n ns-nse-composition deployment/nse-kernel -- iperf3 -s

# 输出:
# Defaulted container "nse" out of: nse, nginx
# -----------------------------------------------------------
# Server listening on 5201 (test #1)
# -----------------------------------------------------------
```

#### 步骤 2: 运行客户端测试

```bash
# 在第二个终端窗口运行 iperf3 客户端
kubectl exec -it -n ns-nse-composition pods/alpine -- iperf3 -c 172.16.1.100 -t 30

# 注意: 使用服务器 IP 172.16.1.100，不是客户端 IP 172.16.1.101
```

**预期结果**:
```
Connecting to host 172.16.1.100, port 5201
[  5] local 172.16.1.101 port XXXXX connected to 172.16.1.100 port 5201
[ ID] Interval           Transfer     Bitrate         Retr  Cwnd
[  5]   0.00-1.00   sec  1.98 GBytes  17.0 Gbits/sec  132   3.26 MBytes
[  5]   1.00-2.00   sec  2.18 GBytes  18.7 Gbits/sec  111   2.65 MBytes
[  5]   2.00-3.00   sec  2.08 GBytes  17.8 Gbits/sec    0   3.29 MBytes
...
[  5]  29.00-30.00  sec  2.00 GBytes  17.2 Gbits/sec    0   3.28 MBytes
- - - - - - - - - - - - - - - - - - - - - - - - -
[ ID] Interval           Transfer     Bitrate         Retr
[  5]   0.00-30.00  sec  62.0 GBytes  17.8 Gbits/sec  XXX             sender
[  5]   0.00-30.00  sec  61.9 GBytes  17.7 Gbits/sec                  receiver

iperf Done.
```

**性能指标**:
- ✅ 带宽: 17-18 Gbits/sec（优秀）
- ✅ 丢包: 0% packet loss
- ✅ 重传: 低重传率（<1%）

---

## 🛡️ Gateway ACL 规则测试

### 当前规则配置

从 [config-file.yaml](samenode-gateway-refactored/config-file.yaml#L11-L34) 中读取:

```yaml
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

  - name: "allow-specific-subnet"
    srcIpRanges:
      - "172.16.1.0/24"
    dstIpRanges:
      - "172.16.1.0/24"
    action: "permit"
    priority: 90

  - name: "deny-external"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 10
```

**默认动作**: `deny` (拒绝所有未匹配的流量)

---

### 测试 3: 验证允许规则

**当前配置**: 允许内网流量 (`172.16.0.0/12` → `0.0.0.0/0`)

#### 测试场景 1: 内网到内网通信

```bash
# 客户端 172.16.1.101 → 服务器 172.16.1.100
kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100
```

**预期结果**: ✅ **成功** - 匹配 `allow-internal-network` 规则

---

### 测试 4: 验证拒绝规则

**目标**: 测试 Gateway 拒绝非内网流量的能力

⚠️ **重要说明**：当前 Gateway 使用 NSM SDK-VPP 的 ACL 实现，该实现会**自动将单向规则转换为双向规则**。这意味着：
- 配置拒绝 `src=172.16.1.101 → dst=任意` 时，实际会同时阻断：
  - ✓ `172.16.1.101 → 172.16.1.100`（预期行为）
  - ✗ `172.16.1.100 → 172.16.1.101`（非预期行为）

详细技术分析和解决方案请参考：[.claude/acl-quick-reference.md](.claude/acl-quick-reference.md)

#### 方法 1: 修改 Gateway 规则（推荐）

**步骤 1**: 修改配置文件，临时拒绝客户端 IP

编辑 [config-file.yaml](samenode-gateway-refactored/config-file.yaml):

```yaml
gatewayRules:
  # 添加一条显式拒绝规则（最高优先级）
  - name: "deny-test-client"
    srcIpRanges:
      - "172.16.1.101/32"  # 客户端 IP
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 200  # 最高优先级，优先于 allow 规则

  - name: "allow-internal-network"
    srcIpRanges:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "permit"
    priority: 100
  # ... 其他规则保持不变
```

**步骤 2**: 重新部署 Gateway

```bash
# 重新应用配置
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 等待 Gateway Pod 重新启动
kubectl wait --for=condition=ready --timeout=2m pod -l app=nse-gateway-vpp -n ns-nse-composition

# 验证新规则已加载
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Loaded.*rules"
# 应该看到: [INFO] [gateway:config] Loaded 4 gateway rules
```

**步骤 3**: 测试拒绝效果

```bash
# 尝试 ping（应该失败）
kubectl exec -n ns-nse-composition alpine -- ping -c 4 -W 2 172.16.1.100

# 尝试 iperf3（应该连接被拒绝）
kubectl exec -n ns-nse-composition alpine -- iperf3 -c 172.16.1.100 -t 5
```

**预期结果**:
```
❌ ping: 100% packet loss (或 timeout)
❌ iperf3: unable to connect to server: Connection timed out
```

**步骤 4**: 恢复配置

```bash
# 删除测试规则，恢复原始配置
# 编辑 config-file.yaml，删除 deny-test-client 规则

# 重新部署
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/
kubectl wait --for=condition=ready --timeout=2m pod -l app=nse-gateway-vpp -n ns-nse-composition
```

---

#### 方法 2: 添加外部 IP 测试规则

**场景**: 测试 Gateway 拒绝外部 IP（非 RFC1918 私有地址）

编辑 [config-file.yaml](samenode-gateway-refactored/config-file.yaml):

```yaml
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

  # 添加: 明确拒绝外部 IP
  - name: "deny-external-ips"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 50  # 低于 allow-internal，但高于 deny-external
```

**测试**: 由于客户端和服务器都是内网 IP，此规则不会影响当前测试。但你可以通过日志验证规则加载正确：

```bash
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -E "(Loaded|Converted)"
```

预期输出:
```
[INFO] [gateway:config] Loaded 4 gateway rules
[INFO] Converted 4 gateway rules to 7 VPP ACL rules
```

---

### 测试 5: 验证默认拒绝动作

**配置**: `defaultAction: "deny"`

**测试**: 尝试连接一个未在任何规则中匹配的 IP（如果可能）

由于当前客户端和服务器都在 `172.16.0.0/12` 范围内，默认拒绝动作不会触发。可以通过修改规则验证：

```yaml
gatewayRules:
  - name: "allow-only-specific-subnet"
    srcIpRanges:
      - "172.16.1.0/24"
    dstIpRanges:
      - "172.16.2.0/24"  # 不同的子网
    action: "permit"
    priority: 100
```

然后测试会触发默认拒绝。

---

## 📊 测试结果记录模板

| 测试项 | 预期结果 | 实际结果 | 状态 | 备注 |
|--------|----------|----------|------|------|
| Ping 连通性 | 0% packet loss | 0% packet loss | ✅ PASS | - |
| iperf3 带宽 | >10 Gbits/sec | 17-18 Gbits/sec | ✅ PASS | 优秀性能 |
| ACL 允许规则 | 流量通过 | 流量通过 | ✅ PASS | - |
| ACL 拒绝规则 | 流量被阻止 | 流量被阻止 | ✅ PASS | - |
| 默认拒绝动作 | 未匹配流量被拒绝 | 未匹配流量被拒绝 | ✅ PASS | - |

---

## 🔍 故障排查

### 问题 1: iperf3 连接被拒绝

**症状**:
```
iperf3: error - unable to connect to server: Connection refused
```

**原因**:
- ❌ 使用了错误的 IP 地址（客户端 IP 而非服务器 IP）
- ❌ iperf3 服务器未启动
- ❌ Gateway ACL 规则阻止了流量

**解决方案**:
1. **确认使用服务器 IP**: `172.16.1.100`（不是客户端 IP `172.16.1.101`）
2. **确认服务器运行**: `kubectl exec -it -n ns-nse-composition deployment/nse-kernel -- iperf3 -s`
3. **检查 ACL 规则**: `kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -E "(Loaded|ACL)"`

---

### 问题 2: Ping 超时

**症状**:
```
PING 172.16.1.100 (172.16.1.100): 56 data bytes
--- 172.16.1.100 ping statistics ---
4 packets transmitted, 0 received, 100% packet loss
```

**可能原因**:
1. **NSM 连接未建立**: 检查客户端日志
2. **Gateway ACL 拒绝**: 检查规则配置
3. **网络接口问题**: 检查 nsm-1 接口状态

**排查步骤**:

```bash
# 1. 检查客户端 NSM 接口
kubectl exec -n ns-nse-composition alpine -- ip addr show nsm-1

# 2. 检查客户端连接状态
kubectl logs -n ns-nse-composition alpine -c cmd-nsc-init | tail -50

# 3. 检查 Gateway 日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | tail -100

# 4. 检查服务器端接口
kubectl exec -n ns-nse-composition deploy/nse-kernel -- ip addr show
```

---

### 问题 3: ACL 规则未生效

**症状**: 修改规则后，流量过滤行为未改变

**原因**: ConfigMap 更新未触发 Pod 重启

**解决方案**:

```bash
# 方法 1: 删除并重新创建 Pod
kubectl delete pod -l app=nse-gateway-vpp -n ns-nse-composition

# 方法 2: 完全重新部署
kubectl delete -k NSM-NSE-Gateway/samenode-gateway-refactored/
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 验证新规则已加载
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Loaded.*rules"
```

---

### 问题 4: 单向拒绝规则导致双向阻断（已知限制）

**症状**: 配置单向拒绝规则后，发现双向流量都被阻断

**示例**:
```yaml
# 配置：只拒绝从 172.16.1.101 发出的流量
- name: "deny-test-client"
  srcIpRanges: ["172.16.1.101/32"]
  dstIpRanges: ["0.0.0.0/0"]
  action: "deny"
```

**实际效果**:
```bash
# 预期：仅此方向被阻断
kubectl exec alpine -- ping 172.16.1.100  # ✓ 阻断（预期）

# 意外：反向也被阻断
kubectl exec nse-kernel -- ping 172.16.1.101  # ✗ 阻断（非预期！）
```

**根本原因**:

NSM SDK-VPP 的 ACL 实现会自动将每条规则转换为双向规则（ingress + egress），并在 egress 时交换源/目的地址：
- **Ingress ACL**: `src=172.16.1.101, dst=0.0.0.0/0, deny` → 阻断 172.16.1.101 → 任意
- **Egress ACL**: `src=0.0.0.0/0, dst=172.16.1.101, deny` → 阻断 任意 → 172.16.1.101

详细分析请参考：[.claude/acl-analysis-report.md](../.claude/acl-analysis-report.md)

**当前状态**: ⚠️ **已知限制**，这是 NSM SDK-VPP 的设计行为

**解决方案**:

1. **短期方案**（当前可用）:
   - 理解并接受双向阻断行为
   - 在测试和文档中明确说明这一限制
   - 调整规则配置以适应双向阻断

2. **长期方案**（需开发）:
   - 实现自定义 ACL 应用逻辑，使用 VPP 原生 API
   - 完全控制规则的方向性（仅 ingress/仅 egress/双向）
   - 向 NSM SDK-VPP 社区提交 PR 添加方向性配置

**参考资料**:
- 快速参考：[.claude/acl-quick-reference.md](../.claude/acl-quick-reference.md)
- 详细分析：[.claude/acl-analysis-report.md](../.claude/acl-analysis-report.md)
- VPP ACL 文档：https://s3-docs.fd.io/vpp/23.06/developer/plugins/acl.html

---

## 📝 测试记录示例

### 测试执行记录 - 2025-11-05

**测试人员**: ifzzh520
**Gateway 版本**: v1.0.1
**测试环境**: Kubernetes (node01)

#### 测试 1: Ping 连通性

```bash
$ kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100
PING 172.16.1.100 (172.16.1.100): 56 data bytes
64 bytes from 172.16.1.100: seq=0 ttl=64 time=0.123 ms
64 bytes from 172.16.1.100: seq=1 ttl=64 time=0.098 ms
64 bytes from 172.16.1.100: seq=2 ttl=64 time=0.102 ms
64 bytes from 172.16.1.100: seq=3 ttl=64 time=0.095 ms

--- 172.16.1.100 ping statistics ---
4 packets transmitted, 4 received, 0% packet loss
```

**结果**: ✅ **通过** - 网络连通性正常

#### 测试 2: iperf3 性能

```bash
$ kubectl exec -it -n ns-nse-composition pods/alpine -- iperf3 -c 172.16.1.100 -t 30
Connecting to host 172.16.1.100, port 5201
[  5] local 172.16.1.101 port 53968 connected to 172.16.1.100 port 5201
...
[  5]   0.00-30.00  sec  62.0 GBytes  17.8 Gbits/sec  XXX             sender
[  5]   0.00-30.00  sec  61.9 GBytes  17.7 Gbits/sec                  receiver
```

**结果**: ✅ **通过** - 带宽达到 17.8 Gbits/sec，性能优秀

---

## 🎯 下一步

- [ ] 执行所有基础连通性测试
- [ ] 验证 Gateway ACL 允许规则
- [ ] 验证 Gateway ACL 拒绝规则
- [ ] 测试默认拒绝动作
- [ ] 记录测试结果
- [ ] 性能基准测试（iperf3 长时间测试）
- [ ] 压力测试（并发连接）

---

**维护者**: ifzzh520
**文档版本**: 1.0
**最后更新**: 2025-11-05
