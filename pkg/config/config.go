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

package config

import (
	"context"
	"io/ioutil"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/networkservicemesh/govpp/binapi/acl_types"
	"github.com/networkservicemesh/sdk/pkg/tools/log"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v2"
)

// GatewayRule 定义单条 IP 过滤规则
type GatewayRule struct {
	Name        string   `yaml:"name" json:"name"`
	SrcIPRanges []string `yaml:"srcIpRanges,omitempty" json:"srcIpRanges,omitempty"`
	DstIPRanges []string `yaml:"dstIpRanges,omitempty" json:"dstIpRanges,omitempty"`
	Action      string   `yaml:"action" json:"action"` // "permit" or "deny"
	Priority    int      `yaml:"priority,omitempty" json:"priority,omitempty"`
}

// Validate 验证规则有效性
func (r *GatewayRule) Validate() error {
	if r.Name == "" {
		return errors.New("rule name is required")
	}
	if r.Action != "permit" && r.Action != "deny" {
		return errors.Errorf("invalid action: %s (must be 'permit' or 'deny')", r.Action)
	}
	if len(r.SrcIPRanges) == 0 && len(r.DstIPRanges) == 0 {
		return errors.New("at least one of srcIpRanges or dstIpRanges must be specified")
	}

	// 验证源 IP 范围
	for _, cidr := range r.SrcIPRanges {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return errors.Wrapf(err, "invalid source IP range: %s", cidr)
		}
	}

	// 验证目标 IP 范围
	for _, cidr := range r.DstIPRanges {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return errors.Wrapf(err, "invalid destination IP range: %s", cidr)
		}
	}

	return nil
}

// Config 包含从环境变量加载的配置参数
type Config struct {
	Name                   string              `default:"gateway-server" desc:"Name of Gateway Server"`
	ListenOn               string              `default:"listen.on.sock" desc:"listen on socket" split_words:"true"`
	ConnectTo              url.URL             `default:"unix:///var/lib/networkservicemesh/nsm.io.sock" desc:"url to connect to" split_words:"true"`
	MaxTokenLifetime       time.Duration       `default:"10m" desc:"maximum lifetime of tokens" split_words:"true"`
	RegistryClientPolicies []string            `default:"etc/nsm/opa/common/.*.rego,etc/nsm/opa/registry/.*.rego,etc/nsm/opa/client/.*.rego" desc:"paths to files and directories that contain registry client policies" split_words:"true"`
	ServiceName            string              `default:"gateway" desc:"Name of providing service" split_words:"true"`
	Labels                 map[string]string   `default:"" desc:"Endpoint labels"`
	ACLConfigPath          string              `default:"/etc/gateway/config.yaml" desc:"Path to Gateway config file" split_words:"true"`
	ACLConfig              []acl_types.ACLRule `default:"" desc:"configured acl rules (legacy)" split_words:"true"`
	GatewayRules           []GatewayRule       `default:"" desc:"gateway IP filtering rules"`
	DefaultAction          string              `default:"deny" desc:"default action when no rules match" split_words:"true"`
	LogLevel               string              `default:"INFO" desc:"Log level" split_words:"true"`
	OpenTelemetryEndpoint  string              `default:"otel-collector.observability.svc.cluster.local:4317" desc:"OpenTelemetry Collector Endpoint" split_words:"true"`
	MetricsExportInterval  time.Duration       `default:"10s" desc:"interval between mertics exports" split_words:"true"`
	PprofEnabled           bool                `default:"false" desc:"is pprof enabled" split_words:"true"`
	PprofListenOn          string              `default:"localhost:6060" desc:"pprof URL to ListenAndServe" split_words:"true"`
}

// Load 从环境变量加载配置，返回配置实例
//
// 使用envconfig库从环境变量中读取配置，所有配置项使用"NSM_"前缀。
// 例如：NSM_NAME, NSM_CONNECT_TO, NSM_SERVICE_NAME 等
//
// 示例：
//
//	ctx := context.Background()
//	cfg, err := config.Load(ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
func Load(ctx context.Context) (*Config, error) {
	c := new(Config)

	// 打印环境变量使用说明
	if err := envconfig.Usage("nsm", c); err != nil {
		return nil, errors.Wrap(err, "cannot show usage of envconfig nsm")
	}

	// 从环境变量加载配置
	if err := envconfig.Process("nsm", c); err != nil {
		return nil, errors.Wrap(err, "cannot process envconfig nsm")
	}

	return c, nil
}

// LoadACLRules 从YAML配置文件加载ACL规则（已废弃，仅用于向后兼容）
//
// 读取ACLConfigPath指定的YAML文件，解析ACL规则并追加到Config.ACLConfig中。
// 如果文件不存在或解析失败，会记录错误日志但不中断程序运行。
//
// 示例：
//
//	cfg, _ := config.Load(ctx)
//	cfg.LoadACLRules(ctx)
//	fmt.Printf("Loaded %d ACL rules\n", len(cfg.ACLConfig))
func (c *Config) LoadACLRules(ctx context.Context) {
	logger := log.FromContext(ctx).WithField("acl", "config")

	// 读取ACL配置文件
	raw, err := os.ReadFile(filepath.Clean(c.ACLConfigPath))
	if err != nil {
		logger.Errorf("Error reading config file: %v", err)
		return
	}
	logger.Infof("Read config file successfully")

	// 解析YAML格式的ACL规则
	var rv map[string]acl_types.ACLRule
	err = yaml.Unmarshal(raw, &rv)
	if err != nil {
		logger.Errorf("Error parsing config file: %v", err)
		return
	}
	logger.Infof("Parsed acl rules successfully")

	// 追加规则到配置
	for _, v := range rv {
		c.ACLConfig = append(c.ACLConfig, v)
	}

	logger.Infof("Result rules:%v", c.ACLConfig)
}

// LoadGatewayRules 从YAML配置文件加载Gateway规则
//
// 读取ACLConfigPath指定的YAML文件，解析Gateway规则并加载到Config.GatewayRules中。
// 配置文件格式应符合GatewayConfig的YAML schema。
// 如果文件不存在或解析失败，会记录错误日志但不中断程序运行。
//
// 示例：
//
//	cfg, _ := config.Load(ctx)
//	cfg.LoadGatewayRules(ctx)
//	fmt.Printf("Loaded %d Gateway rules\n", len(cfg.GatewayRules))
func (c *Config) LoadGatewayRules(ctx context.Context) {
	logger := log.FromContext(ctx).WithField("gateway", "config")

	// 尝试从CONFIG_FILE环境变量获取配置文件路径
	configFile := os.Getenv("CONFIG_FILE")
	if configFile == "" {
		configFile = c.ACLConfigPath
	}

	// 读取配置文件
	raw, err := ioutil.ReadFile(filepath.Clean(configFile))
	if err != nil {
		logger.Errorf("Error reading gateway config file: %v", err)
		return
	}
	logger.Infof("Read gateway config file successfully: %s", configFile)

	// 解析YAML格式的Gateway配置
	var gwConfig struct {
		ServiceName   string        `yaml:"serviceName"`
		DefaultAction string        `yaml:"defaultAction"`
		LogLevel      string        `yaml:"logLevel"`
		Rules         []GatewayRule `yaml:"gatewayRules"`
	}

	err = yaml.Unmarshal(raw, &gwConfig)
	if err != nil {
		logger.Errorf("Error parsing gateway config file: %v", err)
		return
	}
	logger.Infof("Parsed gateway config successfully")

	// 加载规则
	c.GatewayRules = gwConfig.Rules

	// 如果配置文件中指定了其他字段，也覆盖到Config
	if gwConfig.ServiceName != "" {
		c.ServiceName = gwConfig.ServiceName
	}
	if gwConfig.DefaultAction != "" {
		c.DefaultAction = gwConfig.DefaultAction
	}
	if gwConfig.LogLevel != "" {
		c.LogLevel = gwConfig.LogLevel
	}

	// 验证所有规则
	for i, rule := range c.GatewayRules {
		if err := rule.Validate(); err != nil {
			logger.Errorf("Invalid gateway rule at index %d: %v", i, err)
		}
	}

	logger.Infof("Loaded %d gateway rules", len(c.GatewayRules))
}

// Validate 验证配置的完整性和有效性
//
// 检查必填字段是否存在，URL格式是否正确，并验证Gateway规则。
// 返回第一个发现的验证错误。
//
// 示例：
//
//	cfg, _ := config.Load(ctx)
//	if err := cfg.Validate(); err != nil {
//	    log.Fatalf("Invalid config: %v", err)
//	}
func (c *Config) Validate() error {
	// 检查必填字段
	if c.Name == "" {
		return errors.New("Name is required")
	}
	if c.ServiceName == "" {
		return errors.New("ServiceName is required")
	}

	// 验证ConnectTo URL格式
	if c.ConnectTo.String() == "" {
		return errors.New("ConnectTo URL is required")
	}

	// 验证DefaultAction
	if c.DefaultAction != "" && c.DefaultAction != "permit" && c.DefaultAction != "deny" {
		return errors.Errorf("invalid defaultAction: %s (must be 'permit' or 'deny')", c.DefaultAction)
	}

	// 验证所有Gateway规则
	for i, rule := range c.GatewayRules {
		if err := rule.Validate(); err != nil {
			return errors.Wrapf(err, "invalid gateway rule at index %d", i)
		}
	}

	return nil
}
