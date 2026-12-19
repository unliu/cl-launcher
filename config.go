package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Default  string             `yaml:"default"`
	Defaults Defaults           `yaml:"defaults"`
	Profiles map[string]Profile `yaml:"profiles"`
}

type Defaults struct {
	Env map[string]string `yaml:"env"`
}

var validCLIs = []string{"claude", "codex", "agy"}

type Profile struct {
	Name                        string            `yaml:"name"`
	CLI                         string            `yaml:"cli"`
	BaseURL                     string            `yaml:"base_url"`
	APIKey                      string            `yaml:"api_key"`
	AuthToken                   string            `yaml:"auth_token"`
	Model                       string            `yaml:"model"`
	ModelReasoningEffort        string            `yaml:"model_reasoning_effort"`
	ModelContextWindow          int               `yaml:"model_context_window,omitempty"`
	ModelAutoCompactTokenLimit  int               `yaml:"model_auto_compact_token_limit,omitempty"`
	SupportsStandaloneWebSearch *bool             `yaml:"supports_standalone_web_search,omitempty"`
	Env                         map[string]string `yaml:"env"`
}

func (p *Profile) GetCLI() string {
	if p.CLI == "" {
		return "claude"
	}
	return p.CLI
}

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cl")
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "profiles.yaml")
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf(tr(msgYAMLParseFailed), err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]Profile)
	}
	for name, p := range cfg.Profiles {
		if !slices.Contains(validCLIs, p.GetCLI()) {
			return nil, fmt.Errorf(tr(msgInvalidCLI), name, p.CLI)
		}
	}
	return &cfg, nil
}

func SaveConfig(cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0600)
}

func (c *Config) GetProfile(name string) (*Profile, error) {
	p, ok := c.Profiles[name]
	if !ok {
		return nil, fmt.Errorf(tr(msgProfileMissing), name)
	}
	return &p, nil
}

func defaultConfigTemplate() string {
	if appLanguage() == "zh" {
		return `# cl 配置文件
# 步骤：
# 1. 把 default 改成下方某个 profile 名，例如 claude、codex 或 ag。
# 2. 按需填写 base_url、api_key 和 model。agy 沿用已有登录状态。
# 3. 保存后运行 cl 或 cl <profile> 启动。
default: ""

defaults:
  env:
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: "1"

profiles:
  ag:
    cli: agy

  claude:
    name: Claude Code 中转配置
    cli: claude
    base_url: https://api.example.com
    api_key: sk-your-key-here
    model: ""
    env: {}

  codex:
    name: Codex 中转配置
    cli: codex
    base_url: https://api.example.com/v1
    api_key: sk-your-key-here
    model: ""
    model_reasoning_effort: ""
    # model_context_window: 1000000
    # model_auto_compact_token_limit: 900000
    env: {}
`
	}
	return `# cl configuration
# Steps:
# 1. Set default to one of the profile keys below, for example claude, codex, or ag.
# 2. Fill in base_url, api_key, and model as needed. agy uses your existing sign-in.
# 3. Save the file, then run cl or cl <profile>.
default: ""

defaults:
  env:
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: "1"

profiles:
  ag:
    cli: agy

  claude:
    name: Claude Code via your provider
    cli: claude
    base_url: https://api.example.com
    api_key: sk-your-key-here
    model: ""
    env: {}

  codex:
    name: Codex via your provider
    cli: codex
    base_url: https://api.example.com/v1
    api_key: sk-your-key-here
    model: ""
    model_reasoning_effort: ""
    # model_context_window: 1000000
    # model_auto_compact_token_limit: 900000
    env: {}
`
}
