package adb

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

// LogcatManager Logcat 管理器
type LogcatManager struct {
	adbPath   string
	deviceID  string
	cmd       *exec.Cmd
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.Mutex
	isRunning bool
}

// NewLogcatManager 创建 Logcat 管理器
func NewLogcatManager(adbPath string) *LogcatManager {
	return &LogcatManager{
		adbPath: normalizeAdbPath(adbPath),
	}
}

// SetAdbPath 设置 ADB 路径
func (m *LogcatManager) SetAdbPath(path string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.adbPath = normalizeAdbPath(path)
}

// SetDevice 设置目标设备
func (m *LogcatManager) SetDevice(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deviceID = deviceID
}

// Start 启动 logcat
func (m *LogcatManager) Start(ctx context.Context, options LogcatOptions) (io.Reader, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isRunning {
		return nil, fmt.Errorf("logcat is already running")
	}

	// 创建子 context 用于取消
	m.ctx, m.cancel = context.WithCancel(ctx)

	// 构建 logcat 命令参数
	args := m.buildArgs(options)

	adbPath := m.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	// 如果指定了设备，添加 -s 参数
	if m.deviceID != "" {
		args = append([]string{"-s", m.deviceID}, args...)
	}

	m.cmd = exec.CommandContext(m.ctx, adbPath, args...)

	// 获取 stdout pipe
	stdout, err := m.cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %v", err)
	}

	// 启动命令
	if err := m.cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start logcat: %v", err)
	}

	m.isRunning = true
	return stdout, nil
}

// Stop 停止 logcat
func (m *LogcatManager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.isRunning {
		return nil
	}

	// 取消 context
	if m.cancel != nil {
		m.cancel()
	}

	// 等待进程结束
	if m.cmd != nil {
		_ = m.cmd.Wait()
	}

	m.isRunning = false
	return nil
}

// IsRunning 检查是否正在运行
func (m *LogcatManager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isRunning
}

// Clear 清除 logcat 缓存
func (m *LogcatManager) Clear(ctx context.Context) error {
	m.mu.Lock()
	adbPath := m.adbPath
	deviceID := m.deviceID
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"logcat", "-c"}
	if deviceID != "" {
		args = append([]string{"-s", deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	return cmd.Run()
}

// Dump 导出当前日志（一次性）
func (m *LogcatManager) Dump(ctx context.Context, options LogcatOptions) ([]byte, error) {
	m.mu.Lock()
	adbPath := m.adbPath
	deviceID := m.deviceID
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb"
	}

	args := m.buildArgs(options)
	args = append(args, "-d") // dump 模式

	if deviceID != "" {
		args = append([]string{"-s", deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	return cmd.Output()
}

// LogcatOptions Logcat 选项
type LogcatOptions struct {
	Format      string   // 输出格式: threadtime, time, brief, long, raw
	PID         int      // 按 PID 过滤
	PackageName string   // 按包名过滤（会自动获取 PID）
	Levels      []string // 日志级别过滤: V, D, I, W, E, F
	Tags        []string // TAG 过滤
	Buffer      string   // 缓冲区: main, system, radio, events, kernel
}

// buildArgs 构建 logcat 命令参数
func (m *LogcatManager) buildArgs(options LogcatOptions) []string {
	args := []string{"logcat"}

	// 输出格式
	format := options.Format
	if format == "" {
		format = "threadtime"
	}
	args = append(args, "-v", format)

	// 指定缓冲区
	if options.Buffer != "" {
		args = append(args, "-b", options.Buffer)
	}

	// PID 过滤
	if options.PID > 0 {
		args = append(args, "--pid", fmt.Sprintf("%d", options.PID))
	}

	// 级别过滤
	if len(options.Levels) > 0 {
		// 构建级别过滤表达式
		levelExpr := strings.Join(options.Levels, ":*:") + ":*"
		args = append(args, levelExpr)
	}

	// TAG 过滤
	for _, tag := range options.Tags {
		args = append(args, tag+":V")
	}

	return args
}

// GetPIDByPackage 通过包名获取 PID
func (m *LogcatManager) GetPIDByPackage(ctx context.Context, packageName string) (int, error) {
	m.mu.Lock()
	adbPath := m.adbPath
	deviceID := m.deviceID
	m.mu.Unlock()

	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "pidof", packageName}
	if deviceID != "" {
		args = append([]string{"-s", deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to get PID: %v", err)
	}

	// 解析 PID
	pidStr := strings.TrimSpace(string(output))
	var pid int
	_, err = fmt.Sscanf(pidStr, "%d", &pid)
	if err != nil {
		return 0, fmt.Errorf("invalid PID format: %s", pidStr)
	}

	return pid, nil
}

// BuildLogcatCommand 构建 logcat 命令字符串（用于显示）
func (m *LogcatManager) BuildLogcatCommand(options LogcatOptions) string {
	args := m.buildArgs(options)

	adbPath := m.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	cmdParts := []string{adbPath}
	if m.deviceID != "" {
		cmdParts = append(cmdParts, "-s", m.deviceID)
	}
	cmdParts = append(cmdParts, args...)

	return strings.Join(cmdParts, " ")
}