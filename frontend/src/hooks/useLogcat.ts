import { useState, useEffect, useCallback, useRef } from 'react';
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime';
import {
  StartCapture,
  StopCapture,
  ClearLogs,
  ExportLogs,
  IsCapturing,
  GetLogs,
  SetFilter,
  ClearFilter
} from '../../wailsjs/go/main/App';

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

export function useLogcat(deviceId: string | null, packageName: string, maxLogLines: number = 10000) {
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [isCapturing, setIsCapturing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 使用 ref 存储最新的 maxLogLines，确保事件监听器总是能访问到最新值
  const maxLogLinesRef = useRef(maxLogLines);
  maxLogLinesRef.current = maxLogLines;

  // 开始捕获
  const startCapture = useCallback(async (pkg: string) => {
    if (!deviceId) {
      setError('请先选择设备');
      return;
    }

    setError(null);
    try {
      await StartCapture(pkg || '');
      setIsCapturing(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Start capture failed');
    }
  }, [deviceId]);

  // 停止捕获
  const stopCapture = useCallback(async () => {
    try {
      await StopCapture();
      setIsCapturing(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Stop capture failed');
    }
  }, []);

  // 清空日志
  const clearLogs = useCallback(async () => {
    try {
      await ClearLogs();
      setLogs([]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Clear logs failed');
    }
  }, []);

  // 导出日志
  const exportLogs = useCallback(async (): Promise<string> => {
    try {
      const filePath = await ExportLogs();
      return filePath || '';
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Export failed');
      return '';
    }
  }, []);

  // 设置过滤条件
  const setFilter = useCallback(async (filter: {
    levels?: string[];
    tag?: string;
    package?: string;
    pid?: number;
    search?: string;
  }) => {
    try {
      await SetFilter(filter);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Set filter failed');
    }
  }, []);

  // 清除过滤条件
  const clearFilter = useCallback(async () => {
    try {
      await ClearFilter();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Clear filter failed');
    }
  }, []);

  // 监听日志事件
  useEffect(() => {
    // 监听日志事件
    EventsOn('log', (log: LogEntry) => {
      setLogs((prev) => {
        const newLogs = [...prev, log];
        // 使用配置的最大日志行数限制（通过 ref 获取最新值）
        const limit = maxLogLinesRef.current;
        if (newLogs.length > limit) {
          return newLogs.slice(-limit);
        }
        return newLogs;
      });
    });

    // 监听错误事件
    EventsOn('error', (errMsg: string) => {
      setError(errMsg);
      setIsCapturing(false);
    });

    // 监听清空事件
    EventsOn('logs-cleared', () => {
      setLogs([]);
    });

    // Cleanup
    return () => {
      EventsOff('log');
      EventsOff('error');
      EventsOff('logs-cleared');
    };
  }, []);

  // 当 maxLogLines 配置变化时，立即截断已存在的日志
  useEffect(() => {
    setLogs((prev) => {
      if (prev.length > maxLogLines) {
        return prev.slice(-maxLogLines);
      }
      return prev;
    });
  }, [maxLogLines]);

  // 检查捕获状态
  useEffect(() => {
    IsCapturing().then((capturing: boolean) => {
      setIsCapturing(capturing);
    });
  }, []);

  return {
    logs,
    isCapturing,
    error,
    startCapture,
    stopCapture,
    clearLogs,
    exportLogs,
    setFilter,
    clearFilter,
  };
}