package buffer

import (
	"sync"
)

// RingBuffer 环形缓冲区
// 用于存储固定数量的日志条目，超过限制时从头开始覆盖旧日志
type RingBuffer struct {
	lines    []string
	maxLines int
	head     int // 下一个写入位置
	count    int // 当前存储的条目数
	mu       sync.RWMutex
}

// NewRingBuffer 创建环形缓冲区
func NewRingBuffer(maxLines int) *RingBuffer {
	return &RingBuffer{
		lines:    make([]string, maxLines),
		maxLines: maxLines,
		head:     0,
		count:    0,
	}
}

// Add 添加一行日志
func (b *RingBuffer) Add(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.lines[b.head] = line
	b.head = (b.head + 1) % b.maxLines

	if b.count < b.maxLines {
		b.count++
	}
}

// AddBatch 批量添加日志
func (b *RingBuffer) AddBatch(lines []string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, line := range lines {
		b.lines[b.head] = line
		b.head = (b.head + 1) % b.maxLines

		if b.count < b.maxLines {
			b.count++
		}
	}
}

// GetAll 获取所有日志（按时间顺序）
func (b *RingBuffer) GetAll() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.count == 0 {
		return nil
	}

	result := make([]string, b.count)

	// 如果缓冲区未满，从 0 开始读取
	if b.count < b.maxLines {
		for i := 0; i < b.count; i++ {
			result[i] = b.lines[i]
		}
	} else {
		// 缓冲区已满，从 head 开始读取（head 是最旧的）
		for i := 0; i < b.maxLines; i++ {
			idx := (b.head + i) % b.maxLines
			result[i] = b.lines[idx]
		}
	}

	return result
}

// GetLast 获取最近 N 行日志
func (b *RingBuffer) GetLast(n int) []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if n > b.count {
		n = b.count
	}

	if n == 0 {
		return nil
	}

	result := make([]string, n)

	// 从最新的开始往前取
	start := b.head - n
	if start < 0 {
		start += b.maxLines
	}

	for i := 0; i < n; i++ {
		idx := (start + i) % b.maxLines
		result[i] = b.lines[idx]
	}

	return result
}

// Clear 清空缓冲区
func (b *RingBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.lines = make([]string, b.maxLines)
	b.head = 0
	b.count = 0
}

// Count 返回当前存储的条目数
func (b *RingBuffer) Count() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.count
}

// MaxLines 返回最大容量
func (b *RingBuffer) MaxLines() int {
	return b.maxLines
}

// SetMaxLines 设置最大容量（会清空现有内容）
func (b *RingBuffer) SetMaxLines(maxLines int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.maxLines = maxLines
	b.lines = make([]string, maxLines)
	b.head = 0
	b.count = 0
}

// IsFull 检查缓冲区是否已满
func (b *RingBuffer) IsFull() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.count >= b.maxLines
}

// Search 搜索日志（返回匹配的行号和内容）
func (b *RingBuffer) Search(query string) [] SearchResult {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var results []SearchResult
	if b.count == 0 {
		return results
	}

	lines := b.GetAll()
	for i, line := range lines {
		if containsString(line, query) {
			results = append(results, SearchResult{
				LineNum: i + 1,
				Content: line,
			})
		}
	}

	return results
}

// SearchResult 搜索结果
type SearchResult struct {
	LineNum int    `json:"lineNum"`
	Content string `json:"content"`
}

// containsString 检查字符串是否包含子串（大小写不敏感）
func containsString(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return len(s) >= len(substr) && findSubstring(s, substr) >= 0
}

// toLower 转换为小写
func toLower(s string) string {
	result := make([]byte, len(s))
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			result[i] = byte(c + 32)
		} else {
			result[i] = byte(c)
		}
	}
	return string(result)
}

// findSubstring 查找子串位置
func findSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(substr) > len(s) {
		return -1
	}

	for i := 0; i <= len(s) - len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}