import React, { useEffect, useRef, useCallback, useMemo } from 'react';
import { Virtuoso } from 'react-virtuoso';

interface LogEntry {
  raw: string;
  timestamp: string;
  pid: number;
  tid: number;
  level: string;
  tag: string;
  message: string;
  color: string;
}

interface LogViewerProps {
  logs: LogEntry[];
  autoScroll: boolean;
  fontSize: number;
  selectedLevels: string[];
  searchQuery: string;
}

// 日志级别颜色映射
const LEVEL_COLORS: Record<string, string> = {
  V: '#9E9E9E', // Verbose - 灰色
  D: '#64B5F6', // Debug - 蓝色
  I: '#81C784', // Info - 绿色
  W: '#FFB74D', // Warning - 橙色
  E: '#E57373', // Error - 红色
  F: '#F48FB1', // Fatal - 粉色
};

// 单条日志行 - 代码块风格，不同部分用不同颜色
const LogRow: React.FC<{ entry: LogEntry; fontSize: number }> = ({ entry, fontSize }) => {
  const levelColor = LEVEL_COLORS[entry.level] || '#B0BEC5';

  return (
    <div
      className="log-row"
      style={{ fontSize: `${fontSize}px`, lineHeight: 1.5 }}
    >
      {/* 时间戳 - 灰色 */}
      <span className="log-time">{entry.timestamp}</span>

      {/* 分隔符 */}
      <span className="log-separator"> </span>

      {/* PID/TID - 灰色 */}
      <span className="log-pid">{entry.pid}/{entry.tid}</span>

      {/* 分隔符 */}
      <span className="log-separator"> </span>

      {/* 级别 - 按级别颜色 */}
      <span className="log-level" style={{ color: levelColor }}>
        {entry.level}
      </span>

      {/* 分隔符 */}
      <span className="log-separator"> </span>

      {/* TAG - 与级别同色 */}
      <span className="log-tag" style={{ color: levelColor }}>
        {entry.tag}
      </span>

      {/* 分隔符 */}
      <span className="log-separator">  </span>

      {/* 消息内容 - 默认白色，可换行 */}
      <span className="log-message">
        {entry.message}
      </span>
    </div>
  );
};

// 空状态
const EmptyState: React.FC = () => (
  <div className="log-empty">
    <svg className="w-16 h-16 mb-4 opacity-30" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5}
        d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
    </svg>
    <p className="text-lg mb-2">暂无日志</p>
    <p className="text-sm opacity-70">点击「开始捕获」开始收集日志</p>
  </div>
);

const LogViewer: React.FC<LogViewerProps> = ({ logs, autoScroll, fontSize, selectedLevels, searchQuery }) => {
  const virtuosoRef = useRef<any>(null);

  // 前端筛选日志 - 根据选中的级别和搜索关键字
  const filteredLogs = useMemo(() => {
    let result = logs;

    // 级别筛选
    if (selectedLevels.length === 0) return [];
    if (selectedLevels.length !== 6) {
      result = result.filter(log => selectedLevels.includes(log.level));
    }

    // 搜索筛选
    if (searchQuery.trim()) {
      const query = searchQuery.toLowerCase();
      result = result.filter(log =>
        log.message.toLowerCase().includes(query) ||
        log.tag.toLowerCase().includes(query) ||
        log.raw.toLowerCase().includes(query)
      );
    }

    return result;
  }, [logs, selectedLevels, searchQuery]);

  // 自动滚动到底部
  useEffect(() => {
    if (autoScroll && filteredLogs.length > 0) {
      setTimeout(() => {
        virtuosoRef.current?.scrollToIndex({
          index: filteredLogs.length - 1,
          align: 'end',
          behavior: 'smooth',
        });
      }, 50);
    }
  }, [filteredLogs.length, autoScroll]);

  // 渲染单行
  const itemContent = useCallback(
    (index: number) => {
      const entry = filteredLogs[index];
      if (!entry) return null;
      return <LogRow entry={entry} fontSize={fontSize} />;
    },
    [filteredLogs, fontSize]
  );

  return (
    <div className="log-container">
      {/* 日志列表 - 代码块风格 */}
      <div className="log-list">
        {filteredLogs.length === 0 ? (
          <EmptyState />
        ) : (
          <Virtuoso
            ref={virtuosoRef}
            totalCount={filteredLogs.length}
            itemContent={itemContent}
            overscan={100}
            followOutput={autoScroll ? 'smooth' : false}
            className="log-virtuoso"
          />
        )}
      </div>
    </div>
  );
};

export default LogViewer;