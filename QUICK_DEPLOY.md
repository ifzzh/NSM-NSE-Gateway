# Gateway 快速部署指南

**版本**: v1.0.1  
**最后更新**: 2025-11-05

---

## 快速部署命令

### 远程环境部署

```bash
# 1. 清理旧部署
kubectl delete -k NSM-NSE-Gateway/samenode-gateway-refactored/
kubectl wait --for=delete pod -l app=nse-gateway-vpp -n ns-nse-composition --timeout=2m

# 2. 部署新版本（使用 v1.0.1 镜像）
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/

# 3. 验证部署
kubectl get pod -n ns-nse-composition -o wide
kubectl wait --for=condition=ready --timeout=5m pod -l app=nse-gateway-vpp -n ns-nse-composition

# 4. 查看 Gateway 日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -E "(gateway|rules|acl)"
```

---

## 关键配置

### 镜像版本（已修复）

```yaml
# nse-gateway/gateway.yaml
image: ifzzh520/nse-gateway-vpp:v1.0.1  # ✅ 明确版本（不使用 latest）
imagePullPolicy: Always  # ✅ 总是拉取指定版本
```

### Gateway 配置（已修复）

```yaml
# config-file.yaml
serviceName: "gateway-server"
defaultAction: "deny"
logLevel: "INFO"
gatewayRules:  # ✅ 字段名正确（不是 rules）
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

### NetworkService 标签（已修复）

```yaml
# sfc.yaml
matches:
  - source_selector:
      app: gateway  # ✅ 正确标签（不是 firewall）
    routes:
      - destination_selector:
          app: server
  - routes:
      - destination_selector:
          app: gateway  # ✅ 正确标签
```

---

## 预期日志输出

### ✅ 成功的日志

```
[INFO] [gateway:config] Read gateway config file successfully: /etc/gateway/config.yaml
[INFO] [gateway:config] Parsed gateway config successfully
[INFO] [gateway:config] Loaded 3 gateway rules
[INFO] Converted 3 gateway rules to X VPP ACL rules
[INFO] nse: name:"nse-gateway-vpp-xxx" network_service_names:"nse-composition"
[INFO] startup completed in XXXms
```

### ❌ 错误的日志（已修复）

```
# 这些错误在 v1.0.1 中已修复：
❌ [ERRO] [acl:config] Error parsing config file: yaml: unmarshal errors
❌ [INFO] [gateway:config] Loaded 0 gateway rules
```

---

## 测试验证

### 网络连通性测试

```bash
# 等待客户端 Pod 就绪
kubectl wait --for=condition=ready --timeout=5m pod alpine -n ns-nse-composition

# 测试连接（应该成功）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 检查 NSM 接口
kubectl exec pods/alpine -n ns-nse-composition -- ip addr show nsm-1
```

### 规则验证

```bash
# 查看加载的规则数量
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Loaded.*gateway rules"

# 查看 ACL 转换
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep "Converted.*gateway rules"

# 检查 ConfigMap
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml
```

---

## 已修复的问题

### v1.0.1 修复内容

1. ✅ **配置解析 Bug**
   - 修复了 YAML 字段名不匹配（`rules` → `gatewayRules`）
   - 移除了废弃的 `LoadACLRules()` 调用

2. ✅ **部署清单修复**
   - 修复了 NetworkService 标签（`firewall` → `gateway`）
   - 所有 Kustomize 资源引用正确

3. ✅ **镜像版本管理**
   - 使用明确版本标签 `v1.0.1`（不再使用 `latest`）
   - `imagePullPolicy` 改为 `Always`

---

## 版本切换

### 升级到新版本

```bash
# 修改 nse-gateway/gateway.yaml 中的镜像版本
kubectl set image deployment/nse-gateway-vpp nse=ifzzh520/nse-gateway-vpp:v1.0.2 -n ns-nse-composition

# 或者直接重新部署
kubectl apply -k NSM-NSE-Gateway/samenode-gateway-refactored/
```

### 回滚到旧版本

```bash
# 回滚到 v1.0.0
kubectl set image deployment/nse-gateway-vpp nse=ifzzh520/nse-gateway-vpp:v1.0.0 -n ns-nse-composition

# 或使用 kubectl rollout
kubectl rollout undo deployment/nse-gateway-vpp -n ns-nse-composition
```

---

## 故障排查

### Gateway Pod 启动失败

```bash
# 查看 Pod 状态
kubectl describe pod -l app=nse-gateway-vpp -n ns-nse-composition

# 查看详细日志
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp --all-containers=true
```

### 配置未加载

```bash
# 检查 ConfigMap 是否正确
kubectl get configmap gateway-config-file -n ns-nse-composition -o yaml

# 检查配置挂载
kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- cat /etc/gateway/config.yaml
```

### 客户端无法连接

```bash
# 检查 NetworkService
kubectl get networkservice -n ns-nse-composition

# 查看客户端日志
kubectl logs pods/alpine -n ns-nse-composition -c cmd-nsc-init
```

---

## 完整修复记录

详细的修复记录和技术细节请参考：
- [DEPLOYMENT_FIXES.md](./DEPLOYMENT_FIXES.md) - 完整修复记录
- [.claude/operations-log.md](../.claude/operations-log.md) - 操作日志

---

**维护者**: ifzzh520  
**Docker Hub**: [ifzzh520/nse-gateway-vpp](https://hub.docker.com/r/ifzzh520/nse-gateway-vpp)  
**当前版本**: v1.0.1
