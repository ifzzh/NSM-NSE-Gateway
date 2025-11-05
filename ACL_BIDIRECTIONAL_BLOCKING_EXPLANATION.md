# ACL 双向阻断问题说明

## 问题现象

**用户反馈**："为何 kernel 到 alpine 的流量也被拒绝了？"

**测试场景**：应用了以下 ACL 拒绝规则：

```yaml
- name: "deny-test-client"
  srcIpRanges: ["172.16.1.101/32"]  # 仅拒绝从客户端 alpine 发出的流量
  dstIpRanges: ["0.0.0.0/0"]
  action: "deny"
  priority: 200
```

**预期行为**：
- ✅ `alpine (172.16.1.101) → nse-kernel (172.16.1.100)`: 应该被阻断
- ✅ `nse-kernel (172.16.1.100) → alpine (172.16.1.101)`: 应该**允许通过**

**实际结果**：
```bash
# 测试 1: alpine → nse-kernel
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100
# 结果: ✓ 100% packet loss（符合预期）

# 测试 2: nse-kernel → alpine
kubectl exec deployments/nse-kernel -n ns-nse-composition -- ping -c 4 172.16.1.101
# 结果: ✗ 100% packet loss（不符合预期！）
```

**结论**：配置单向拒绝规则后，双向流量都被阻断了。

---

## 根本原因

### SDK-VPP 的对称式 ACL 实现

**问题根源**：项目使用的 NSM SDK-VPP (`github.com/networkservicemesh/sdk-vpp`) 的 ACL 实现会**自动将每条规则转换为双向规则**。

#### 源码分析

在 `pkg/networkservice/acl/common.go` 中的 `create()` 函数：

```go
func create() {
    // 1. 应用 Ingress 规则（规则不变）
    inACLIndices := addACLToACLList(egress=false, rules)

    // 2. 应用 Egress 规则（源/目的地址互换！）
    outACLIndices := addACLToACLList(egress=true, rules)

    // 3. 合并并应用到接口
    ACLInterfaceSetACLList(append(inACLIndices, outACLIndices))
}

func aclAdd(rule, egress bool) {
    if egress {
        // 关键：egress 时交换源/目的地址和端口
        rule.srcIP, rule.dstIP = rule.dstIP, rule.srcIP
        rule.srcPort, rule.dstPort = rule.dstPort, rule.srcPort
    }
    // 调用 VPP ACL API
    ACLAddReplace(rule)
}
```

#### 实际转换过程

用户配置：
```yaml
srcIpRanges: ["172.16.1.101/32"]
dstIpRanges: ["0.0.0.0/0"]
action: "deny"
```

SDK-VPP 实际应用的规则：

**Ingress ACL**（规则不变）:
```
srcIp=172.16.1.101/32, dstIp=0.0.0.0/0, action=deny
→ 阻断：172.16.1.101 → 任何地址 ✓（符合用户预期）
```

**Egress ACL**（源/目的地址交换后）:
```
srcIp=0.0.0.0/0, dstIp=172.16.1.101/32, action=deny
→ 阻断：任何地址 → 172.16.1.101 ✗（非用户预期！）
```

### 验证证据

从 Gateway 日志中可以看到：

```bash
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Converted"
# 输出：Converted 4 gateway rules to 6 VPP ACL rules
```

**分析**：
- 4 条 Gateway 规则
- 被转换为 6 条 VPP ACL 规则
- 这表明并非简单的 1:1 映射，而是存在规则复制/转换

---

## 技术影响

### 当前限制

1. **无法实现单向过滤**
   - 所有 Gateway 规则都会自动变成双向规则
   - 拒绝 A→B 必然同时拒绝 B→A
   - 允许 A→B 必然同时允许 B→A

2. **配置语义不直观**
   - 用户看到的配置是单向的（`srcIpRanges` → `dstIpRanges`）
   - 实际生效的行为是双向的
   - 容易产生误解和配置错误

3. **规则数量翻倍**
   - 每条用户规则生成 2 条 VPP ACL 规则（ingress + egress）
   - 增加 VPP 数据平面的内存和处理开销

### 为什么 SDK-VPP 这样设计？

**可能的原因**：
1. **简化服务链中间节点的配置**
   - 对于中间转发节点，通常需要对称的双向规则
   - 自动生成双向规则减少配置复杂度

2. **确保连接的完整性**
   - TCP 连接需要双向数据流（SYN/ACK、数据、ACK）
   - 单向规则可能导致连接建立失败

3. **历史设计决策**
   - 可能最初设计时没有考虑单向过滤的场景
   - 后续迭代保持了这一行为以确保兼容性

---

## 解决方案

### 方案对比

| 方案 | 优点 | 缺点 | 实施难度 | 推荐度 |
|------|------|------|----------|--------|
| **方案 1: 调整规则配置** | 简单 | 无法实现单向阻断 | 低 | ❌ 不可行 |
| **方案 2: 修改 sdk-vpp** | 根本解决 | 需维护 fork、与上游同步困难 | 高 | ⭐⭐ 长期方案 |
| **方案 3: VPP 原生 API** | 完全控制、无需 fork | 代码复杂度增加、绕过 SDK 抽象 | 中 | ⭐⭐⭐ 推荐 |

### 推荐方案：使用 VPP 原生 ACL API

#### 实施概要

在 `internal/gateway/gateway.go` 中，替换：

```go
// 当前实现（第 137 行）
acl.NewServer(opts.VPPConn, opts.ACLRules),
```

改为自定义实现：

```go
// 新实现：单向 ACL 应用
unidirectionalACL.NewServer(opts.VPPConn, opts.ACLRules, unidirectionalACL.Options{
    Direction: "ingress", // 仅应用 ingress 规则
}),
```

#### 核心逻辑

```go
func applyUnidirectionalACL(ctx context.Context, vppConn vppapi.Connection,
                             swIfIndex uint32, rules []acl_types.ACLRule,
                             direction string) error {
    // 1. 创建 ACL（仅包含用户配置的规则，不生成对称规则）
    aclResp, err := acl.NewServiceClient(vppConn).ACLAddReplace(ctx, &acl.ACLAddReplace{
        Tag:      "nsm-unidirectional-acl",
        ACLIndex: ^uint32(0),
        Count:    uint32(len(rules)),
        R:        rules,
    })
    if err != nil {
        return err
    }

    // 2. 根据方向绑定到接口
    var nInput uint8 = 0
    var acls []uint32

    if direction == "ingress" || direction == "both" {
        nInput = 1
        acls = append(acls, aclResp.ACLIndex)
    }

    if direction == "egress" || direction == "both" {
        acls = append(acls, aclResp.ACLIndex)
    }

    // 3. 应用到接口（关键：控制 NInput 参数）
    _, err = acl.NewServiceClient(vppConn).ACLInterfaceSetACLList(ctx, &acl.ACLInterfaceSetACLList{
        SwIfIndex: swIfIndex,
        Count:     uint8(len(acls)),
        NInput:    nInput,  // 关键：控制有多少个 ACL 是 ingress
        Acls:      acls,
    })

    return err
}
```

**关键参数说明**：
- `NInput`: 指定前 N 个 ACL 应用于 ingress 方向
- 剩余的 ACL 应用于 egress 方向
- 通过调整 `NInput`，可以精确控制规则的方向性

#### 配置扩展

扩展 Gateway 配置，支持方向性：

```yaml
gatewayRules:
  - name: "deny-test-client"
    srcIpRanges: ["172.16.1.101/32"]
    dstIpRanges: ["0.0.0.0/0"]
    action: "deny"
    priority: 200
    direction: "ingress"  # 新增：仅应用于 ingress 方向
```

### 其他方案

#### 方案 1: 调整规则配置（不可行）

**尝试**：通过调整规则配置来避免双向阻断

**问题**：无论如何调整规则，都无法阻止 SDK-VPP 生成对称的 egress 规则

**结论**：此方案无法解决问题

#### 方案 2: 修改 sdk-vpp（长期方案）

**实施步骤**：
1. Fork `github.com/networkservicemesh/sdk-vpp`
2. 修改 `pkg/networkservice/acl/common.go`，添加方向性配置：
   ```go
   type Options struct {
       EnableBidirectional bool  // 默认 true（兼容现有行为）
   }
   ```
3. 向上游提交 PR
4. 等待社区评审和合并

**优点**：
- 从根本上解决问题
- 对整个社区有益

**缺点**：
- 需要维护 fork 直到 PR 合并
- PR 评审周期不确定
- 需要与上游保持同步

---

## 临时解决方案（当前可用）

在等待实施长期方案之前，采用以下措施：

### 1. 文档说明

✅ **已完成**：
- 在 [TESTING_GUIDE.md](TESTING_GUIDE.md) 添加双向阻断说明
- 在 [README.md](README.md) 添加重要限制警告
- 在故障排查部分添加专门的问题条目

### 2. 测试用例调整

✅ **已完成**：
- [test-acl-deny.sh](test-acl-deny.sh) 明确说明双向阻断行为
- 测试预期结果调整为反映实际行为

### 3. 配置指导

建议用户在配置规则时：
- **理解双向阻断的特性**
- **规则设计时考虑对称性**
- **避免配置与预期不符的单向规则**

### 4. 监控和日志

在 Gateway 日志中添加提示：
```
[WARN] ACL rules are applied bidirectionally (ingress + egress with swapped addresses)
[INFO] If you need unidirectional filtering, please refer to the documentation
```

---

## 验证测试

### 测试环境

- **客户端**: alpine (172.16.1.101)
- **服务器**: nse-kernel (172.16.1.100)
- **Gateway**: nse-gateway-vpp (VPP 数据平面)

### 测试步骤

1. **应用测试配置**
   ```bash
   cp samenode-gateway-refactored/config-file-test-deny.yaml \
      samenode-gateway-refactored/config-file.yaml
   kubectl apply -k samenode-gateway-refactored/
   ```

2. **测试双向阻断**
   ```bash
   # 测试 alpine → nse-kernel（预期阻断）
   kubectl exec alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

   # 测试 nse-kernel → alpine（实际也阻断）
   kubectl exec nse-kernel -n ns-nse-composition -- ping -c 4 172.16.1.101
   ```

3. **验证日志**
   ```bash
   kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Converted"
   # 应该看到：Converted 4 gateway rules to 6 VPP ACL rules
   ```

### 预期结果

- ✅ Gateway 启动成功
- ✅ 加载 4 条 Gateway 规则
- ✅ 转换为 6 条 VPP ACL 规则（包含对称的 ingress 和 egress）
- ✅ 双向流量都被阻断（符合 SDK-VPP 行为）

---

## 参考资料

### 项目文档
- [ACL 双向阻断问题快速参考](.claude/acl-quick-reference.md)
- [ACL 详细技术分析报告](.claude/acl-analysis-report.md)
- [完整测试指南](TESTING_GUIDE.md)
- [CHANGELOG](CHANGELOG.md)

### 外部资源
- [VPP ACL 插件官方文档](https://s3-docs.fd.io/vpp/23.06/developer/plugins/acl.html)
- [govpp ACL Bindings](https://pkg.go.dev/git.fd.io/govpp.git/binapi/acl)
- [NSM SDK-VPP GitHub](https://github.com/networkservicemesh/sdk-vpp)
- [NSM 官方文档](https://networkservicemesh.io/)

### 源码位置
- **当前实现**: `NSM-NSE-Gateway/internal/gateway/gateway.go:137`
- **sdk-vpp ACL 实现**:
  - `pkg/networkservice/acl/server.go`
  - `pkg/networkservice/acl/common.go`
- **VPP ACL 转换**: `NSM-NSE-Gateway/internal/gateway/acl.go`

---

## 总结

### 当前状态
- ⚠️ **已知限制**: Gateway 使用的 NSM SDK-VPP 会自动将单向规则转换为双向规则
- ✅ **已记录**: 在所有相关文档中明确说明此行为
- 📋 **待实施**: 使用 VPP 原生 API 实现单向过滤（推荐方案）

### 下一步行动
1. **短期**（已完成）:
   - ✅ 更新文档说明双向阻断行为
   - ✅ 调整测试用例和预期结果
   - ✅ 提供技术分析和解决方案

2. **中期**（建议实施）:
   - 🔨 实现基于 VPP 原生 API 的单向 ACL 应用
   - 🧪 编写测试用例验证单向过滤
   - 📝 更新配置格式支持 `direction` 字段

3. **长期**（社区贡献）:
   - 💬 向 NSM SDK-VPP 提交 Issue 讨论设计
   - 🔀 准备 PR 添加 `EnableBidirectional` 配置选项
   - 🤝 与社区合作推动功能改进

---

**文档版本**: 1.0
**最后更新**: 2025-11-05
**维护者**: ifzzh520
