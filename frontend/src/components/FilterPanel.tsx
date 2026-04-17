import React, { useState, useEffect } from 'react';

interface FilterPanelProps {
  selectedPackage: string;
  onSelectPackage: (packageName: string) => void;
  isCapturing: boolean;
  onToggleCapture: () => void;
  onClear: () => void;
  onExport: () => void;
  searchQuery: string;
  onSearchChange: (query: string) => void;
}

const FilterPanel: React.FC<FilterPanelProps> = ({
  selectedPackage,
  onSelectPackage,
  isCapturing,
  onToggleCapture,
  onClear,
  onExport,
  searchQuery,
  onSearchChange,
}) => {
  const [packages, setPackages] = useState<{name: string}[]>([]);
  const [showPackageDropdown, setShowPackageDropdown] = useState(false);

  // 加载包名列表
  useEffect(() => {
    // TODO: 通过 Wails 调用 ListPackages
  }, []);

  return (
    <div className="panel">

      {/* 包名选择器 */}
      <div className="mb-4">
        <label className="block text-sm text-text-secondary font-medium mb-2">
          目标应用
        </label>
        <div className="relative">
          <input
            type="text"
            className="input input-mono w-full pr-10"
            placeholder="com.example.app 或留空捕获全部"
            value={selectedPackage}
            onChange={(e) => onSelectPackage(e.target.value)}
            onFocus={() => setShowPackageDropdown(true)}
          />
          {selectedPackage && (
            <button
              className="absolute right-2 top-1/2 -translate-y-1/2 text-text-muted hover:text-text-primary"
              onClick={() => onSelectPackage('')}
              title="清除"
            >
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          )}
          {showPackageDropdown && packages.length > 0 && (
            <div className="absolute top-full left-0 right-0 mt-1 bg-dark-surface border border-dark-border rounded-md max-h-40 overflow-y-auto z-dropdown shadow-lg">
              {packages.map((pkg) => (
                <div
                  key={pkg.name}
                  className="p-2 text-sm cursor-pointer hover:bg-bg-hover font-mono"
                  onClick={() => {
                    onSelectPackage(pkg.name);
                    setShowPackageDropdown(false);
                  }}
                >
                  {pkg.name}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* 搜索框 */}
      <div className="mb-4">
        <label className="block text-sm text-text-secondary font-medium mb-2">
          关键字搜索
        </label>
        <div className="relative">
          <svg className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-muted" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
          <input
            type="text"
            className="input input-mono w-full pl-10"
            placeholder="搜索日志内容..."
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
          />
        </div>
      </div>

      {/* 操作按钮 */}
      <div className="flex gap-2 flex-wrap">
        <button
          className={`btn btn-md flex-1 min-w-[120px] ${isCapturing ? 'btn-danger' : 'btn-primary'}`}
          onClick={onToggleCapture}
        >
          {isCapturing ? (
            <>
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 10a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z" />
              </svg>
              <span>停止捕获</span>
            </>
          ) : (
            <>
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span>开始捕获</span>
            </>
          )}
        </button>
        <button
          className="btn btn-secondary btn-sm"
          onClick={onClear}
          title="清空日志"
        >
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
          </svg>
        </button>
        <button
          className="btn btn-secondary btn-sm"
          onClick={onExport}
          title="导出日志"
        >
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
        </button>
      </div>

      {/* 状态指示 */}
      {isCapturing && (
        <div className="mt-3 p-2 bg-status-success/10 border border-status-success/30 rounded-md flex items-center gap-2">
          <span className="status-dot connected" />
          <span className="text-sm text-status-success">正在捕获日志...</span>
        </div>
      )}
    </div>
  );
};

export default FilterPanel;