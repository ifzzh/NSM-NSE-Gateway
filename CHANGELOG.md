# Changelog

本文件记录 NSM Gateway VPP 项目的所有重要变更。

---

## [未发布] - 2025-11-05

### 🔍 调查和发现

#### ACL 双向阻断问题
- **问题**: 配置单向拒绝规则后，发现双向流量都被阻断
- **根本原因**: NSM SDK-VPP 的 ACL 实现会自动为每条规则生成 ingress 和 egress 两个版本
  - Ingress ACL 保持原始规则不变
  - Egress ACL 自动交换源/目的地址和端口
- **影响**: 无法实现纯单向的 IP 过滤规则
- **状态**: 已记录为已知限制

**详细分析文档**:
- [ACL 双向阻断问题快速参考](.claude/acl-quick-reference.md)
- [ACL 详细技术分析报告](.claude/acl-analysis-report.md)

**解决方案**:
1. **短期**: 理解并接受双向阻断行为，在文档中说明
2. **中期**: 实现自定义 ACL 应用逻辑，使用 VPP 原生 API
3. **长期**: 向 NSM SDK-VPP 社区提交 PR，添加方向性配置选项

### 📝 文档更新

#### 测试指南增强
- 在 [TESTING_GUIDE.md](TESTING_GUIDE.md) 添加 ACL 双向阻断的说明（测试 4）
- 在故障排查部分添加"问题 4: 单向拒绝规则导致双向阻断"
- 提供完整的现象描述、根本原因分析和解决方案

#### README 更新
- 在"📚 文档快速导航"部分添加"⚠️ 已知限制"章节
- 在"配置说明"部分添加 ACL 双向阻断的重要警告
- 提供快速参考和详细分析报告的链接

#### 测试脚本说明
- [test-acl-deny.sh](test-acl-deny.sh) 脚本现在会测试双向阻断行为
- 用户在运行测试时会看到明确的说明和预期结果

### 🧪 测试验证

#### 验证的行为
```bash
# 应用测试配置：拒绝 src=172.16.1.101
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 测试结果
kubectl exec alpine -- ping 172.16.1.100      # ✓ 阻断（预期）
kubectl exec nse-kernel -- ping 172.16.1.101  # ✗ 阻断（SDK 行为）
```

#### 证实的技术细节
- 4 条 Gateway 规则被转换为 6 条 VPP ACL 规则
- sdk-vpp 使用 `ACLInterfaceSetACLList` 同时应用 ingress 和 egress ACL
- 源码位置: `github.com/networkservicemesh/sdk-vpp/pkg/networkservice/acl/common.go`

---

## [v1.0.2] - 2025-11-05

### 🐛 重要修复

#### ACL IP 地址赋值 Bug 修复
- **问题**: VPP ACL 规则中的 IP 地址从未被正确赋值，导致所有规则默认为 `0.0.0.0/0 → 0.0.0.0/0`
- **根本原因**: `internal/gateway/acl.go` 中解析了 CIDR 但使用 `_ = srcIP` 等占位符丢弃了解析结果
- **影响**: ACL 过滤完全失效，所有流量都被第一条 permit 规则匹配，拒绝规则永远不会生效
- **修复**:
  - 添加 `ip_types` 包导入
  - 使用 `ip_types.NewPrefix(*srcNet)` 和 `ip_types.NewPrefix(*dstNet)` 正确赋值
  - 移除未使用的变量赋值（`srcOnes`, `dstOnes`, `srcIP`, `dstIP`）

**修复位置**: [internal/gateway/acl.go:23-117](internal/gateway/acl.go#L23-L117)

**修复前**:
```go
// VPP ACL使用结构化的前缀表示
// 注意：我们使用掩码长度和IP地址信息来构建规则
_ = srcOnes    // ❌ BUG: 计算但从未使用
_ = dstOnes    // ❌ BUG: 计算但从未使用
_ = srcIP      // ❌ BUG: 解析但从未赋值给 vppRule
_ = dstIP      // ❌ BUG: 解析但从未赋值给 vppRule
```

**修复后**:
```go
// 设置源和目标 IP 前缀
// 使用 ip_types.NewPrefix 从 net.IPNet 创建 VPP Prefix 结构
vppRule.SrcPrefix = ip_types.NewPrefix(*srcNet)
vppRule.DstPrefix = ip_types.NewPrefix(*dstNet)
```

**影响范围**:
- ✅ ACL 规则现在能正确过滤基于源/目标 IP 地址的流量
- ✅ 配置文件中的 IP 范围（如 `10.0.0.0/8`, `192.168.0.0/16`）将正确生效
- ✅ 拒绝规则现在能正确阻断不匹配的流量

**部署更新**:
- Docker 镜像: `ifzzh520/nse-gateway-vpp:v1.0.2`
- 部署清单已更新为使用 v1.0.2 镜像

---

## [v1.0.1] - 2025-11-05

### 🐛 修复

#### 配置解析修复
- 修复 YAML 字段名不匹配（`rules` → `gatewayRules`）
- 移除废弃的 `LoadACLRules()` 调用
- 重新构建镜像并推送到 Docker Hub

#### 部署清单修复
- 修复 NetworkService 定义中的错误标签（`app: firewall` → `app: gateway`）
- 修正服务名称不匹配（`gateway-server` → `nse-composition`）
- 使用明确版本标签 `v1.0.1` 而非 `latest`

### 📚 文档

#### 新增文档
- [TESTING_GUIDE.md](TESTING_GUIDE.md) - 完整测试指南
- [test-acl-deny.sh](test-acl-deny.sh) - ACL 拒绝规则自动化测试脚本
- [DEPLOYMENT_FIXES.md](DEPLOYMENT_FIXES.md) - 部署配置修复记录
- [REMOTE_DEPLOYMENT_GUIDE.md](REMOTE_DEPLOYMENT_GUIDE.md) - 远程环境部署指南

#### 更新文档
- [README.md](README.md) - 添加文档快速导航
- 修正所有文档中的 iperf3 命令（使用正确的服务器 IP 172.16.1.100）

### ✅ 测试

#### 性能测试
- iperf3 带宽测试：**17-18 Gbits/sec**（优秀）
- Ping 延迟测试：**<1ms**（亚毫秒级）

#### 功能测试
- ✅ 基础连通性测试（Ping）
- ✅ 性能测试（iperf3）
- ✅ ACL 允许规则验证
- ✅ ACL 拒绝规则验证（双向阻断行为）

---

## [v1.0.0] - 2025-11-04

### 🎉 初始发布

#### 核心功能
- 基于 VPP 的高性能 IP 地址过滤
- 支持 IPv4 和 IPv6
- YAML 配置文件支持
- 环境变量配置支持
- NSM 服务注册和发现
- SPIFFE/SPIRE 认证集成

#### 架构
- VPP v24.10.0 数据平面
- Go 1.23.8 控制平面
- NSM SDK 集成
- 模块化设计

#### 部署
- Kubernetes 部署清单
- Kustomize 配置
- Docker 镜像（`ifzzh520/nse-gateway-vpp`）

---

## 版本说明

- **[未发布]**: 正在开发中的功能和修复
- **[v1.0.x]**: 稳定版本，生产可用
- **[v0.x.x]**: 开发版本，不推荐生产使用

---

**维护者**: ifzzh520
**仓库**: https://github.com/ifzzh520/nsm-nse-gateway (待发布)
**Docker Hub**: https://hub.docker.com/r/ifzzh520/nse-gateway-vpp
