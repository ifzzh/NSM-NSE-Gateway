# 远程环境部署指南

**版本**: v1.0.1
**日期**: 2025-11-05
**目的**: 在远程 Kubernetes 集群部署和验证 Gateway v1.0.1

---

## 📋 部署前检查

### 1. 环境要求

- ✅ Kubernetes 集群可访问
- ✅ NSM (Network Service Mesh) 已安装
- ✅ SPIRE 已部署并运行
- ✅ kubectl 配置正确

### 2. 镜像准备

**镜像版本**: `ifzzh520/nse-gateway-vpp:v1.0.1`

验证镜像可用：
```bash
docker pull ifzzh520/nse-gateway-vpp:v1.0.1
```

---

## 🚀 部署步骤

### 步骤 1: 清理旧部署

```bash
# 删除现有部署
kubectl delete -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 等待资源完全删除
kubectl wait --for=delete namespace/ns-nse-composition --timeout=2m 2>/dev/null || true

# 验证清理完成
kubectl get all -n ns-nse-composition
# 应该显示: No resources found in ns-nse-composition namespace.
```

### 步骤 2: 应用新部署

```bash
# 进入项目目录
cd /home/ifzzh/Project/nsm-app-20251105

# 应用部署清单
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 预期输出:
# namespace/ns-nse-composition created
# configmap/gateway-config-file created
# configmap/nginx-config-xxxxx created
# deployment.apps/nse-gateway-vpp created
# deployment.apps/nse-kernel created
# networkservice.networkservicemesh.io/nse-composition created
# pod/alpine created
```

### 步骤 3: 等待 Pod 就绪

```bash
# 监控 Pod 状态
watch kubectl get pod -n ns-nse-composition -o wide

# 或者使用 wait 命令
kubectl wait --for=condition=ready --timeout=5m pod -l app=nse-gateway-vpp -n ns-nse-composition
kubectl wait --for=condition=ready --timeout=5m pod -l app=nse-kernel -n ns-nse-composition
kubectl wait --for=condition=ready --timeout=5m pod alpine -n ns-nse-composition
```

**预期状态**:
```
NAME                               READY   STATUS    RESTARTS   AGE
alpine                             1/1     Running   0          2m
nse-gateway-vpp-xxxxxxxxxx-xxxxx   1/1     Running   0          2m
nse-kernel-xxxxxxxxxx-xxxxx        1/1     Running   0          2m
```

---

## ✅ 验证清单

### 1. Gateway 配置验证

```bash
# 查看 Gateway 日志（关键部分）
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -E "(gateway|rules|service_names)"
```

**✅ 成功的日志应该包含**:
```
[INFO] [gateway:config] Read gateway config file successfully: /etc/gateway/config.yaml
[INFO] [gateway:config] Parsed gateway config successfully
[INFO] [gateway:config] Loaded 3 gateway rules
[INFO] Converted 3 gateway rules to 5 VPP ACL rules
network_service_names:"nse-composition"  # ✅ 关键：服务名称正确
[INFO] startup completed in 1.0XXXXXXXXXs
```

**❌ 不应该出现**:
```
[ERRO] Error parsing config file
[INFO] Loaded 0 gateway rules
network_service_names:"gateway-server"  # ❌ 错误的服务名
```

### 2. 客户端连接验证

```bash
# 查看客户端初始化日志
kubectl logs -n ns-nse-composition alpine -c cmd-nsc-init | tail -50
```

**✅ 成功的日志应该包含**:
```
[INFO] NSC: client request succeeded
[INFO] NSC: created connection: id:"xxxxx" network_service:"nse-composition"
```

**❌ 不应该出现**:
```
[ERRO] network service endpoint candidates not found
[ERRO] all forwarders have failed
```

### 3. NSM 接口验证

```bash
# 检查客户端的 NSM 接口
kubectl exec -n ns-nse-composition alpine -- ip addr show nsm-1

# 应该看到类似输出：
# nsm-1: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500
#     inet 172.16.1.1/30 brd 172.16.1.3 scope global nsm-1
```

### 4. 网络连通性测试

```bash
# Ping 服务器（应该成功）
kubectl exec -n ns-nse-composition alpine -- ping -c 4 172.16.1.100

# 预期输出：
# 4 packets transmitted, 4 received, 0% packet loss
```

### 5. 性能测试 (iperf3)

**可选**: 进行带宽性能测试

```bash
# 在第一个终端启动 iperf3 服务器
kubectl exec -it -n ns-nse-composition deployment/nse-kernel -- iperf3 -s

# 在第二个终端运行客户端测试（使用服务器 IP 172.16.1.100）
kubectl exec -it -n ns-nse-composition pods/alpine -- iperf3 -c 172.16.1.100 -t 30

# 预期性能: 17-18 Gbits/sec
```

**注意**: 请参考 [TESTING_GUIDE.md](TESTING_GUIDE.md) 获取完整的测试场景和 ACL 规则验证

---

## 🔍 故障排查

### 问题 1: Gateway Pod 启动失败

**症状**: Gateway Pod 处于 `CrashLoopBackOff` 或 `Error` 状态

**排查步骤**:
```bash
# 查看详细日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp --previous

# 检查 Pod 事件
kubectl describe pod -n ns-nse-composition -l app=nse-gateway-vpp
```

**常见原因**:
- 镜像拉取失败：检查镜像标签是否正确 `v1.0.1`
- SPIRE Agent 不可用：检查 `/run/spire/sockets/agent.sock`
- NSM Socket 不可用：检查 `/var/lib/networkservicemesh/nsm.io.sock`

### 问题 2: 客户端无法连接

**症状**: 客户端日志显示 "network service endpoint candidates not found"

**排查步骤**:
```bash
# 1. 检查 Gateway 注册的服务名
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep network_service_names

# 应该显示: network_service_names:"nse-composition"

# 2. 检查 ConfigMap 内容
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml | grep serviceName

# 应该显示: serviceName: "nse-composition"

# 3. 检查 NetworkService 定义
kubectl get networkservice nse-composition -n ns-nse-composition -o yaml
```

**解决方案**:
- 确保 `config-file.yaml` 中的 `serviceName: "nse-composition"`
- 确保 `sfc.yaml` 中的 NetworkService 名称是 `nse-composition`
- 确保客户端注解中的服务名称匹配

### 问题 3: 网络不通

**症状**: Ping 测试失败或超时

**排查步骤**:
```bash
# 1. 检查 NSM 接口
kubectl exec -n ns-nse-composition alpine -- ip addr show

# 2. 检查路由表
kubectl exec -n ns-nse-composition alpine -- ip route

# 3. 检查 Gateway ACL 规则
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -i acl

# 4. 检查服务器端接口
kubectl exec -n ns-nse-composition deploy/nse-kernel -- ip addr show
```

---

## 📊 验证总结表

| 检查项 | 命令 | 预期结果 |
|--------|------|----------|
| Gateway 启动 | `kubectl get pod -n ns-nse-composition` | `nse-gateway-vpp` Running |
| 配置加载 | `kubectl logs ... \| grep "Loaded.*rules"` | `Loaded 3 gateway rules` |
| 服务注册 | `kubectl logs ... \| grep network_service_names` | `"nse-composition"` |
| ACL 转换 | `kubectl logs ... \| grep "Converted"` | `Converted 3 gateway rules to 5 VPP ACL rules` |
| 客户端连接 | `kubectl logs alpine -c cmd-nsc-init` | `client request succeeded` |
| NSM 接口 | `kubectl exec alpine -- ip addr show nsm-1` | 接口存在且有 IP 地址 |
| 网络连通性 | `kubectl exec alpine -- ping -c 4 172.16.1.100` | `0% packet loss` |

---

## 📝 重要修复说明

本次部署包含以下关键修复：

### 修复 1: 配置解析
- ✅ YAML 字段名从 `rules` 改为 `gatewayRules`
- ✅ 移除废弃的 `LoadACLRules()` 调用

### 修复 2: NetworkService 标签
- ✅ `sfc.yaml` 中的标签从 `app: firewall` 改为 `app: gateway`

### 修复 3: 镜像版本管理
- ✅ 使用明确版本标签 `v1.0.1` 而非 `latest`
- ✅ 设置 `imagePullPolicy: Always`

### 修复 4: 服务名称匹配（本次关键修复）
- ✅ `config-file.yaml` 中的 `serviceName` 从 `"gateway-server"` 改为 `"nse-composition"`
- ✅ 确保与 NetworkService 定义和客户端请求一致

---

## 🎯 部署成功标志

当看到以下全部输出时，部署成功：

1. ✅ 所有 Pod 都是 `Running` 状态
2. ✅ Gateway 日志显示 `Loaded 3 gateway rules`
3. ✅ Gateway 日志显示 `network_service_names:"nse-composition"`
4. ✅ 客户端日志显示 `client request succeeded`
5. ✅ Ping 测试 `0% packet loss`

---

## 📞 问题反馈

如果遇到问题，请收集以下信息：

```bash
# 1. Pod 状态
kubectl get pod -n ns-nse-composition -o wide

# 2. Gateway 日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp > gateway.log

# 3. 客户端日志
kubectl logs -n ns-nse-composition alpine -c cmd-nsc-init > client.log

# 4. NetworkService 定义
kubectl get networkservice nse-composition -n ns-nse-composition -o yaml > nse-composition.yaml

# 5. ConfigMap 内容
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml > config-file.yaml
```

---

**维护者**: ifzzh520
**版本**: 1.0
**最后更新**: 2025-11-05
