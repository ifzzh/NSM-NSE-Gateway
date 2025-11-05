# NSM Gateway VPP 配置参考

**文档版本**: v1.0.0
**最后更新**: 2025-11-05

---

## 目录

- [配置概述](#配置概述)
- [配置文件格式](#配置文件格式)
- [配置字段详解](#配置字段详解)
- [环境变量](#环境变量)
- [配置示例](#配置示例)
- [最佳实践](#最佳实践)
- [常见错误](#常见错误)

---

## 配置概述

NSM Gateway VPP 支持两种配置方式：

1. **YAML 配置文件**（推荐）：结构化、可版本控制、支持复杂规则
2. **环境变量**：简单场景、容器化部署、覆盖默认值

**配置加载优先级**：

```
YAML 配置文件 > 环境变量 > 默认值
```

---

## 配置文件格式

### 完整配置示例

```yaml
# Gateway 服务配置
serviceName: "gateway-server"       # NSM 服务名称（必填）
defaultAction: "deny"               # 默认动作：permit 或 deny（必填）
logLevel: "INFO"                    # 日志级别：DEBUG, INFO, WARN, ERROR

# IP 过滤规则列表
gatewayRules:
  # 规则 1：允许内部网络访问所有目标
  - name: "allow-internal-network"
    srcIpRanges:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
    dstIpRanges:
      - "0.0.0.0/0"  # 匹配所有目标 IP
    action: "permit"
    priority: 100    # 优先级：数值越大优先级越高

  # 规则 2：允许特定子网内部通信
  - name: "allow-specific-subnet"
    srcIpRanges:
      - "172.16.1.0/24"
    dstIpRanges:
      - "172.16.1.0/24"
    action: "permit"
    priority: 90

  # 规则 3：拒绝所有其他流量（兜底规则）
  - name: "deny-all-others"
    srcIpRanges:
      - "0.0.0.0/0"  # 匹配所有源 IP
    dstIpRanges:
      - "0.0.0.0/0"  # 匹配所有目标 IP
    action: "deny"
    priority: 10     # 最低优先级
```

### 最小化配置示例

```yaml
serviceName: "gateway-server"
defaultAction: "deny"
gatewayRules:
  - name: "allow-all"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "permit"
    priority: 100
```

---

## 配置字段详解

### 顶层字段

| 字段 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `serviceName` | string | ✅ 是 | - | NSM 服务名称，用于服务注册和发现 |
| `defaultAction` | string | ✅ 是 | - | 默认动作，可选值：`permit` 或 `deny` |
| `logLevel` | string | ❌ 否 | `INFO` | 日志级别，可选值：`DEBUG`, `INFO`, `WARN`, `ERROR` |
| `gatewayRules` | array | ❌ 否 | `[]` | IP 过滤规则列表（至少包含一条规则） |

#### serviceName

**描述**：Gateway 在 NSM 中注册的服务名称。

**示例**：
```yaml
serviceName: "gateway-server"
serviceName: "my-gateway"
serviceName: "gateway-prod-01"
```

**注意事项**：
- 必须是有效的 DNS 名称（小写字母、数字、连字符）
- 同一 NSM 环境中必须唯一
- 建议使用有意义的名称（如：`gateway-prod`、`gateway-dev`）

#### defaultAction

**描述**：当没有规则匹配时的默认行为。

**可选值**：
- `permit`：允许所有未匹配的流量
- `deny`：拒绝所有未匹配的流量

**示例**：
```yaml
# 默认拒绝策略（推荐）
defaultAction: "deny"

# 默认允许策略
defaultAction: "permit"
```

**最佳实践**：
- 生产环境建议使用 `deny`（白名单模式）
- 测试环境可以使用 `permit`（黑名单模式）

#### logLevel

**描述**：控制日志输出的详细程度。

**可选值**：
- `DEBUG`：调试信息（包含规则匹配细节、ACL 转换日志）
- `INFO`：常规信息（服务启动、配置加载、连接事件）
- `WARN`：警告信息（配置问题、性能警告）
- `ERROR`：仅错误信息（配置错误、连接失败）

**示例**：
```yaml
# 生产环境
logLevel: "INFO"

# 调试环境
logLevel: "DEBUG"

# 性能敏感环境
logLevel: "ERROR"
```

---

### gatewayRules 规则字段

每条规则包含以下字段：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | ✅ 是 | 规则名称（用于日志和调试） |
| `srcIpRanges` | array | ✅ 是 | 源 IP 地址范围列表（CIDR 格式） |
| `dstIpRanges` | array | ✅ 是 | 目标 IP 地址范围列表（CIDR 格式） |
| `action` | string | ✅ 是 | 动作：`permit` 或 `deny` |
| `priority` | integer | ✅ 是 | 优先级（1-1000，数值越大优先级越高） |

#### name

**描述**：规则的唯一标识符，用于日志记录和故障排查。

**示例**：
```yaml
name: "allow-internal-network"
name: "deny-external-access"
name: "allow-dmz-to-backend"
```

**建议**：
- 使用描述性名称（说明规则的目的）
- 使用连字符分隔单词（`allow-internal-network`）
- 避免使用特殊字符

#### srcIpRanges

**描述**：匹配的源 IP 地址范围列表，支持 IPv4 和 IPv6 CIDR 表示法。

**格式**：
```yaml
srcIpRanges:
  - "192.168.1.0/24"        # IPv4 CIDR
  - "10.0.0.0/8"            # IPv4 大网段
  - "172.16.1.100/32"       # IPv4 单个 IP
  - "fe80::/64"             # IPv6 CIDR
  - "2001:db8::1/128"       # IPv6 单个 IP
  - "0.0.0.0/0"             # 匹配所有 IPv4
  - "::/0"                  # 匹配所有 IPv6
```

**注意事项**：
- 可以包含多个 IP 范围（数组形式）
- 支持 IPv4 和 IPv6 混合（但单条规则不建议混用）
- CIDR 掩码必须有效（/0 到 /32 for IPv4，/0 到 /128 for IPv6）

#### dstIpRanges

**描述**：匹配的目标 IP 地址范围列表，格式与 `srcIpRanges` 相同。

**示例**：
```yaml
dstIpRanges:
  - "10.0.0.0/8"            # 内部网络
  - "172.16.0.0/12"         # 私有网络
  - "0.0.0.0/0"             # 所有目标（互联网）
```

#### action

**描述**：规则匹配时执行的动作。

**可选值**：
- `permit`：允许流量通过
- `deny`：拒绝流量

**示例**：
```yaml
action: "permit"  # 允许
action: "deny"    # 拒绝
```

#### priority

**描述**：规则的优先级，数值越大优先级越高，匹配第一个优先级最高的规则。

**范围**：1-1000

**示例**：
```yaml
# 高优先级规则（特定规则）
priority: 100

# 中等优先级规则（通用规则）
priority: 50

# 低优先级规则（兜底规则）
priority: 10
```

**优先级分配建议**：

| 优先级范围 | 用途 | 示例 |
|-----------|------|------|
| 200-1000 | 高优先级（紧急规则、特例） | 临时允许特定 IP |
| 100-199 | 常规高优先级（精细规则） | 允许特定子网访问 |
| 50-99 | 中等优先级（通用规则） | 允许内部网络 |
| 10-49 | 低优先级（宽泛规则） | 允许/拒绝大范围 |
| 1-9 | 最低优先级（兜底规则） | 拒绝所有其他 |

---

## 环境变量

可以通过环境变量覆盖部分配置：

| 环境变量 | 对应配置字段 | 默认值 | 示例 |
|----------|-------------|--------|------|
| `GATEWAY_SERVICE_NAME` | `serviceName` | `gateway-server` | `export GATEWAY_SERVICE_NAME="my-gateway"` |
| `GATEWAY_DEFAULT_ACTION` | `defaultAction` | `deny` | `export GATEWAY_DEFAULT_ACTION="permit"` |
| `GATEWAY_LOG_LEVEL` | `logLevel` | `INFO` | `export GATEWAY_LOG_LEVEL="DEBUG"` |
| `GATEWAY_CONFIG_FILE` | - | `/etc/gateway/config.yaml` | `export GATEWAY_CONFIG_FILE="/custom/path/config.yaml"` |

**使用示例**：

```bash
# 设置环境变量
export GATEWAY_SERVICE_NAME="prod-gateway"
export GATEWAY_DEFAULT_ACTION="deny"
export GATEWAY_LOG_LEVEL="INFO"

# 运行 Gateway
./bin/gateway
```

**Kubernetes 部署中设置环境变量**：

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nse-gateway-vpp
spec:
  template:
    spec:
      containers:
        - name: nse
          image: ifzzh520/nse-gateway-vpp:latest
          env:
            - name: GATEWAY_SERVICE_NAME
              value: "gateway-prod"
            - name: GATEWAY_LOG_LEVEL
              value: "INFO"
```

---

## 配置示例

### 示例 1：仅允许内部网络

```yaml
serviceName: "gateway-internal"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  - name: "allow-internal-only"
    srcIpRanges:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "permit"
    priority: 100

  - name: "deny-all-external"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 10
```

### 示例 2：分层访问控制

```yaml
serviceName: "gateway-tiered"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  # 第 1 层：允许管理网段访问所有目标
  - name: "allow-admin-network"
    srcIpRanges:
      - "10.10.0.0/24"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "permit"
    priority: 200

  # 第 2 层：允许应用网段访问后端网段
  - name: "allow-app-to-backend"
    srcIpRanges:
      - "10.20.0.0/16"
    dstIpRanges:
      - "10.30.0.0/16"
    action: "permit"
    priority: 100

  # 第 3 层：允许前端网段访问应用网段
  - name: "allow-frontend-to-app"
    srcIpRanges:
      - "10.40.0.0/16"
    dstIpRanges:
      - "10.20.0.0/16"
    action: "permit"
    priority: 90

  # 兜底：拒绝所有其他
  - name: "deny-all"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 1
```

### 示例 3：IPv6 支持

```yaml
serviceName: "gateway-ipv6"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  # IPv4 规则
  - name: "allow-ipv4-internal"
    srcIpRanges:
      - "192.168.0.0/16"
    dstIpRanges:
      - "10.0.0.0/8"
    action: "permit"
    priority: 100

  # IPv6 规则
  - name: "allow-ipv6-internal"
    srcIpRanges:
      - "fe80::/64"
      - "2001:db8::/32"
    dstIpRanges:
      - "::/0"
    action: "permit"
    priority: 100

  # 拒绝所有其他（IPv4 和 IPv6）
  - name: "deny-all-ipv4"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 1

  - name: "deny-all-ipv6"
    srcIpRanges:
      - "::/0"
    dstIpRanges:
      - "::/0"
    action: "deny"
    priority: 1
```

### 示例 4：DMZ 网络架构

```yaml
serviceName: "gateway-dmz"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:
  # 允许互联网访问 DMZ（Web 服务器）
  - name: "allow-internet-to-dmz"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "192.168.10.0/24"  # DMZ 网段
    action: "permit"
    priority: 100

  # 允许 DMZ 访问内部数据库
  - name: "allow-dmz-to-db"
    srcIpRanges:
      - "192.168.10.0/24"  # DMZ 网段
    dstIpRanges:
      - "10.0.1.0/24"      # 数据库网段
    action: "permit"
    priority: 90

  # 禁止 DMZ 访问内部管理网络
  - name: "deny-dmz-to-mgmt"
    srcIpRanges:
      - "192.168.10.0/24"  # DMZ 网段
    dstIpRanges:
      - "10.0.0.0/24"      # 管理网段
    action: "deny"
    priority: 80

  # 拒绝所有其他
  - name: "deny-all"
    srcIpRanges:
      - "0.0.0.0/0"
    dstIpRanges:
      - "0.0.0.0/0"
    action: "deny"
    priority: 1
```

---

## 最佳实践

### 1. 规则设计原则

- **最小权限原则**：默认拒绝（`defaultAction: deny`），显式允许需要的流量
- **明确优先级**：为规则分配清晰的优先级层次，避免冲突
- **精确匹配**：优先使用小范围的 CIDR（如 /24）而不是大范围（如 /8）
- **兜底规则**：始终添加一条低优先级的拒绝所有规则

### 2. 性能优化

- **规则数量**：建议不超过 1000 条规则（保持配置加载时间 <5s）
- **规则顺序**：高频匹配的规则设置高优先级（减少遍历次数）
- **避免重叠**：尽量避免 IP 范围重叠（简化规则处理逻辑）

### 3. 可维护性

- **规则命名**：使用描述性名称（`allow-web-to-db` 而非 `rule1`）
- **注释说明**：在配置文件中添加注释解释规则用途
- **版本控制**：将配置文件纳入 Git 版本管理
- **定期审查**：定期审查和清理无用规则

### 4. 安全建议

- **默认拒绝**：生产环境始终使用 `defaultAction: deny`
- **最小暴露**：仅允许必要的 IP 范围，避免 `0.0.0.0/0`
- **日志审计**：设置 `logLevel: INFO` 记录连接事件，便于审计
- **测试验证**：配置变更前在测试环境验证

---

## 常见错误

### 错误 1：无效的 IP 地址格式

**错误配置**：
```yaml
srcIpRanges:
  - "192.168.1"  # 错误：缺少 CIDR 掩码
```

**正确配置**：
```yaml
srcIpRanges:
  - "192.168.1.0/24"  # 正确：包含 CIDR 掩码
```

### 错误 2：优先级冲突

**问题配置**：
```yaml
gatewayRules:
  - name: "allow-all"
    srcIpRanges: ["0.0.0.0/0"]
    dstIpRanges: ["0.0.0.0/0"]
    action: "permit"
    priority: 100  # 高优先级

  - name: "deny-specific"
    srcIpRanges: ["192.168.1.0/24"]
    dstIpRanges: ["10.0.0.0/8"]
    action: "deny"
    priority: 50   # 低优先级（永远不会匹配）
```

**解决方法**：将特定规则设置更高优先级：
```yaml
gatewayRules:
  - name: "deny-specific"
    srcIpRanges: ["192.168.1.0/24"]
    dstIpRanges: ["10.0.0.0/8"]
    action: "deny"
    priority: 150  # 高优先级（先匹配）

  - name: "allow-all"
    srcIpRanges: ["0.0.0.0/0"]
    dstIpRanges: ["0.0.0.0/0"]
    action: "permit"
    priority: 100  # 低优先级（后匹配）
```

### 错误 3：IPv4/IPv6 混用

**问题配置**：
```yaml
srcIpRanges:
  - "192.168.1.0/24"  # IPv4
  - "fe80::/64"       # IPv6（混用不建议）
```

**建议配置**：分开定义 IPv4 和 IPv6 规则：
```yaml
# IPv4 规则
- name: "allow-ipv4-internal"
  srcIpRanges:
    - "192.168.1.0/24"
  dstIpRanges:
    - "10.0.0.0/8"
  action: "permit"
  priority: 100

# IPv6 规则
- name: "allow-ipv6-internal"
  srcIpRanges:
    - "fe80::/64"
  dstIpRanges:
    - "2001:db8::/32"
  action: "permit"
  priority: 100
```

### 错误 4：缺少兜底规则

**问题配置**：
```yaml
gatewayRules:
  - name: "allow-internal"
    srcIpRanges: ["192.168.0.0/16"]
    dstIpRanges: ["10.0.0.0/8"]
    action: "permit"
    priority: 100
# 缺少兜底规则，未匹配的流量行为依赖 defaultAction
```

**建议配置**：显式添加兜底规则：
```yaml
gatewayRules:
  - name: "allow-internal"
    srcIpRanges: ["192.168.0.0/16"]
    dstIpRanges: ["10.0.0.0/8"]
    action: "permit"
    priority: 100

  - name: "deny-all-others"  # 兜底规则
    srcIpRanges: ["0.0.0.0/0"]
    dstIpRanges: ["0.0.0.0/0"]
    action: "deny"
    priority: 1
```

---

## 配置验证

### YAML 语法检查

```bash
# 使用 yamllint 检查语法
yamllint gateway-config.yaml

# 使用 yq 验证 YAML 格式
yq eval '.' gateway-config.yaml
```

### Kubernetes ConfigMap 验证

```bash
# 查看 ConfigMap 内容
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml

# 提取配置内容
kubectl get configmap gateway-config-file -n ns-nse-composition \
  -o jsonpath='{.data.config\.yaml}'
```

### Gateway 启动时验证

查看 Gateway 日志验证配置加载：

```bash
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | head -20
```

**预期输出**：
```
INFO  Loading configuration from /etc/gateway/config.yaml
INFO  Loaded 3 gateway rules
INFO  Default action: deny
INFO  Service name: gateway-server
INFO  Gateway service started successfully
```

---

## 参考资源

- [主 README](../README.md)：Gateway 概述和快速开始
- [迁移指南](./migration-guide.md)：从 Firewall 迁移到 Gateway
- [测试环境 README](../samenode-gateway-refactored/README.md)：集成测试环境部署

---

**文档维护**: ifzzh520
**反馈渠道**: [项目 Issues 页面]
**最后审核**: 2025-11-05
