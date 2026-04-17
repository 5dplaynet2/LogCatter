# LogCatter

[中文](#中文) | [English](#english)

---

## 中文

### 简介

LogCatter 是一个跨平台的 Android 日志捕获工具，专为开发者设计。基于 Wails (Go + React) 构建，提供轻量、高效的 logcat 日志实时捕获与筛选体验。

### 功能特性

- **设备连接** - 支持 USB 和 WiFi 方式连接 Android 设备
- **实时捕获** - 实时捕获 logcat 日志流
- **级别筛选** - 按 Verbose/Debug/Info/Warning/Error/Fatal 级别筛选日志
- **关键字搜索** - 即时搜索日志内容（支持 Tag、消息、原始文本）
- **应用过滤** - 指定包名过滤特定应用日志
- **日志导出** - 导出日志到本地文件
- **配置管理** - 自定义字体大小、最大行数、自动滚动等设置

### 技术栈

- **后端**: Go + Wails v2
- **前端**: React + TypeScript + Tailwind CSS + Vite
- **UI 组件**: react-virtuoso (虚拟滚动，支持大量日志渲染)

### 开发

```bash
# 开发模式
wails dev

# 打包构建
wails build
```

### 构建

生成的可执行文件位于 `build/bin/LogCatter.exe`

---

## English

### Overview

LogCatter is a cross-platform Android logcat capture tool designed for developers. Built with Wails (Go + React), it provides a lightweight and efficient experience for real-time log capture and filtering.

### Features

- **Device Connection** - Connect Android devices via USB or WiFi
- **Real-time Capture** - Real-time logcat stream capture
- **Level Filtering** - Filter logs by Verbose/Debug/Info/Warning/Error/Fatal levels
- **Keyword Search** - Instant search across tags, messages, and raw text
- **App Filtering** - Filter logs by specific package name
- **Log Export** - Export logs to local files
- **Configuration** - Customize font size, max lines, auto-scroll, etc.

### Tech Stack

- **Backend**: Go + Wails v2
- **Frontend**: React + TypeScript + Tailwind CSS + Vite
- **UI Component**: react-virtuoso (virtual scrolling for large log rendering)

### Development

```bash
# Development mode
wails dev

# Production build
wails build
```

### Build Output

The executable is generated at `build/bin/LogCatter.exe`