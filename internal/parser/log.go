package parser

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// LogLevel 日志级别
type LogLevel string

const (
	LevelVerbose LogLevel = "V"
	LevelDebug   LogLevel = "D"
	LevelInfo    LogLevel = "I"
	LevelWarning LogLevel = "W"
	LevelError   LogLevel = "E"
	LevelFatal   LogLevel = "F"
)

// LogEntry 日志条目
type LogEntry struct {
	Raw         string    `json:"raw"`         // 原始文本
	Timestamp   time.Time `json:"timestamp"`   // 时间戳
	PID         int       `json:"pid"`         // 进程 ID
	TID         int       `json:"tid"`         // 线程 ID
	Level       LogLevel  `json:"level"`       // 日志级别
	Tag         string    `json:"tag"`         // TAG
	Message     string    `json:"message"`     // 日志内容
	PackageName string    `json:"packageName"` // 包名（可选）
}

// Parser 日志解析器
type Parser struct {
	threadtimeRegex *regexp.Regexp
	timeRegex       *regexp.Regexp
}

// NewParser 创建日志解析器
func NewParser() *Parser {
	return &Parser{
		// threadtime 格式正则，支持多种变体：
		// 标准: 04-16 10:30:45.123  1234  5678 E/MyTag: message
		// 变体: 04-16 10:30:45.123  1234  5678 E MyTag: message
		threadtimeRegex: regexp.MustCompile(
			`^(\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d+)\s+(\d+)\s+(\d+)\s+([VDIWEF])[/\s]([^\s:]+)[:\s]?(.*)$`,
		),
		// time 格式正则
		// 格式: 04-16 10:30:45.123 E/MyTag: message
		timeRegex: regexp.MustCompile(
			`^(\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d+)\s+([VDIWEF])[/\s]([^\s:]+)[:\s]?(.*)$`,
		),
	}
}

// Parse 解析单行日志
func (p *Parser) Parse(line string) *LogEntry {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}

	// 尝试 threadtime 格式
	if matches := p.threadtimeRegex.FindStringSubmatch(line); len(matches) > 0 {
		return p.parseThreadtime(matches, line)
	}

	// 尝试 time 格式
	if matches := p.timeRegex.FindStringSubmatch(line); len(matches) > 0 {
		return p.parseTime(matches, line)
	}

	// 无法解析，返回原始文本
	return &LogEntry{
		Raw:     line,
		Level:   LevelInfo,
		Message: line,
	}
}

// parseThreadtime 解析 threadtime 格式
func (p *Parser) parseThreadtime(matches []string, raw string) *LogEntry {
	timestamp := p.parseTimestamp(matches[1])
	pid := parseInt(matches[2])
	tid := parseInt(matches[3])
	level := LogLevel(matches[4])
	tag := strings.TrimSuffix(matches[5], ":")
	message := matches[6]

	return &LogEntry{
		Raw:       raw,
		Timestamp: timestamp,
		PID:       pid,
		TID:       tid,
		Level:     level,
		Tag:       tag,
		Message:   message,
	}
}

// parseTime 解析 time 格式
func (p *Parser) parseTime(matches []string, raw string) *LogEntry {
	timestamp := p.parseTimestamp(matches[1])
	level := LogLevel(matches[2])
	tag := strings.TrimSuffix(matches[3], ":")
	message := matches[4]

	return &LogEntry{
		Raw:       raw,
		Timestamp: timestamp,
		Level:     level,
		Tag:       tag,
		Message:   message,
	}
}

// parseTimestamp 解析时间戳字符串
func (p *Parser) parseTimestamp(s string) time.Time {
	now := time.Now()
	fullStr := fmt.Sprintf("%d-%s", now.Year(), s)
	t, _ := time.Parse("2006-01-02 15:04:05.000", fullStr)
	return t
}

// parseInt 解析整数
func parseInt(s string) int {
	var n int
	_, _ = fmt.Sscanf(s, "%d", &n)
	return n
}

// ParseBatch 批量解析日志
func (p *Parser) ParseBatch(lines []string) []*LogEntry {
	entries := make([]*LogEntry, 0, len(lines))
	for _, line := range lines {
		entry := p.Parse(line)
		if entry != nil {
			entries = append(entries, entry)
		}
	}
	return entries
}

// GetLevelColor 获取日志级别对应的颜色
func GetLevelColor(level LogLevel) string {
	switch level {
	case LevelVerbose:
		return "#9E9E9E"
	case LevelDebug:
		return "#2196F3"
	case LevelInfo:
		return "#4CAF50"
	case LevelWarning:
		return "#FF9800"
	case LevelError:
		return "#F44336"
	case LevelFatal:
		return "#E91E63"
	default:
		return "#9E9E9E"
	}
}

// GetLevelName 获取日志级别名称
func GetLevelName(level LogLevel) string {
	switch level {
	case LevelVerbose:
		return "Verbose"
	case LevelDebug:
		return "Debug"
	case LevelInfo:
		return "Info"
	case LevelWarning:
		return "Warning"
	case LevelError:
		return "Error"
	case LevelFatal:
		return "Fatal"
	default:
		return "Unknown"
	}
}

// AllLevels 返回所有日志级别
func AllLevels() []LogLevel {
	return []LogLevel{LevelVerbose, LevelDebug, LevelInfo, LevelWarning, LevelError, LevelFatal}
}