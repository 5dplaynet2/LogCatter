import React, { useState } from 'react';

interface Config {
  adbPath: string;
  maxLogLines: number;
  fontSize: number;
  autoScroll: boolean;
  theme: string;
}

interface SettingsModalProps {
  config: Config | null;
  onClose: () => void;
  onSave: (config: Config) => void;
}

const SettingsModal: React.FC<SettingsModalProps> = ({ config, onClose, onSave }) => {
  const [adbPath, setAdbPath] = useState(config?.adbPath || '');
  const [maxLogLines, setMaxLogLines] = useState(config?.maxLogLines || 10000);
  const [fontSize, setFontSize] = useState(config?.fontSize || 14);
  const [autoScroll, setAutoScroll] = useState(config?.autoScroll ?? true);
  const [theme, setTheme] = useState(config?.theme || 'dark');

  const handleSave = () => {
    onSave({
      adbPath,
      maxLogLines,
      fontSize,
      autoScroll,
      theme,
    });
    onClose();
  };

  return (
    <div className="fixed inset-0 flex items-center justify-center z-modal">
      {/* 背景遮罩 */}
      <div
        className="absolute inset-0 bg-black bg-opacity-50"
        onClick={onClose}
      />

      {/* 模态框 */}
      <div className="relative bg-dark-surface border border-dark-border rounded-lg w-[480px] max-h-[80vh] overflow-y-auto">
        {/* 头部 */}
        <div className="flex items-center justify-between p-4 border-b border-dark-border-subtle">
          <h2 className="text-lg font-semibold">设置</h2>
          <button
            className="btn btn-secondary btn-sm p-2"
            onClick={onClose}
          >
            <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {/* 内容 */}
        <div className="p-4 space-y-4">
          {/* ADB 路径 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">ADB 路径</label>
            <input
              type="text"
              className="input w-full"
              placeholder="自动检测或手动指定 adb.exe 路径"
              value={adbPath}
              onChange={(e) => setAdbPath(e.target.value)}
            />
            <p className="text-xs text-text-muted mt-1">
              如果 adb 未在系统 PATH 中，请手动指定路径
            </p>
          </div>

          {/* 最大日志行数 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">最大日志行数</label>
            <input
              type="number"
              className="input w-full"
              min={1000}
              max={100000}
              step={1000}
              value={maxLogLines}
              onChange={(e) => setMaxLogLines(parseInt(e.target.value))}
            />
            <p className="text-xs text-text-muted mt-1">
              超过限制时将自动覆盖旧日志（默认 10000）
            </p>
          </div>

          {/* 字体大小 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">字体大小</label>
            <input
              type="number"
              className="input w-full"
              min={10}
              max={24}
              step={1}
              value={fontSize}
              onChange={(e) => setFontSize(parseInt(e.target.value))}
            />
            <p className="text-xs text-text-muted mt-1">
              日志显示区域的字体大小（10-24）
            </p>
          </div>

          {/* 自动滚动 */}
          <div className="flex items-center gap-2">
            <input
              type="checkbox"
              id="autoScroll"
              checked={autoScroll}
              onChange={(e) => setAutoScroll(e.target.checked)}
              className="w-4 h-4"
            />
            <label htmlFor="autoScroll" className="text-sm">
              自动滚动到最新日志
            </label>
          </div>

          {/* 主题 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">主题</label>
            <select
              className="input w-full"
              value={theme}
              onChange={(e) => setTheme(e.target.value)}
            >
              <option value="dark">深色</option>
              <option value="light">浅色（暂不支持）</option>
            </select>
          </div>
        </div>

        {/* 底部按钮 */}
        <div className="flex justify-end gap-2 p-4 border-t border-dark-border-subtle">
          <button className="btn btn-secondary btn-md" onClick={onClose}>
            取消
          </button>
          <button className="btn btn-primary btn-md" onClick={handleSave}>
            保存
          </button>
        </div>
      </div>
    </div>
  );
};

export default SettingsModal;