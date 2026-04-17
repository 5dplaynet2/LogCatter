package adb

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Device 代表一个 ADB 设备
type Device struct {
	ID       string `json:"id"`        // 设备序列号或 IP:端口
	Type     string `json:"type"`      // 设备类型: device, offline, unauthorized
	Model    string `json:"model"`     // 设备型号
	Name     string `json:"name"`      // 设备名称
	IP       string `json:"ip"`        // IP 地址（WiFi 设备）
	Port     int    `json:"port"`      // 端口号（WiFi 设备）
	IsWifi   bool   `json:"isWifi"`    // 是否为 WiFi 连接
}

// Manager ADB 管理器
type Manager struct {
	adbPath string
	mu      sync.Mutex
}

// NewManager 创建 ADB 管理器
func NewManager(adbPath string) *Manager {
	return &Manager{
		adbPath: normalizeAdbPath(adbPath),
	}
}

// normalizeAdbPath 规范化 ADB 路径
// 如果配置的是目录，自动添加 adb.exe
func normalizeAdbPath(path string) string {
	if path == "" {
		return "adb"
	}
	
	// Windows: 检查是否是可执行文件路径
	if strings.HasSuffix(path, ".exe") || strings.HasSuffix(path, ".EXE") {
		return path
	}
	
	// 检查路径是否是目录
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		// 是目录，添加 adb.exe
		return filepath.Join(path, "adb.exe")
	}
	
	// 尝试添加 .exe 后缀
	exePath := path + ".exe"
	if _, err := os.Stat(exePath); err == nil {
		return exePath
	}
	
	// 返回原始路径
	return path
}

// SetAdbPath 设置 ADB 路径
func (m *Manager) SetAdbPath(path string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.adbPath = normalizeAdbPath(path)
}

// runCommand 运行 ADB 命令
func (m *Manager) runCommand(ctx context.Context, args ...string) (string, error) {
	m.mu.Lock()
	adbPath := m.adbPath
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb" // 尝试使用 PATH 中的 adb
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ADB command failed: %s, error: %v", string(output), err)
	}
	return strings.TrimSpace(string(output)), nil
}

// ListDevices 获取设备列表
func (m *Manager) ListDevices(ctx context.Context) ([]Device, error) {
	output, err := m.runCommand(ctx, "devices", "-l")
	if err != nil {
		return nil, err
	}

	var devices []Device
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") {
			continue
		}

		// 解析设备行
		// 格式: device-id device [model:xxx product:xxx ...]
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		device := Device{
			ID:   parts[0],
			Type: parts[1],
		}

		// 检查是否是 WiFi 设备（IP:端口格式）
		if strings.Contains(parts[0], ":") {
			device.IsWifi = true
			ipPort := strings.Split(parts[0], ":")
			if len(ipPort) == 2 {
				device.IP = ipPort[0]
				// 尝试解析端口
				port := 5555
				if p, err := parsePort(ipPort[1]); err == nil {
					port = p
				}
				device.Port = port
			}
		}

		// 解析设备信息（model 等）
		for _, part := range parts {
			if strings.HasPrefix(part, "model:") {
				device.Model = strings.TrimPrefix(part, "model:")
			}
		}

		devices = append(devices, device)
	}

	return devices, nil
}

// ConnectDevice 通过 WiFi 连接设备
func (m *Manager) ConnectDevice(ctx context.Context, ip string, port int) error {
	addr := fmt.Sprintf("%s:%d", ip, port)
	output, err := m.runCommand(ctx, "connect", addr)

	// adb connect 即使失败也可能返回 exit code 0，需要检查输出内容
	if err != nil {
		return err
	}

	// 检查输出是否包含错误信息
	outputLower := strings.ToLower(output)
	if strings.Contains(outputLower, "cannot connect") ||
		strings.Contains(outputLower, "failed to connect") ||
		strings.Contains(outputLower, "unable to connect") ||
		strings.Contains(outputLower, "error") ||
		strings.Contains(outputLower, "timeout") {
		return fmt.Errorf("连接失败: %s", output)
	}

	// 检查是否真正连接成功（输出包含 "connected" 或 "already connected"）
	if !strings.Contains(outputLower, "connected") {
		return fmt.Errorf("连接结果未知: %s", output)
	}

	return nil
}

// DisconnectDevice 断开 WiFi 设备连接
func (m *Manager) DisconnectDevice(ctx context.Context, deviceID string) error {
	_, err := m.runCommand(ctx, "disconnect", deviceID)
	return err
}

// DisconnectAll 断开所有 WiFi 设备
func (m *Manager) DisconnectAll(ctx context.Context) error {
	_, err := m.runCommand(ctx, "disconnect")
	return err
}

// GetDeviceModel 获取设备型号
func (m *Manager) GetDeviceModel(ctx context.Context, deviceID string) (string, error) {
	output, err := m.runCommand(ctx, "-s", deviceID, "shell", "getprop", "ro.product.model")
	if err != nil {
		return "", err
	}
	return output, nil
}

// KillServer 关闭 ADB 服务器
func (m *Manager) KillServer(ctx context.Context) error {
	_, err := m.runCommand(ctx, "kill-server")
	return err
}

// StartServer 启动 ADB 服务器
func (m *Manager) StartServer(ctx context.Context) error {
	_, err := m.runCommand(ctx, "start-server")
	return err
}

// RestartServer 重启 ADB 服务器
func (m *Manager) RestartServer(ctx context.Context) error {
	_ = m.KillServer(ctx)
	return m.StartServer(ctx)
}

// IsDeviceConnected 检查设备是否已连接
func (m *Manager) IsDeviceConnected(ctx context.Context, deviceID string) bool {
	devices, err := m.ListDevices(ctx)
	if err != nil {
		return false
	}

	for _, d := range devices {
		if d.ID == deviceID && d.Type == "device" {
			return true
		}
	}
	return false
}

// parsePort 解析端口字符串
func parsePort(s string) (int, error) {
	var port int
	_, err := fmt.Sscanf(s, "%d", &port)
	return port, err
}

// EnableTcpip 在设备上启用 TCP/IP 模式（需要先 USB 连接）
func (m *Manager) EnableTcpip(ctx context.Context, deviceID string, port int) error {
	_, err := m.runCommand(ctx, "-s", deviceID, "tcpip", fmt.Sprintf("%d", port))
	return err
}

// GetDeviceProperty 获取设备属性
func (m *Manager) GetDeviceProperty(ctx context.Context, deviceID string, prop string) (string, error) {
	output, err := m.runCommand(ctx, "-s", deviceID, "shell", "getprop", prop)
	if err != nil {
		return "", err
	}
	return output, nil
}

// CheckAdbAvailable 检查 ADB 是否可用
func (m *Manager) CheckAdbAvailable(ctx context.Context) (bool, string) {
	m.mu.Lock()
	adbPath := m.adbPath
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb"
	}

	cmd := exec.CommandContext(ctx, adbPath, "version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Sprintf("ADB not available: %v", err)
	}
	return true, strings.TrimSpace(string(output))
}

// StreamCommand 执行命令并返回输出流
func (m *Manager) StreamCommand(ctx context.Context, args ...string) (*bufio.Scanner, error) {
	m.mu.Lock()
	adbPath := m.adbPath
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb"
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return bufio.NewScanner(stdout), nil
}