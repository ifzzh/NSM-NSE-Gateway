# NSM Gateway VPP - 基于 IP 地址的网关过滤器

[![Docker Hub](https://img.shields.io/badge/docker-ifzzh520%2Fnse--gateway--vpp-blue)](https://hub.docker.com/r/ifzzh520/nse-gateway-vpp)
[![Go Version](https://img.shields.io/badge/Go-1.23.8-blue.svg)](https://go.dev/)
[![VPP](https://img.shields.io/badge/VPP-v24.10.0-green.svg)](https://fd.io/)
[![NSM](https://img.shields.io/badge/NSM-Compatible-orange.svg)](https://networkservicemesh.io/)

**NSM Gateway VPP** 是一个基于 [Network Service Mesh (NSM)](https://networkservicemesh.io/) 的高性能网关组件，使用 [VPP (Vector Packet Processing)](https://fd.io/) 数据平面实现**纯 IP 地址过滤**功能。

---

## 📋 项目概述

Gateway 组件提供基于源/目标 IP 地址的流量过滤能力，无需指定协议号或端口号，简化网关配置和管理：

- ✅ **纯 IP 过滤**: 仅基于源/目标 IP 地址过滤流量（无协议号/端口号依赖）
- ✅ **高性能**: VPP 数据平面提供亚毫秒级数据包处理延迟（<1ms）
- ✅ **IPv4/IPv6 支持**: 完整支持 IPv4 和 IPv6 地址及 CIDR 网段
- ✅ **灵活配置**: 支持 YAML 配置文件和环境变量
- ✅ **NSM 原生**: 完全兼容 NSM 服务注册、gRPC、SPIFFE/SPIRE 认证

---

## 🏗️ 项目结构

```
NSM-NSE-Gateway/
├── cmd/                          # 应用程序入口点
│   └── main.go                   # Gateway 应用主入口
├── internal/                     # 应用特定逻辑
│   ├── imports/                  # 导入声明
│   └── gateway/                  # Gateway 端点实现
│       ├── gateway.go            # Gateway 核心逻辑
│       ├── acl.go                # VPP ACL 规则转换
│       └── server.go             # NSM 服务器实现
├── pkg/                          # 通用 NSM 模块（可复用）
│   ├── config/                   # 配置管理（YAML/环境变量）
│   │   └── config.go             # GatewayConfig、GatewayRule
│   ├── vpp/                      # VPP 连接和管理
│   ├── server/                   # NSM 服务器基础设施
│   ├── registry/                 # NSM 服务注册
│   └── lifecycle/                # 生命周期管理（信号、日志）
├── samenode-gateway-refactored/  # 测试部署清单（Kubernetes）
│   ├── kustomization.yaml        # Kustomize 配置
│   ├── config-file.yaml          # Gateway 配置 ConfigMap
│   ├── nse-gateway/              # Gateway 部署资源
│   └── README.md                 # 测试环境说明
├── docs/                         # 文档
│   ├── migration-guide.md        # 从 Firewall 迁移到 Gateway
│   └── configuration.md          # 配置参考文档
├── QUICK_DEPLOY.md               # 快速部署指南
├── REMOTE_DEPLOYMENT_GUIDE.md    # 完整远程部署指南
├── DEPLOYMENT_FIXES.md           # 部署修复记录
├── TESTING_GUIDE.md              # 完整测试指南（包含 ACL 规则验证）⭐
└── test-acl-deny.sh              # ACL 拒绝规则自动化测试脚本
├── Dockerfile                    # Docker 镜像构建文件
├── go.mod                        # Go 模块依赖
├── go.sum
└── README.md                     # 本文件
```

---

## 📚 文档快速导航

### 🚀 部署指南
- **[QUICK_DEPLOY.md](QUICK_DEPLOY.md)** - 3 分钟快速部署
- **[REMOTE_DEPLOYMENT_GUIDE.md](REMOTE_DEPLOYMENT_GUIDE.md)** - 完整远程环境部署指南

### 🧪 测试指南
- **[TESTING_GUIDE.md](TESTING_GUIDE.md)** ⭐ **推荐** - 完整测试指南
  - 基础连通性测试（Ping, iperf3）
  - Gateway ACL 规则验证
  - IP 过滤规则测试场景
- **[test-acl-deny.sh](test-acl-deny.sh)** - ACL 拒绝规则自动化测试脚本

### 🛠️ 运维指南
- **[DEPLOYMENT_FIXES.md](DEPLOYMENT_FIXES.md)** - 部署配置修复记录
  - 配置解析 Bug 修复
  - NetworkService 标签修复
  - 镜像版本管理优化
  - 服务名称不匹配修复

### ⚠️ 已知限制
- **[.claude/acl-quick-reference.md](.claude/acl-quick-reference.md)** - ACL 双向阻断问题快速参考
  - **问题**: 单向拒绝规则导致双向阻断
  - **原因**: NSM SDK-VPP 自动生成对称规则（ingress + egress）
  - **解决方案**: 3 种可选方案对比和实施指南
- **[.claude/acl-analysis-report.md](.claude/acl-analysis-report.md)** - 详细技术分析报告
  - 源码级别的深度分析
  - VPP ACL API 使用详解
  - 实施建议和测试验证

---

## 🚀 快速开始

### 前置要求

- **Kubernetes 集群** (v1.20+)
- **NSM 基础设施**已部署（NSM 管理平面 + SPIRE）
- **kubectl** 命令行工具
- **Docker** (用于镜像构建和推送)

### 部署网关（Kubernetes）

1. **部署测试环境**：

```bash
# 应用 Kustomize 配置部署网关和测试环境
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/
```

2. **验证部署**：

```bash
# 检查 Pod 状态
kubectl get pod -n ns-nse-composition -o wide

# 等待 Pod 就绪
kubectl wait --for=condition=ready --timeout=5m pod -l app=alpine -n ns-nse-composition
kubectl wait --for=condition=ready --timeout=1m pod -l app=nse-kernel -n ns-nse-composition
```

3. **测试网络连通性**：

```bash
# 测试内部网络通信（应该成功，符合网关规则）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 性能测试 (iperf3) - 预期带宽 17-18 Gbits/sec
# 终端 1: 启动服务器
kubectl exec -it -n ns-nse-composition deployment/nse-kernel -- iperf3 -s
# 终端 2: 运行客户端（使用服务器 IP 172.16.1.100）
kubectl exec -it -n ns-nse-composition pods/alpine -- iperf3 -c 172.16.1.100 -t 30

# 检查网关日志验证 IP 过滤规则生效
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -i "gateway"
```

### 本地编译（可选）

```bash
# 进入 Gateway 目录
cd NSM-NSE-Gateway

# 编译二进制文件
go mod tidy
go build -o bin/gateway ./cmd

# 运行测试
go test -v ./...
```

### Docker 镜像构建

```bash
# 构建 Docker 镜像
docker build -t ifzzh520/nse-gateway-vpp:v1.0.0 .

# 推送到 Docker Hub
docker push ifzzh520/nse-gateway-vpp:v1.0.0
docker tag ifzzh520/nse-gateway-vpp:v1.0.0 ifzzh520/nse-gateway-vpp:latest
docker push ifzzh520/nse-gateway-vpp:latest
```

---

## ⚙️ 配置说明

### YAML 配置文件（推荐）

创建 `gateway-config.yaml` 配置文件：

```yaml
serviceName: "gateway-server"
defaultAction: "deny"  # 默认动作：permit 或 deny
logLevel: "INFO"       # 日志级别：DEBUG, INFO, WARN, ERROR
gatewayRules:
  - name: "allow-internal-network"
    srcIpRanges:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
    dstIpRanges:
      - "0.0.0.0/0"  # 允许访问任意目标
    action: "permit"
    priority: 100     # 优先级（数值越大优先级越高）

  - name: "allow-specific-subnet"
    srcIpRanges:
      - "172.16.1.0/24"
    dstIpRanges:
      - "172.16.1.0/24"
    action: "permit"
    priority: 90

  - name: "deny-external"
    srcIpRanges:
      - "0.0.0.0/0"  # 匹配所有源
    dstIpRanges:
      - "0.0.0.0/0"  # 匹配所有目标
    action: "deny"
    priority: 10      # 最低优先级（兜底规则）
```

**字段说明**：

- `serviceName`: NSM 服务名称（用于服务注册）
- `defaultAction`: 默认动作（`permit` 或 `deny`），当没有规则匹配时使用
- `logLevel`: 日志级别（`DEBUG`、`INFO`、`WARN`、`ERROR`）
- `gatewayRules`: IP 过滤规则列表
  - `name`: 规则名称（用于日志和调试）
  - `srcIpRanges`: 源 IP 地址范围列表（支持 CIDR 表示法）
  - `dstIpRanges`: 目标 IP 地址范围列表（支持 CIDR 表示法）
  - `action`: 动作（`permit` 允许，`deny` 拒绝）
  - `priority`: 优先级（数值越大优先级越高，第一个匹配的规则生效）

⚠️ **重要限制**：当前版本使用 NSM SDK-VPP 的 ACL 实现，该实现会**自动将所有规则转换为双向规则**（同时应用 ingress 和 egress，且 egress 时交换源/目的地址）。这意味着：
- 配置拒绝 `src=A → dst=B` 时，实际会同时阻断 `A → B` 和 `B → A`
- 无法实现纯单向的过滤规则
- 详细说明和解决方案请参考 [ACL 双向阻断问题](.claude/acl-quick-reference.md)

### 环境变量配置

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `GATEWAY_SERVICE_NAME` | `gateway-server` | NSM 服务名称 |
| `GATEWAY_DEFAULT_ACTION` | `deny` | 默认动作（permit/deny） |
| `GATEWAY_LOG_LEVEL` | `INFO` | 日志级别 |
| `GATEWAY_CONFIG_FILE` | `/etc/gateway/config.yaml` | 配置文件路径 |

**配置优先级**：YAML 配置文件 > 环境变量 > 默认值

---

## 📖 详细文档

- **[迁移指南](./docs/migration-guide.md)**: 从 NSM Firewall 迁移到 Gateway 的完整指南
- **[配置参考](./docs/configuration.md)**: 详细的配置选项、示例和最佳实践
- **[测试环境](./samenode-gateway-refactored/README.md)**: 集成测试环境部署和验证说明

---

## 🏛️ 架构概览

```
┌──────────────────────────────────────────────────┐
│  NSM Gateway VPP                                 │
│                                                  │
│  ┌────────────────┐      ┌──────────────────┐  │
│  │  Gateway       │      │  VPP ACL         │  │
│  │  Logic         │─────▶│  Data Plane      │  │
│  │  (IP Filtering)│      │  (<1ms latency)  │  │
│  └────────────────┘      └──────────────────┘  │
│         │                                        │
│         ▼                                        │
│  ┌────────────────┐      ┌──────────────────┐  │
│  │  NSM SDK       │      │  SPIFFE/SPIRE    │  │
│  │  (gRPC/Conn)   │◀────▶│  (Auth)          │  │
│  └────────────────┘      └──────────────────┘  │
└──────────────────────────────────────────────────┘
          │                        │
          ▼                        ▼
  ┌──────────────┐        ┌──────────────┐
  │ NSM 管理平面  │        │  客户端 Pod  │
  └──────────────┘        └──────────────┘
```

### 核心组件

- **Gateway Logic**: IP 过滤规则处理和 ACL 转换逻辑（`internal/gateway/`）
- **VPP ACL Data Plane**: 高性能数据包过滤引擎（基于 VPP ACL）
- **NSM SDK**: 网络服务注册、连接生命周期管理、gRPC 接口（`pkg/`）
- **SPIFFE/SPIRE**: 服务身份验证和授权

### 数据流

1. **网关启动** → 加载配置 → 注册到 NSM 管理平面
2. **客户端连接** → SPIFFE 身份验证 → 网关接收连接请求
3. **规则转换** → Gateway 规则 → VPP ACL 规则（proto=0, port=0-65535）
4. **流量过滤** → VPP 数据平面执行 ACL 匹配 → 允许/拒绝数据包
5. **连接关闭** → 清理 ACL 规则 → 释放资源

---

## 📊 性能指标

根据设计目标和测试结果：

| 指标 | 目标值 | 说明 |
|------|--------|------|
| **数据包处理延迟** | <1ms | VPP 数据平面亚毫秒级性能 |
| **NSM 服务注册时间** | <100ms | 快速启动和服务发现 |
| **配置加载时间** | <5s | 1000 条规则场景 |
| **并发连接数** | 与 Firewall 基线对等 | 通过 iperf3 测试验证 |

---

## 🆚 与 NSM Firewall 的对比

NSM Gateway VPP 基于 NSM Firewall VPP 重构而来，主要区别：

| 特性 | NSM Firewall | NSM Gateway |
|------|--------------|-------------|
| **过滤依据** | 源/目标 IP + 协议号 + 端口号 | **仅源/目标 IP** |
| **用途** | 精细化防火墙规则 | 纯 IP 级网关控制 |
| **配置复杂度** | 较高（需指定协议和端口） | **较低（仅指定 IP 地址）** |
| **配置示例** | `proto: 6, srcPort: 80` | `srcIpRanges: 10.0.0.0/8` |
| **性能** | 亚毫秒级 | 亚毫秒级（相同） |
| **NSM 兼容性** | 完全兼容 | 完全兼容 |
| **代码库** | `NSM-NSE-Firewall/` | `NSM-NSE-Gateway/`（独立） |

**共存性**：两个组件可以在同一 NSM 环境中并存，根据不同的使用场景选择合适的组件。

---

## 🛠️ 开发和测试

### 本地开发

```bash
# 克隆代码
cd NSM-NSE-Gateway

# 安装依赖
go mod tidy

# 编译
go build -o bin/gateway ./cmd

# 代码格式化
gofmt -w .
golangci-lint run

# 运行单元测试
go test -v ./...
```

### Docker 测试

```bash
# 构建测试镜像
docker build --target test -t gateway-test .

# 运行测试
docker run --privileged --rm gateway-test

# 调试模式（dlv 监听 40000 端口）
docker run --privileged --rm -p 40000:40000 $(docker build -q --target debug .)
```

### 性能测试

```bash
# 部署测试环境
kubectl apply -k samenode-gateway-refactored/

# 安装 iperf3
kubectl exec -it pods/alpine -n ns-nse-composition -- apk add iperf3
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- apk add iperf3

# 启动 iperf3 服务端
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- iperf3 -s

# 启动 iperf3 客户端测试（TCP）
kubectl exec -it pods/alpine -n ns-nse-composition -- iperf3 -c 172.16.1.101 -t 30

# 启动 iperf3 客户端测试（UDP）
kubectl exec -it pods/alpine -n ns-nse-composition -- iperf3 -c 172.16.1.100 -t 30 -u -b 20G
```

---

## 🧰 故障排查

### 网关无法注册到 NSM

**症状**：网关 Pod 启动后无法注册为 NSM 网络服务端点

**排查步骤**：

1. 检查 NSM 管理平面状态：
   ```bash
   kubectl get pod -n nsm-system
   ```

2. 检查 SPIRE Agent 状态：
   ```bash
   kubectl logs -n nsm-system <spire-agent-pod>
   ```

3. 查看网关日志：
   ```bash
   kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp
   ```

### IP 过滤规则不生效

**症状**：流量没有按照预期被允许或阻止

**排查步骤**：

1. 验证配置文件格式：
   ```bash
   kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml
   ```

2. 检查规则优先级（数值越大优先级越高）

3. 查看网关日志中的规则转换记录：
   ```bash
   kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -i "acl"
   ```

### VPP 连接失败

**症状**：网关日志显示无法连接到 VPP 数据平面

**解决方法**：

- 确保容器以特权模式运行（VPP 需要访问共享内存）
- 检查 VPP 进程是否正常启动
- 查看 VPP 日志：`/var/log/vpp/vpp.log`

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

### 贡献原则

1. 遵守项目宪章约束（特别是 Firewall 源代码保护原则）
2. 所有代码必须包含中文注释
3. 新增功能需要添加测试
4. 保持代码风格一致

---

## 📄 许可证

Apache License 2.0 - 详见 [LICENSE](LICENSE)

---

## 🔗 相关链接

- **Docker Hub**: [ifzzh520/nse-gateway-vpp](https://hub.docker.com/r/ifzzh520/nse-gateway-vpp)
- **Network Service Mesh**: [https://networkservicemesh.io/](https://networkservicemesh.io/)
- **VPP (Vector Packet Processing)**: [https://fd.io/](https://fd.io/)
- **SPIFFE/SPIRE**: [https://spiffe.io/](https://spiffe.io/)

---

## 📝 更新日志

### v1.0.0 (2025-11-05)

- ✅ 初始版本发布
- ✅ 基于 NSM Firewall 重构为独立的 Gateway 组件
- ✅ 实现纯 IP 地址过滤功能（移除协议号和端口号依赖）
- ✅ 支持 IPv4/IPv6 地址和 CIDR 网段
- ✅ 支持 YAML 配置文件和环境变量
- ✅ 完全兼容 NSM 接口（服务注册、gRPC、SPIFFE/SPIRE）
- ✅ 提供完整的中文文档

---

**维护者**: ifzzh520
**最后更新**: 2025-11-05
**版本**: v1.0.0

---

**注意**：本项目基于 NSM Firewall VPP 重构而来，两者共享通用的 NSM 模块（`pkg/*`），但应用特定逻辑（`internal/*`）完全独立。NSM-NSE-Firewall 和 NSM-NSE-Gateway 可以在同一环境中并行部署和使用。
