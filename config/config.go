package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type IPConfig struct {
	IPAddress   string `json:"ip_address"`
	SubnetMask  string `json:"subnet_mask"`
	Gateway     string `json:"gateway"`
	DNS         string `json:"dns"`
}

type Profile struct {
	Name      string    `json:"name"`
	Interface string    `json:"interface"`
	Type      string    `json:"type"` // "static" or "dhcp"
	IPConfig  *IPConfig `json:"ip_config,omitempty"`
}

type Config struct {
	Profiles []Profile `json:"profiles"`
}

func GetConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".config", "ipsetlist", "config.json")
}

func LoadConfig() (*Config, error) {
	configPath := GetConfigPath()
	if configPath == "" {
		return nil, fmt.Errorf("无法获取配置路径")
	}
	
	// 确保配置目录存在
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		defaultConfig := &Config{
			Profiles: []Profile{},
		}
		if err := SaveConfig(defaultConfig); err != nil {
			return nil, fmt.Errorf("创建默认配置失败: %v", err)
		}
		return defaultConfig, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return &config, nil
}

func SaveConfig(config *Config) error {
	configPath := GetConfigPath()
	
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

func (c *Config) AddProfile(profile Profile) {
	c.Profiles = append(c.Profiles, profile)
}

func (c *Config) RemoveProfile(name string) {
	var newProfiles []Profile
	for _, profile := range c.Profiles {
		if profile.Name != name {
			newProfiles = append(newProfiles, profile)
		}
	}
	c.Profiles = newProfiles
}

func (c *Config) GetProfile(name string) *Profile {
	for i := range c.Profiles {
		if c.Profiles[i].Name == name {
			return &c.Profiles[i]
		}
	}
	return nil
}