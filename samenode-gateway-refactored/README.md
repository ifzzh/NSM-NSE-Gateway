# NSM Gateway VPP 测试环境

本示例演示了 NSM Gateway VPP 的集成测试环境，包含网关端点的 IP 过滤功能验证。
此测试环境展示了如何使用纯 IP 地址过滤（不涉及端口和协议过滤）进行网络服务链路控制。

## 前置要求

确保已完成 NSM 基础环境的部署（参考 NSM 官方文档）。

## 部署

部署 NSC 和 NSE：
```bash
kubectl apply -k .
```


```bash
watch kubectl get pod -n ns-nse-composition -o wide

kubectl exec -n ns-nse-composition deploy/nse-gateway-vpp -- vppctl show acl-plugin acl

kubectl logs -n ns-nse-composition alpine -c cmd-nsc-init > cmd-nsc-init.log


kubectl logs -n ns-nse-composition nse-gateway-vpp  > nse-vpp.log

kubectl delete ns ns-nse-composition
```

Wait for applications ready:
```bash
kubectl wait --for=condition=ready --timeout=5m pod -l app=alpine -n ns-nse-composition
```
```bash
kubectl wait --for=condition=ready --timeout=1m pod -l app=nse-kernel -n ns-nse-composition
```

验证 Gateway IP 过滤功能：
```bash
# 测试内部网络互通（应该成功）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100
```

测试网络连通性：
```bash
# 测试允许的子网通信（应该成功）
kubectl exec pods/alpine -n ns-nse-composition -- ping -c 4 172.16.1.100

# 检查日志验证 IP 过滤规则生效
kubectl logs -n ns-nse-composition deploy/nse-gateway-vpp | grep -i "gateway"
```

Ping from NSE to NSC:
```bash
kubectl exec deployments/nse-kernel -n ns-nse-composition -- ping -c 4 172.16.1.101
```

性能测试（可选）：
```bash
# 安装 iperf3 到客户端
kubectl exec -it pods/alpine -n ns-nse-composition -- apk add iperf3

# 安装 iperf3 到服务端
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- apk add iperf3

# 启动 iperf3 服务端
kubectl exec -it deployments/nse-kernel -n ns-nse-composition -- iperf3 -s

# 启动 iperf3 客户端测试（TCP）
kubectl exec -it pods/alpine -n ns-nse-composition -- iperf3 -c 172.16.1.101 -t 30

# 启动 iperf3 客户端测试（UDP）
kubectl exec -it pods/alpine -n ns-nse-composition -- iperf3 -c 172.16.1.100 -t 30 -u -b 20G
```

## Cleanup

Delete ns:
```bash
kubectl delete ns ns-nse-composition
```
