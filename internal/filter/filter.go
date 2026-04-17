package filter

import (
	"regexp"
	"strings"

	"LogCatter/internal/parser"
)

// Filter 日志过滤器
type Filter struct {
	Levels      []parser.LogLevel // 级别过滤
	TAG         string            // TAG 过滤
	Package     string            // 包名过滤
	PID         int               // PID 过滤
	SearchQuery string            // 搜索关键字
	searchRe    *regexp.Regexp    // 搜索正则
	LevelsMap   map[parser.LogLevel]bool // 级别过滤 map
}

// NewFilter 创建过滤器
func NewFilter() *Filter {
	return &Filter{
		Levels:    parser.AllLevels(), // 默认显示所有级别
		LevelsMap: make(map[parser.LogLevel]bool),
	}
}

// SetLevels 设置级别过滤
func (f *Filter) SetLevels(levels []parser.LogLevel) {
	f.Levels = levels
	f.LevelsMap = make(map[parser.LogLevel]bool)
	for _, level := range levels {
		f.LevelsMap[level] = true
	}
}

// SetTAG 设置 TAG 过滤
func (f *Filter) SetTAG(tag string) {
	f.TAG = strings.TrimSpace(tag)
}

// SetPackage 设置包名过滤
func (f *Filter) SetPackage(pkg string) {
	f.Package = strings.TrimSpace(pkg)
}

// SetPID 设置 PID 过滤
func (f *Filter) SetPID(pid int) {
	f.PID = pid
}

// SetSearch 设置搜索关键字
func (f *Filter) SetSearch(query string) {
	f.SearchQuery = strings.TrimSpace(query)
	if f.SearchQuery != "" {
		// 尝试编译为正则表达式
		re, err := regexp.Compile(f.SearchQuery)
		if err == nil {
			f.searchRe = re
		} else {
			// 不是有效的正则，作为普通字符串处理
			f.searchRe = regexp.MustCompile(regexp.QuoteMeta(f.SearchQuery))
		}
	} else {
		f.searchRe = nil
	}
}

// Match 检查日志条目是否匹配过滤条件
func (f *Filter) Match(entry *parser.LogEntry) bool {
	// 级别过滤
	if len(f.Levels) > 0 && len(f.LevelsMap) > 0 {
		if !f.LevelsMap[entry.Level] {
			return false
		}
	}

	// TAG 过滤
	if f.TAG != "" {
		if !strings.Contains(entry.Tag, f.TAG) {
			return false
		}
	}

	// 包名过滤
	if f.Package != "" {
		if entry.PackageName != "" && !strings.Contains(entry.PackageName, f.Package) {
			return false
		}
		// 如果没有包名，尝试从 TAG 中检查
		if entry.PackageName == "" && !strings.Contains(entry.Tag, f.Package) {
			return false
		}
	}

	// PID 过滤
	if f.PID > 0 {
		if entry.PID != f.PID {
			return false
		}
	}

	// 搜索过滤
	if f.searchRe != nil {
		if !f.searchRe.MatchString(entry.Raw) && !f.searchRe.MatchString(entry.Message) {
			return false
		}
	}

	return true
}

// FilterEntries 过滤日志条目列表
func (f *Filter) FilterEntries(entries []*parser.LogEntry) []*parser.LogEntry {
	var result []*parser.LogEntry
	for _, entry := range entries {
		if f.Match(entry) {
			result = append(result, entry)
		}
	}
	return result
}

// FilterLines 过滤原始日志行
func (f *Filter) FilterLines(lines []string) []string {
	p := parser.NewParser()
	var result []string
	for _, line := range lines {
		entry := p.Parse(line)
		if entry != nil && f.Match(entry) {
			result = append(result, line)
		}
	}
	return result
}

// Clear 清除所有过滤条件
func (f *Filter) Clear() {
	f.Levels = parser.AllLevels()
	f.LevelsMap = make(map[parser.LogLevel]bool)
	for _, level := range f.Levels {
		f.LevelsMap[level] = true
	}
	f.TAG = ""
	f.Package = ""
	f.PID = 0
	f.SearchQuery = ""
	f.searchRe = nil
}

// HasFilter 检查是否有任何过滤条件
func (f *Filter) HasFilter() bool {
	return len(f.Levels) < len(parser.AllLevels()) ||
		f.TAG != "" ||
		f.Package != "" ||
		f.PID > 0 ||
		f.SearchQuery != ""
}

// GetLevelCount 获取各级别日志数量统计
func GetLevelCount(entries []*parser.LogEntry) map[parser.LogLevel]int {
	counts := make(map[parser.LogLevel]int)
	for _, entry := range entries {
		counts[entry.Level]++
	}
	return counts
}

// HighlightMatch 在日志中高亮匹配的内容
func HighlightMatch(text string, query string) string {
	if query == "" {
		return text
	}

	// 使用正则替换添加高亮标记
	re := regexp.MustCompile(regexp.QuoteMeta(query))
	return re.ReplaceAllString(text, `[[HIGHLIGHT]]`+query+`[[/HIGHLIGHT]]`)
}