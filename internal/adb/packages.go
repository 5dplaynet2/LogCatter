package adb

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// PackageInfo 包信息
type PackageInfo struct {
	Name    string `json:"name"`    // 包名
	Label   string `json:"label"`   // 应用名称
	IsSystem bool  `json:"isSystem"` // 是否系统应用
}

// PackageManager 包管理器
type PackageManager struct {
	adbPath  string
	deviceID string
}

// NewPackageManager 创建包管理器
func NewPackageManager(adbPath string) *PackageManager {
	return &PackageManager{
		adbPath: normalizeAdbPath(adbPath),
	}
}

// SetAdbPath 设置 ADB 路径
func (pm *PackageManager) SetAdbPath(path string) {
	pm.adbPath = normalizeAdbPath(path)
}

// SetDevice 设置目标设备
func (pm *PackageManager) SetDevice(deviceID string) {
	pm.deviceID = deviceID
}

// ListPackages 获取所有包名
func (pm *PackageManager) ListPackages(ctx context.Context) ([]PackageInfo, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "pm", "list", "packages", "-f"}
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list packages: %v", err)
	}

	return pm.parsePackageList(string(output)), nil
}

// ListUserPackages 获取用户安装的包（非系统应用）
func (pm *PackageManager) ListUserPackages(ctx context.Context) ([]PackageInfo, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "pm", "list", "packages", "-3"} // -3 表示第三方应用
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list user packages: %v", err)
	}

	return pm.parsePackageList(string(output)), nil
}

// ListSystemPackages 获取系统应用包
func (pm *PackageManager) ListSystemPackages(ctx context.Context) ([]PackageInfo, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "pm", "list", "packages", "-s"} // -s 表示系统应用
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list system packages: %v", err)
	}

	return pm.parsePackageList(string(output)), nil
}

// SearchPackages 搜索包名（按关键字）
func (pm *PackageManager) SearchPackages(ctx context.Context, keyword string) ([]PackageInfo, error) {
	packages, err := pm.ListPackages(ctx)
	if err != nil {
		return nil, err
	}

	var results []PackageInfo
	for _, pkg := range packages {
		if strings.Contains(pkg.Name, keyword) || strings.Contains(pkg.Label, keyword) {
			results = append(results, pkg)
		}
	}
	return results, nil
}

// GetPackageLabel 获取应用名称
func (pm *PackageManager) GetPackageLabel(ctx context.Context, packageName string) (string, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "dumpsys", "package", packageName}
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// 从 dumpsys 输出中提取应用名称
	return pm.parsePackageLabel(string(output)), nil
}

// GetCurrentFocusPackage 获取当前前台应用包名
func (pm *PackageManager) GetCurrentFocusPackage(ctx context.Context) (string, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "dumpsys", "window", "windows"}
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return pm.parseCurrentFocus(string(output)), nil
}

// parsePackageList 解析包列表输出
func (pm *PackageManager) parsePackageList(output string) []PackageInfo {
	var packages []PackageInfo
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 格式: package:/path/to/apk=com.package.name
		// 或: package:com.package.name
		if strings.HasPrefix(line, "package:") {
			// 移除 package: 前缀
			content := strings.TrimPrefix(line, "package:")

			var pkgName string
			var pkgPath string

			// 检查是否有路径信息
			if strings.Contains(content, "=") {
				// 格式: /path/to/apk=com.package.name
				parts := strings.Split(content, "=")
				if len(parts) == 2 {
					pkgPath = parts[0]
					pkgName = parts[1]
				} else {
					pkgName = content
				}
			} else {
				pkgName = content
			}

			if pkgName != "" {
				packages = append(packages, PackageInfo{
					Name:     pkgName,
					Label:    pkgName, // 先用包名作为标签，后续可以优化
					IsSystem: strings.Contains(pkgPath, "/system/"),
				})
			}
		}
	}

	return packages
}

// parsePackageLabel 从 dumpsys 输出中提取应用名称
func (pm *PackageManager) parsePackageLabel(output string) string {
	// 简化处理，返回包名
	// 后续可以优化从 ApplicationInfo 中提取
	return ""
}

// parseCurrentFocus 从 dumpsys window 输出中提取当前前台包名
func (pm *PackageManager) parseCurrentFocus(output string) string {
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 查找 mCurrentFocus 行
		if strings.Contains(line, "mCurrentFocus") {
			// 格式: mCurrentFocus=Window{abc xyz com.package.name/com.package.Activity}
			// 提取包名
			if strings.Contains(line, "com.") {
				// 尝试提取包名
				start := strings.Index(line, "com.")
				if start == -1 {
					continue
				}
				// 找到包名的结束位置（通常是 / 或空格）
				end := start
				for i := start; i < len(line); i++ {
					c := line[i]
					if c == '/' || c == ' ' || c == '}' {
						break
					}
					end = i + 1
				}
				if end > start {
					return line[start:end]
				}
			}
		}
	}
	return ""
}

// GetRunningPackages 获取正在运行的包名列表
func (pm *PackageManager) GetRunningPackages(ctx context.Context) ([]PackageInfo, error) {
	adbPath := pm.adbPath
	if adbPath == "" {
		adbPath = "adb"
	}

	args := []string{"shell", "ps", "-A"}
	if pm.deviceID != "" {
		args = append([]string{"-s", pm.deviceID}, args...)
	}

	cmd := exec.CommandContext(ctx, adbPath, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return pm.parseProcessList(string(output)), nil
}

// parseProcessList 从 ps 输出中提取包名
func (pm *PackageManager) parseProcessList(output string) []PackageInfo {
	var packages []PackageInfo
	seen := make(map[string]bool)

	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// ps 输出格式通常是多列，最后一列是进程名
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		// 进程名通常是包名或包名加冒号（如 com.package:name）
		procName := fields[len(fields)-1]
		if strings.HasPrefix(procName, "com.") ||
			strings.HasPrefix(procName, "org.") ||
			strings.HasPrefix(procName, "io.") {
			// 去掉冒号后的部分
			if strings.Contains(procName, ":") {
				procName = strings.Split(procName, ":")[0]
			}
			if !seen[procName] {
				seen[procName] = true
				packages = append(packages, PackageInfo{
					Name: procName,
				})
			}
		}
	}

	return packages
}