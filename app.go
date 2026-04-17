package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"LogCatter/internal/adb"
	"LogCatter/internal/buffer"
	"LogCatter/internal/config"
	"LogCatter/internal/filter"
	"LogCatter/internal/parser"
)

// App 应用结构
type App struct {
	ctx           context.Context
	configManager *config.Manager
	adbManager    *adb.Manager
	logcatManager *adb.LogcatManager
	packageManager *adb.PackageManager
	logBuffer     *buffer.RingBuffer
	logParser     *parser.Parser
	logFilter     *filter.Filter

	// 状态
	isCapturing bool
	deviceID    string
	mu          sync.Mutex
}

// NewApp 创建应用实例
func NewApp() *App {
	return &App{
		isCapturing: false,
	}
}

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 初始化配置管理器
	cm, err := config.NewManager()
	if err != nil {
		runtime.LogErrorf(ctx, "Failed to initialize config manager: %v", err)
		return
	}
	a.configManager = cm

	// 初始化 ADB 管理器
	adbPath := cm.GetAdbPath()
	a.adbManager = adb.NewManager(adbPath)
	a.logcatManager = adb.NewLogcatManager(adbPath)
	a.packageManager = adb.NewPackageManager(adbPath)

	// 初始化日志缓冲区
	cfg := cm.Get()
	a.logBuffer = buffer.NewRingBuffer(cfg.MaxLogLines)

	// 初始化日志解析器和过滤器
	a.logParser = parser.NewParser()
	a.logFilter = filter.NewFilter()

	runtime.LogInfo(ctx, "LogCatter initialized successfully")
}

// shutdown 应用关闭时调用
func (a *App) shutdown(ctx context.Context) {
	// 停止 logcat
	a.StopCapture()
	
	// 保存配置
	if a.configManager != nil {
		_ = a.configManager.Save()
	}
}

// ==================== 配置相关 ====================

// GetConfig 获取配置
func (a *App) GetConfig() map[string]interface{} {
	if a.configManager == nil {
		return nil
	}
	cfg := a.configManager.Get()
	return map[string]interface{}{
		"adbPath":     cfg.AdbPath,
		"maxLogLines": cfg.MaxLogLines,
		"fontSize":    cfg.FontSize,
		"autoScroll":  cfg.AutoScroll,
		"theme":       cfg.Theme,
	}
}

// SetConfig 设置配置
func (a *App) SetConfig(configMap map[string]interface{}) error {
	if a.configManager == nil {
		return fmt.Errorf("config manager not initialized")
	}
	
	cfg := a.configManager.Get()
	if v, ok := configMap["adbPath"].(string); ok {
		cfg.AdbPath = v
		a.adbManager.SetAdbPath(v)
		a.logcatManager.SetAdbPath(v)
		a.packageManager.SetAdbPath(v)
	}
	if v, ok := configMap["maxLogLines"].(int); ok {
		cfg.MaxLogLines = v
		a.logBuffer.SetMaxLines(v)
	}
	if v, ok := configMap["fontSize"].(int); ok {
		cfg.FontSize = v
	}
	if v, ok := configMap["autoScroll"].(bool); ok {
		cfg.AutoScroll = v
	}
	if v, ok := configMap["theme"].(string); ok {
		cfg.Theme = v
	}
	
	return a.configManager.Set(cfg)
}

// ==================== ADB 设备相关 ====================

// CheckAdbAvailable 检查 ADB 是否可用
func (a *App) CheckAdbAvailable() map[string]interface{} {
	if a.adbManager == nil {
		return map[string]interface{}{
			"available": false,
			"message":   "ADB manager not initialized",
		}
	}
	
	available, message := a.adbManager.CheckAdbAvailable(a.ctx)
	return map[string]interface{}{
		"available": available,
		"message":   message,
	}
}

// ListDevices 获取设备列表
func (a *App) ListDevices() ([]map[string]interface{}, error) {
	if a.adbManager == nil {
		return nil, fmt.Errorf("ADB manager not initialized")
	}
	
	devices, err := a.adbManager.ListDevices(a.ctx)
	if err != nil {
		return nil, err
	}
	
	result := make([]map[string]interface{}, len(devices))
	for i, d := range devices {
		result[i] = map[string]interface{}{
			"id":     d.ID,
			"type":   d.Type,
			"model":  d.Model,
			"name":   d.Name,
			"ip":     d.IP,
			"port":   d.Port,
			"isWifi": d.IsWifi,
		}
	}
	return result, nil
}

// ConnectDevice 通过 WiFi 连接设备
func (a *App) ConnectDevice(ip string, port int) error {
	runtime.LogInfof(a.ctx, "[ConnectDevice] Called with ip=%s, port=%d", ip, port)
	if a.adbManager == nil {
		runtime.LogErrorf(a.ctx, "[ConnectDevice] ADB manager not initialized")
		return fmt.Errorf("ADB manager not initialized")
	}
	runtime.LogInfof(a.ctx, "[ConnectDevice] Calling adbManager.ConnectDevice...")
	err := a.adbManager.ConnectDevice(a.ctx, ip, port)
	if err != nil {
		runtime.LogErrorf(a.ctx, "[ConnectDevice] Error: %v", err)
	} else {
		runtime.LogInfof(a.ctx, "[ConnectDevice] Success")
	}
	return err
}

// DisconnectDevice 断开设备连接
func (a *App) DisconnectDevice(deviceID string) error {
	if a.adbManager == nil {
		return fmt.Errorf("ADB manager not initialized")
	}
	return a.adbManager.DisconnectDevice(a.ctx, deviceID)
}

// SelectDevice 选择目标设备
func (a *App) SelectDevice(deviceID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.deviceID = deviceID
	a.logcatManager.SetDevice(deviceID)
	a.packageManager.SetDevice(deviceID)
}

// RestartAdbServer 重启 ADB 服务器
func (a *App) RestartAdbServer() error {
	if a.adbManager == nil {
		return fmt.Errorf("ADB manager not initialized")
	}
	return a.adbManager.RestartServer(a.ctx)
}

// ==================== 包名相关 ====================

// ListPackages 获取包名列表
func (a *App) ListPackages() ([]map[string]interface{}, error) {
	if a.packageManager == nil {
		return nil, fmt.Errorf("package manager not initialized")
	}
	
	packages, err := a.packageManager.ListUserPackages(a.ctx)
	if err != nil {
		return nil, err
	}
	
	result := make([]map[string]interface{}, len(packages))
	for i, p := range packages {
		result[i] = map[string]interface{}{
			"name":     p.Name,
			"label":    p.Label,
			"isSystem": p.IsSystem,
		}
	}
	return result, nil
}

// SearchPackages 搜索包名
func (a *App) SearchPackages(keyword string) ([]map[string]interface{}, error) {
	if a.packageManager == nil {
		return nil, fmt.Errorf("package manager not initialized")
	}
	
	packages, err := a.packageManager.SearchPackages(a.ctx, keyword)
	if err != nil {
		return nil, err
	}
	
	result := make([]map[string]interface{}, len(packages))
	for i, p := range packages {
		result[i] = map[string]interface{}{
			"name":     p.Name,
			"label":    p.Label,
			"isSystem": p.IsSystem,
		}
	}
	return result, nil
}

// GetCurrentFocusPackage 获取当前前台应用包名
func (a *App) GetCurrentFocusPackage() (string, error) {
	if a.packageManager == nil {
		return "", fmt.Errorf("package manager not initialized")
	}
	return a.packageManager.GetCurrentFocusPackage(a.ctx)
}

// GetPIDByPackage 通过包名获取 PID
func (a *App) GetPIDByPackage(packageName string) (int, error) {
	if a.logcatManager == nil {
		return 0, fmt.Errorf("logcat manager not initialized")
	}
	return a.logcatManager.GetPIDByPackage(a.ctx, packageName)
}

// ==================== 日志捕获相关 ====================

// StartCapture 开始捕获日志
func (a *App) StartCapture(packageName string) error {
	runtime.LogInfof(a.ctx, "[StartCapture] Called with packageName=%s", packageName)
	
	a.mu.Lock()
	defer a.mu.Unlock()
	
	if a.isCapturing {
		runtime.LogInfof(a.ctx, "[StartCapture] Already capturing, returning error")
		return fmt.Errorf("already capturing")
	}
	
	runtime.LogInfof(a.ctx, "[StartCapture] Building logcat options...")
	// 构建 logcat 选项
	options := adb.LogcatOptions{
		Format: "threadtime",
	}
	
	// 如果指定了包名，获取 PID
	if packageName != "" {
		runtime.LogInfof(a.ctx, "[StartCapture] Getting PID for package %s...", packageName)
		pid, err := a.logcatManager.GetPIDByPackage(a.ctx, packageName)
		if err != nil {
			runtime.LogWarningf(a.ctx, "[StartCapture] Failed to get PID for package %s: %v", packageName, err)
		} else {
			runtime.LogInfof(a.ctx, "[StartCapture] Got PID: %d", pid)
			options.PID = pid
		}
	}
	
	runtime.LogInfof(a.ctx, "[StartCapture] Starting logcat...")
	// 启动 logcat
	reader, err := a.logcatManager.Start(a.ctx, options)
	if err != nil {
		runtime.LogErrorf(a.ctx, "[StartCapture] Failed to start logcat: %v", err)
		return err
	}
	
	runtime.LogInfof(a.ctx, "[StartCapture] Logcat started successfully")
	a.isCapturing = true
	
	// 创建 Scanner 并启动日志读取协程
	scanner := bufio.NewScanner(reader)
	go a.readLogStream(scanner)
	
	runtime.LogInfof(a.ctx, "[StartCapture] Log stream goroutine started")
	return nil
}

// StopCapture 停止捕获日志
func (a *App) StopCapture() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	if !a.isCapturing {
		return nil
	}
	
	err := a.logcatManager.Stop()
	a.isCapturing = false
	
	return err
}

// IsCapturing 是否正在捕获
func (a *App) IsCapturing() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.isCapturing
}

// readLogStream 读取日志流
func (a *App) readLogStream(scanner *bufio.Scanner) {
	defer func() {
		a.mu.Lock()
		a.isCapturing = false
		a.mu.Unlock()
	}()
	
	for scanner.Scan() {
		line := scanner.Text()

		// DEBUG: 打印前几条原始日志，帮助调试解析问题
		if a.logBuffer.Count() < 5 {
			runtime.LogInfof(a.ctx, "[DEBUG] Raw log line: %s", line)
		}

		// 添加到缓冲区
		a.logBuffer.Add(line)

		// 解析日志
		entry := a.logParser.Parse(line)
		if entry == nil {
			continue
		}

		// 应用过滤器
		if a.logFilter != nil && !a.logFilter.Match(entry) {
			continue
		}

		// 发送到前端
		runtime.EventsEmit(a.ctx, "log", map[string]interface{}{
			"raw":       entry.Raw,
			"timestamp": entry.Timestamp.Format("15:04:05.000"),
			"pid":       entry.PID,
			"tid":       entry.TID,
			"level":     string(entry.Level),
			"tag":       entry.Tag,
			"message":   entry.Message,
			"color":     parser.GetLevelColor(entry.Level),
		})
	}
	
	if err := scanner.Err(); err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
	}
}

// ==================== 日志操作相关 ====================

// ClearLogs 清空日志
func (a *App) ClearLogs() {
	a.logBuffer.Clear()
	runtime.EventsEmit(a.ctx, "logs-cleared")
}

// ClearLogcatBuffer 清除设备上的 logcat 缓存
func (a *App) ClearLogcatBuffer() error {
	return a.logcatManager.Clear(a.ctx)
}

// GetLogs 获取当前日志列表
func (a *App) GetLogs() []string {
	return a.logBuffer.GetAll()
}

// GetLogCount 获取日志数量
func (a *App) GetLogCount() map[string]interface{} {
	return map[string]interface{}{
		"current": a.logBuffer.Count(),
		"max":     a.logBuffer.MaxLines(),
	}
}

// ExportLogs 导出日志到文件
func (a *App) ExportLogs() string {
	// 使用 runtime 提供的文件保存对话框
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出日志",
		DefaultFilename: "logcat_" + time.Now().Format("20060102_150405") + ".txt",
	})
	if err != nil {
		runtime.LogErrorf(a.ctx, "Failed to save file: %v", err)
		return ""
	}
	if filePath == "" {
		return "" // 用户取消了
	}
	
	// 获取日志并写入文件
	logs := a.logBuffer.GetAll()
	data := ""
	for _, log := range logs {
		data += log + "\n"
	}
	
	// 写入文件
	err = os.WriteFile(filePath, []byte(data), 0644)
	if err != nil {
		runtime.LogErrorf(a.ctx, "Failed to write file: %v", err)
		return ""
	}
	
	return filePath
}

// ==================== 日志过滤相关 ====================

// SetFilter 设置日志过滤条件
func (a *App) SetFilter(filterMap map[string]interface{}) {
	if a.logFilter == nil {
		return
	}
	
	// 级别过滤
	if levels, ok := filterMap["levels"].([]interface{}); ok {
		var levelList []parser.LogLevel
		for _, l := range levels {
			if s, ok := l.(string); ok {
				levelList = append(levelList, parser.LogLevel(s))
			}
		}
		a.logFilter.SetLevels(levelList)
	}
	
	// TAG 过滤
	if tag, ok := filterMap["tag"].(string); ok {
		a.logFilter.SetTAG(tag)
	}
	
	// 包名过滤
	if pkg, ok := filterMap["package"].(string); ok {
		a.logFilter.SetPackage(pkg)
	}
	
	// PID 过滤
	if pid, ok := filterMap["pid"].(int); ok {
		a.logFilter.SetPID(pid)
	}
	
	// 搜索过滤
	if query, ok := filterMap["search"].(string); ok {
		a.logFilter.SetSearch(query)
	}
}

// ClearFilter 清除过滤条件
func (a *App) ClearFilter() {
	if a.logFilter != nil {
		a.logFilter.Clear()
	}
}