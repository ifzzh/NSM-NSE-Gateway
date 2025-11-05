# 部署配置修复记录

**日期**: 2025-11-05  
**版本**: v1.0.1

---

## 修复的问题

### 1. 配置解析 Bug 修复（代码层面）

**问题**: Gateway 无法正确加载 YAML 配置文件

**根本原因**:
- `pkg/config/config.go:196`: YAML 字段名不匹配（`rules` vs `gatewayRules`）
- `cmd/main.go:92`: 调用了废弃的 `LoadACLRules()` 函数

**修复**:
- ✅ 更正 YAML 字段名为 `gatewayRules`
- ✅ 移除 `LoadACLRules()` 调用
- ✅ 重新构建镜像 `v1.0.1`
- ✅ 推送到 Docker Hub（latest 和 v1.0.1 标签）

### 2. 部署清单修复（samenode-gateway-refactored）

**问题**: NetworkService 定义中仍然使用 Firewall 标签

**文件**: `samenode-gateway-refactored/sfc.yaml`

**修复前**:
```yaml
matches:
  - source_selector:
      app: firewall  # ❌ 错误：应该是 gateway
    routes:
      - destination_selector:
          app: server
  - routes:
      - destination_selector:
          app: firewall  # ❌ 错误：应该是 gateway
```

**修复后**:
```yaml
matches:
  - source_selector:
      app: gateway  # ✅ 正确
    routes:
      - destination_selector:
          app: server
  - routes:
      - destination_selector:
          app: gateway  # ✅ 正确
```

---

## 验证清单

### 代码层面
- [X] `pkg/config/config.go`: YAML 字段名正确
- [X] `cmd/main.go`: 移除废弃的 ACL 加载调用
- [X] Docker 镜像构建成功（v1.0.1）
- [X] Docker 镜像推送成功

### 部署清单
- [X] `sfc.yaml`: NetworkService 使用 `app: gateway` 标签
- [X] `gateway.yaml`: 部署名称和标签正确，使用 v1.0.1 镜像
- [X] `config-file.yaml`: Gateway 配置格式正确，serviceName 匹配 NetworkService
- [X] `kustomization.yaml`: 资源引用正确
- [X] `patch-nse-gateway-vpp.yaml`: 环境变量和标签正确

---

## 部署步骤（远程环境）

### 1. 清理旧部署
```bash
kubectl delete -k NSM-NSE-Gateway/samenode-gateway-refactored/
kubectl wait --for=delete pod -l app=nse-gateway-vpp -n ns-nse-composition --timeout=2m
```

### 2. 拉取最新代码
```bash
# 如果有 git 仓库，拉取最新修复
git pull origin 001-firewall-to-gateway-refactor
```

### 3. 重新部署
```bash
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/
```

### 4. 验证部署
```bash
# 检查 Pod 状态
kubectl get pod -n ns-nse-composition -o wide

# 等待 Gateway Pod 就绪
kubectl wait --for=condition=ready --timeout=5m pod -l app=nse-gateway-vpp -n ns-nse-composition

# 查看 Gateway 日志（应该看到成功加载规则）
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -E "(gateway|rules|acl)"
```

### 5. 预期日志输出

**成功的日志应该包含**:
```
[INFO] [gateway:config] Read gateway config file successfully: /etc/gateway/config.yaml
[INFO] [gateway:config] Parsed gateway config successfully
[INFO] [gateway:config] Loaded 3 gateway rules
[INFO] Converted 3 gateway rules to 5 VPP ACL rules
[INFO] nse: name:"nse-gateway-vpp-xxx" network_service_names:"nse-composition" ...  # ✅ 服务名称正确
[INFO] startup completed in XXXms
```

**客户端连接成功的日志**:
```
[INFO] NSC: client request succeeded
[INFO] NSC: created connection: id:"xxx" network_service:"nse-composition"
```

**不应该出现的错误**:
```
❌ [ERRO] [acl:config] Error parsing config file: yaml: unmarshal errors
❌ [INFO] [gateway:config] Loaded 0 gateway rules
❌ [INFO] network_service_names:"gateway-server"  # ❌ 错误的服务名
❌ [ERRO] network service endpoint candidates not found  # ❌ 客户端无法连接
```

---

## 测试验证

### 网络连通性测试
```bash
# 等待客户端 Pod 就绪
kubectl wait --for=condition=ready --timeout=5m pod alpine -n ns-nse-composition

# 测试到服务器的连接（应该成功）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 检查 NSM 接口
kubectl exec pods/alpine -n ns-nse-composition -- ip addr show nsm-1

# 性能测试 (iperf3)
# 在第一个终端启动服务器
kubectl exec -it -n ns-nse-composition deployment/nse-kernel -- iperf3 -s
# 在第二个终端运行客户端（使用服务器 IP 172.16.1.100）
kubectl exec -it -n ns-nse-composition pods/alpine -- iperf3 -c 172.16.1.100 -t 30
# 预期性能: 17-18 Gbits/sec
```

**完整测试指南**: 请参考 [TESTING_GUIDE.md](TESTING_GUIDE.md) 获取详细的测试场景和 ACL 规则验证方法

### Gateway 规则验证
```bash
# 查看 Gateway 转换的 ACL 规则数量
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Converted.*gateway rules"

# 检查 ConfigMap 内容
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml
```

---

## 镜像版本管理

### 最佳实践更新 (v1.0.1+)

**镜像标签**: 部署现在使用明确的版本标签 `v1.0.1`（不再使用 `latest`）

**优势**:
- ✅ **确定性部署**: 每次部署都使用相同的镜像版本
- ✅ **可重复性**: 避免因 `latest` 标签更新导致的意外变更
- ✅ **回滚简单**: 可以轻松切换到特定版本
- ✅ **审计友好**: 明确知道运行的是哪个版本

**配置**:
```yaml
# nse-gateway/gateway.yaml
containers:
  - name: nse
    image: ifzzh520/nse-gateway-vpp:v1.0.1  # ✅ 明确版本
    imagePullPolicy: Always  # ✅ 总是拉取指定版本
```

### NetworkService 标签匹配

NSM 服务发现依赖标签匹配，确保：
- Gateway 部署使用 `app: gateway` 标签
- NetworkService 选择器使用 `app: gateway`
- 客户端注解引用正确的服务名 `nse-composition`

### 3. 服务名称不匹配修复（config-file.yaml）

**问题**: Gateway 注册为 `gateway-server` 但客户端请求 `nse-composition`

**根本原因**:
- `config-file.yaml` 中的 `serviceName: "gateway-server"` 覆盖了环境变量 `NSM_SERVICE_NAME=nse-composition`
- 导致客户端无法找到 Gateway 服务端点

**错误日志**:
```
[cmd-nsc-init] network service endpoint candidates not found: all forwarders have failed
```

**Gateway 日志显示**:
```
network_service_names:"gateway-server"  # ❌ 错误：应该是 nse-composition
```

**修复前** (`config-file.yaml:8`):
```yaml
serviceName: "gateway-server"  # ❌ 错误：与 NetworkService 定义不匹配
```

**修复后** (`config-file.yaml:8`):
```yaml
serviceName: "nse-composition"  # ✅ 正确：匹配 NetworkService 定义
```

**配置优先级说明**:
- YAML 配置文件中的值会覆盖环境变量
- 虽然 `patch-nse-gateway-vpp.yaml` 设置了正确的 `NSM_SERVICE_NAME=nse-composition`
- 但 `config-file.yaml` 中的 `serviceName` 字段优先级更高

---

## 回滚方案

如果新版本有问题，可以回滚到 v1.0.0：

```bash
# 1. 修改部署镜像版本
kubectl set image deployment/nse-gateway-vpp nse=ifzzh520/nse-gateway-vpp:v1.0.0 -n ns-nse-composition

# 2. 或者完全回滚部署
kubectl rollout undo deployment/nse-gateway-vpp -n ns-nse-composition
```

---

## 下一步

- [ ] 在远程环境重新部署并验证
- [ ] 确认 Gateway 规则正确加载（3 条规则）
- [ ] 完成网络连通性测试
- [ ] 执行性能测试（iperf3）
- [ ] 完成 T049 集成测试任务

---

**维护者**: ifzzh520  
**文档版本**: 1.0  
**最后更新**: 2025-11-05
