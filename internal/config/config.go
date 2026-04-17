package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
)

// Config 应用配置结构
type Config struct {
	AdbPath     string `json:"adbPath"`     // 自定义 ADB 路径
	MaxLogLines int    `json:"maxLogLines"` // 日志行数限制
	FontSize    int    `json:"fontSize"`    // 字体大小
	AutoScroll  bool   `json:"autoScroll"`  // 自动滚动
	Theme       string `json:"theme"`       // 主题: dark/light
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		AdbPath:     "",
		MaxLogLines: 10000,
		FontSize:    14,
		AutoScroll:  true,
		Theme:       "dark",
	}
}

// Manager 配置管理器
type Manager struct {
	config     *Config
	configPath string
}

// NewManager 创建配置管理器
func NewManager() (*Manager, error) {
	// 配置文件保存到用户目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".logcatter")
	configPath := filepath.Join(configDir, "config.json")

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	m := &Manager{
		config:     DefaultConfig(),
		configPath: configPath,
	}

	// 尝试加载现有配置
	if err := m.Load(); err != nil {
		// 如果加载失败，使用默认配置并保存
		_ = m.Save()
	}

	return m, nil
}

// Load 从文件加载配置
func (m *Manager) Load() error {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, m.config)
}

// Save 保存配置到文件
func (m *Manager) Save() error {
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.configPath, data, 0644)
}

// Get 获取当前配置
func (m *Manager) Get() *Config {
	return m.config
}

// Set 设置配置并保存
func (m *Manager) Set(config *Config) error {
	m.config = config
	return m.Save()
}

// GetAdbPath 获取 ADB 路径（优先使用配置，否则从 PATH 查找）
func (m *Manager) GetAdbPath() string {
	if m.config.AdbPath != "" {
		return m.config.AdbPath
	}

	// 尝试从系统 PATH 查找
	path, err := m.findAdbInPath()
	if err == nil && path != "" {
		return path
	}

	return ""
}

// findAdbInPath 从 PATH 查找 adb
func (m *Manager) findAdbInPath() (string, error) {
	// 尝试常见的 ADB 路径
	commonPaths := []string{
		"adb",
		"adb.exe",
	}

	for _, p := range commonPaths {
		// 检查是否在 PATH 中
		if filepath.IsAbs(p) {
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		} else {
			// 尝试从 PATH 查找
			path, err := m.lookPath(p)
			if err == nil {
				return path, nil
			}
		}
	}

	return "", os.ErrNotExist
}

// lookPath 使用 exec.LookPath 查找可执行文件
func (m *Manager) lookPath(name string) (string, error) {
	// 使用 Go 标准库的 LookPath
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return path, nil
}

// SetAdbPath 设置 ADB 路径
func (m *Manager) SetAdbPath(path string) error {
	m.config.AdbPath = path
	return m.Save()
}

// SetMaxLogLines 设置日志行数限制
func (m *Manager) SetMaxLogLines(lines int) error {
	m.config.MaxLogLines = lines
	return m.Save()
}