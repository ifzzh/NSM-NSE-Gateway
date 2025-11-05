# 快速修复指南 - ACL 测试环境配置

**目标**: 修复测试环境中 ACL 配置与实际 IP 地址不匹配的问题

---

## 🎯 问题总结

**好消息**: ✅ v1.0.2 的 ACL IP 地址赋值修复**完全成功**！ACL 功能正常工作。

**需要调整**: 测试配置文件中的 IP 范围需要包含 `172.16.0.0/12`（RFC 1918 私有地址范围），以匹配测试环境的实际 IP 地址 (`172.16.1.101` 和 `172.16.1.100`)。

---

## 🚀 快速修复步骤

### 步骤 1: 修改配置文件

```bash
cd /home/ifzzh/Project/nsm-app-20251105/NSM-NSE-Gateway/samenode-gateway-refactored
vi config-file.yaml
```

**修改内容**（在第 14 行后添加）：

```yaml
        gatewayRules:
          - name: "allow-internal-network"
            srcIpRanges:
              - "10.0.0.0/8"
              - "172.16.0.0/12"      ← 添加此行
              - "192.168.0.0/16"
            dstIpRanges:
              - "0.0.0.0/0"
            action: "permit"
            priority: 100
          - name: "deny-external"
            srcIpRanges:
              - "0.0.0.0/0"
            dstIpRanges:
              - "0.0.0.0/0"
            action: "deny"
            priority: 10
```

### 步骤 2: 重新部署

```bash
# 删除旧部署
kubectl delete -k .

# 等待资源清理完成
sleep 5

# 应用新配置
kubectl apply -k .
```

### 步骤 3: 等待 Pod 就绪

```bash
watch kubectl get pod -n ns-nse-composition -o wide
# 等待所有 Pod 状态变为 Running
```

### 步骤 4: 验证 ACL 规则

```bash
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl show acl-plugin acl index 1
```

**预期输出**（应该看到 `172.16.0.0/12`）：

```
acl-index 1 count 4 tag {nsm-acl-from-config-...}
  0: ipv4 permit src 10.0.0.0/8 dst 0.0.0.0/0 proto 0 sport 0-65535 dport 0-65535
  1: ipv4 permit src 172.16.0.0/12 dst 0.0.0.0/0 proto 0 sport 0-65535 dport 0-65535  ← ✅ 新增
  2: ipv4 permit src 192.168.0.0/16 dst 0.0.0.0/0 proto 0 sport 0-65535 dport 0-65535
  3: ipv4 deny src 0.0.0.0/0 dst 0.0.0.0/0 proto 0 sport 0-65535 dport 0-65535
  applied inbound on sw_if_index: 2
  applied outbound on sw_if_index: 2
```

### 步骤 5: 测试连通性

```bash
# 测试 1: alpine → nse-kernel
kubectl exec -n ns-nse-composition pod/alpine -- ping -c 4 172.16.1.100
```

**预期结果**：
```
PING 172.16.1.100 (172.16.1.100): 56 data bytes
64 bytes from 172.16.1.100: seq=0 ttl=64 time=0.123 ms
64 bytes from 172.16.1.100: seq=1 ttl=64 time=0.089 ms
64 bytes from 172.16.1.100: seq=2 ttl=64 time=0.091 ms
64 bytes from 172.16.1.100: seq=3 ttl=64 time=0.087 ms

--- 172.16.1.100 ping statistics ---
4 packets transmitted, 4 packets received, 0% packet loss  ← ✅ 成功！
```

```bash
# 测试 2: nse-kernel → alpine
kubectl exec -n ns-nse-composition deploy/nse-kernel -- ping -c 4 172.16.1.101
```

**预期结果**：
```
PING 172.16.1.101 (172.16.1.101): 56 data bytes
64 bytes from 172.16.1.101: seq=0 ttl=64 time=0.128 ms
64 bytes from 172.16.1.101: seq=1 ttl=64 time=0.092 ms
64 bytes from 172.16.1.101: seq=2 ttl=64 time=0.094 ms
64 bytes from 172.16.1.101: seq=3 ttl=64 time=0.089 ms

--- 172.16.1.101 ping statistics ---
4 packets transmitted, 4 packets received, 0% packet loss  ← ✅ 成功！
```

### 步骤 6: 检查接口统计

```bash
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl show interface
```

**预期结果**（drops 应该为 0 或远小于 rx packets）：

```
              Name               Idx    State  MTU     Counter          Count
memif3191169170/0                 2      up    9000    rx packets          8
                                                       rx bytes          672
                                                       tx packets          8  ← ✅ 有发送
                                                       tx bytes          672
                                                       drops               0  ← ✅ 无丢包
```

---

## 📊 验证清单

**完成以下所有检查**：

- [ ] 配置文件包含 `172.16.0.0/12`
- [ ] VPP ACL 规则显示 `permit src 172.16.0.0/12`
- [ ] alpine → nse-kernel ping 成功（0% packet loss）
- [ ] nse-kernel → alpine ping 成功（0% packet loss）
- [ ] VPP 接口 drops 为 0 或远小于 rx packets
- [ ] ACL 绑定到 `sw_if_index 2`（input 和 output）

---

## 🎉 成功标志

如果以上所有检查都通过，说明：

1. ✅ **v1.0.2 的 ACL IP 地址赋值修复完全成功**
2. ✅ **ACL 功能正常工作**
3. ✅ **配置已正确调整以匹配测试环境**
4. ✅ **流量过滤按预期工作**（允许内网，拒绝外网）

---

## 🐛 故障排查

### 问题 1: Ping 仍然失败（100% packet loss）

**可能原因**：
- ACL 规则未更新（仍然缺少 `172.16.0.0/12`）
- Pod 未完全重启

**解决方法**：

```bash
# 1. 确认 ConfigMap 已更新
kubectl get cm gateway-config-file -n ns-nse-composition -o yaml | grep "172.16.0.0/12"
# 应该看到新的 IP 范围

# 2. 强制重启 Gateway Pod
kubectl delete pod -n ns-nse-composition -l app=nse-gateway-vpp

# 3. 等待 Pod 重新启动
kubectl wait --for=condition=ready pod -l app=nse-gateway-vpp -n ns-nse-composition --timeout=60s

# 4. 重新验证 ACL 规则
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl show acl-plugin acl index 1
```

### 问题 2: VPP ACL 输出中看不到 `172.16.0.0/12`

**可能原因**：
- 配置文件未正确保存
- YAML 格式错误

**解决方法**：

```bash
# 1. 检查配置文件语法
kubectl apply -k . --dry-run=client

# 2. 查看实际应用的配置
kubectl get cm gateway-config-file -n ns-nse-composition -o yaml

# 3. 如果配置错误，修正后重新应用
vi config-file.yaml
kubectl apply -k .
```

### 问题 3: 接口仍然有 drops

**可能原因**：
- 历史统计数据未清零
- 其他 ACL 规则匹配失败

**解决方法**：

```bash
# 1. 清零接口统计
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl clear interfaces

# 2. 重新测试 ping
kubectl exec -n ns-nse-composition pod/alpine -- ping -c 4 172.16.1.100

# 3. 检查新的统计数据
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl show interface
# 现在的 drops 应该为 0
```

---

## 📚 相关文档

- [.claude/acl-config-mismatch-analysis.md](.claude/acl-config-mismatch-analysis.md) - 详细问题分析
- [CHANGELOG.md](CHANGELOG.md) - v1.0.2 修复记录
- [internal/gateway/acl.go](internal/gateway/acl.go) - ACL 实现代码
- [TESTING_GUIDE.md](TESTING_GUIDE.md) - 完整测试指南

---

**文档版本**: 1.0
**最后更新**: 2025-11-05
**维护者**: ifzzh520
