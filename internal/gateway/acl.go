// Copyright (c) 2021-2023 Doc.ai and/or its affiliates.
//
// Copyright (c) 2023-2024 Cisco and/or its affiliates.
//
// Copyright (c) 2024 OpenInfra Foundation Europe. All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at:
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gateway

import (
	"fmt"
	"net"

	"github.com/networkservicemesh/govpp/binapi/acl_types"
	"github.com/networkservicemesh/govpp/binapi/ip_types"
	"github.com/pkg/errors"

	"github.com/networkservicemesh/nsm-nse-app/cmd-nse-gateway-vpp/pkg/config"
)

// ToVPPACLRules 将 GatewayRule 转换为 VPP ACL 规则
//
// 该方法将 Gateway 的 IP 过滤规则转换为 VPP 数据平面的 ACL 规则。
// 关键特性：
//   - 使用 proto=0 (IP) 匹配所有协议
//   - 使用 port=0-65535 匹配所有端口
//   - 支持源/目标 IP 范围的笛卡尔积组合
//   - 支持 IPv4 和 IPv6
//
// 参数：
//   - rule: Gateway 规则
//
// 返回值：
//   - []acl_types.ACLRule: VPP ACL 规则列表
//   - error: 转换错误
//
// 示例：
//
//	rule := config.GatewayRule{
//	    Name: "Allow internal network",
//	    SrcIPRanges: []string{"10.0.0.0/8"},
//	    DstIPRanges: []string{"192.168.0.0/16"},
//	    Action: "permit",
//	}
//	vppRules, err := ToVPPACLRules(&rule)
func ToVPPACLRules(rule *config.GatewayRule) ([]acl_types.ACLRule, error) {
	var vppRules []acl_types.ACLRule

	// 如果没有指定源/目标 IP，使用 0.0.0.0/0 或 ::/0 (匹配所有)
	srcRanges := rule.SrcIPRanges
	if len(srcRanges) == 0 {
		srcRanges = []string{"0.0.0.0/0"}
	}

	dstRanges := rule.DstIPRanges
	if len(dstRanges) == 0 {
		dstRanges = []string{"0.0.0.0/0"}
	}

	// 生成所有源-目标 IP 对的笛卡尔积组合
	for _, srcCIDR := range srcRanges {
		for _, dstCIDR := range dstRanges {
			// 解析源 IP
			srcIP, srcNet, err := net.ParseCIDR(srcCIDR)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to parse source CIDR: %s", srcCIDR)
			}

			// 解析目标 IP
			dstIP, dstNet, err := net.ParseCIDR(dstCIDR)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to parse destination CIDR: %s", dstCIDR)
			}

			// 检查 IPv4 vs IPv6
			srcIsV4 := srcIP.To4() != nil
			dstIsV4 := dstIP.To4() != nil

			// 跳过 IPv4 和 IPv6 混合的规则（VPP 不支持）
			if srcIsV4 != dstIsV4 {
				continue
			}

			// 构建 VPP ACL 规则
			vppRule := acl_types.ACLRule{
				IsPermit: 0, // 0 = deny
			}

			if rule.Action == "permit" {
				vppRule.IsPermit = 1 // 1 = permit
			}

			// 设置源和目标 IP 前缀
			// 使用 ip_types.NewPrefix 从 net.IPNet 创建 VPP Prefix 结构
			vppRule.SrcPrefix = ip_types.NewPrefix(*srcNet)
			vppRule.DstPrefix = ip_types.NewPrefix(*dstNet)

			// 设置协议和端口（通配符，匹配所有）
			vppRule.Proto = 0 // 0 = IP (匹配所有协议)
			vppRule.SrcportOrIcmptypeFirst = 0
			vppRule.SrcportOrIcmptypeLast = 65535
			vppRule.DstportOrIcmpcodeFirst = 0
			vppRule.DstportOrIcmpcodeLast = 65535

			vppRules = append(vppRules, vppRule)
		}
	}

	if len(vppRules) == 0 {
		return nil, fmt.Errorf("no valid VPP ACL rules generated from gateway rule: %s", rule.Name)
	}

	return vppRules, nil
}

// ConvertGatewayRulesToACL 将多个GatewayRule转换为VPP ACL规则列表
//
// 参数：
//   - rules: Gateway规则列表
//
// 返回值：
//   - []acl_types.ACLRule: 合并后的VPP ACL规则列表
//   - error: 转换错误
func ConvertGatewayRulesToACL(rules []config.GatewayRule) ([]acl_types.ACLRule, error) {
	var allVPPRules []acl_types.ACLRule

	for i, rule := range rules {
		vppRules, err := ToVPPACLRules(&rule)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to convert gateway rule at index %d", i)
		}
		allVPPRules = append(allVPPRules, vppRules...)
	}

	return allVPPRules, nil
}

// ApplyACLRules 将 ACL 规则应用到 VPP
//
// TODO: 实现此方法以通过 govpp API 将 ACL 规则加载到 VPP 数据平面
// 这将在用户故事 1 (US1) 中实现
//
// 参数：
//   - ctx: 上下文
//   - vppConn: VPP API 连接
//   - rules: ACL 规则列表
//
// 返回值：
//   - error: 应用错误
func ApplyACLRules(vppConn interface{}, rules []acl_types.ACLRule) error {
	// 占位符实现
	// 将在阶段3（用户故事1）中实现
	return fmt.Errorf("ApplyACLRules not implemented yet - will be implemented in US1")
}

// RemoveACLRules 从 VPP 移除 ACL 规则
//
// TODO: 实现此方法以清理 VPP 中的 ACL 规则
// 这将在用户故事 1 (US1) 中实现
//
// 参数：
//   - ctx: 上下文
//   - vppConn: VPP API 连接
//   - ruleIDs: 要移除的规则 ID 列表
//
// 返回值：
//   - error: 移除错误
func RemoveACLRules(vppConn interface{}, ruleIDs []uint32) error {
	// 占位符实现
	// 将在阶段3（用户故事1）中实现
	return fmt.Errorf("RemoveACLRules not implemented yet - will be implemented in US1")
}
