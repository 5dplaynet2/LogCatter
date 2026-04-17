import { useState, useEffect, useMemo } from 'react';
import Header from './components/Header';
import DevicePanel from './components/DevicePanel';
import FilterPanel from './components/FilterPanel';
import LogViewer from './components/LogViewer';
import LevelTabs from './components/LevelTabs';
import SettingsModal from './components/SettingsModal';
import ToastProvider, { useToast } from './components/Toast';
import { useDevice } from './hooks/useDevice';
import { useLogcat } from './hooks/useLogcat';
import { useConfig } from './hooks/useConfig';

// App 内部组件（需要 Toast context）
function AppContent() {
  const [showSettings, setShowSettings] = useState(false);
  const [selectedDevice, setSelectedDevice] = useState<string | null>(null);
  const [selectedPackage, setSelectedPackage] = useState<string>('');
  const [selectedLevels, setSelectedLevels] = useState<string[]>(['V', 'D', 'I', 'W', 'E', 'F']);
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [isConnected, setIsConnected] = useState(false);

  const { showToast } = useToast();

  // Hooks - 注意顺序：先获取 config，再使用其他依赖 config 的 hooks
  const { devices, refreshDevices, connectWifi, disconnect, selectDevice, error: deviceError, loading: deviceLoading } = useDevice();
  const { config, updateConfig } = useConfig();
  const { logs, startCapture, stopCapture, clearLogs, isCapturing, exportLogs, error: logcatError, setFilter } = useLogcat(selectedDevice, selectedPackage, config?.maxLogLines ?? 10000);

  // 计算各级别日志数量
  const levelCounts = useMemo(() => {
    const counts: Record<string, number> = { V: 0, D: 0, I: 0, W: 0, E: 0, F: 0 };
    logs.forEach(log => {
      counts[log.level] = (counts[log.level] || 0) + 1;
    });
    return counts;
  }, [logs]);

  // 显示错误 Toast
  useEffect(() => {
    if (deviceError) {
      showToast('error', deviceError);
    }
  }, [deviceError, showToast]);

  useEffect(() => {
    if (logcatError) {
      showToast('error', logcatError);
    }
  }, [logcatError, showToast]);

  // 处理 WiFi 连接 - 错误由弹窗处理，成功时显示 Toast
  const handleConnectWifi = async (ip: string, port: number) => {
    await connectWifi(ip, port);
    const deviceId = `${ip}:${port}`;
    await selectDevice(deviceId);
    setSelectedDevice(deviceId);
    setIsConnected(true);
    // 成功时显示 Toast（弹窗会自动关闭）
    showToast('success', `已连接到 ${deviceId}`);
  };

  // 处理设备选择
  const handleSelectDevice = async (deviceId: string) => {
    try {
      await selectDevice(deviceId);
      setSelectedDevice(deviceId);
      setIsConnected(true);
      showToast('success', `已选择设备 ${deviceId}`);
    } catch (err) {
      showToast('error', err instanceof Error ? err.message : '选择设备失败');
    }
  };

  // 处理断开连接
  const handleDisconnect = async (deviceId: string) => {
    try {
      await disconnect(deviceId);
      if (selectedDevice === deviceId) {
        setSelectedDevice(null);
        setIsConnected(false);
      }
      showToast('info', `已断开 ${deviceId}`);
    } catch (err) {
      showToast('error', err instanceof Error ? err.message : '断开失败');
    }
  };

  // 处理包名选择
  const handleSelectPackage = (packageName: string) => {
    setSelectedPackage(packageName);
  };

  // 处理日志级别变化
  const handleLevelChange = (levels: string[]) => {
    setSelectedLevels(levels);
    setFilter({ levels });
  };

  // 初始化时设置默认过滤
  useEffect(() => {
    setFilter({ levels: selectedLevels });
  }, []);

  // 处理开始/停止捕获
  const handleToggleCapture = async () => {
    try {
      if (isCapturing) {
        stopCapture();
        showToast('info', '已停止捕获');
      } else {
        if (!selectedDevice) {
          showToast('warning', '请先选择设备');
          return;
        }
        await startCapture(selectedPackage);
        showToast('success', '开始捕获日志');
      }
    } catch (err) {
      showToast('error', err instanceof Error ? err.message : '操作失败');
    }
  };

  // 处理导出日志
  const handleExport = async () => {
    const filePath = await exportLogs();
    if (filePath) {
      showToast('success', `日志已导出到 ${filePath}`);
    }
  };

  return (
    <div className="flex flex-col h-screen bg-dark-bg text-text-primary">
      {/* Header */}
      <Header
        isConnected={isConnected}
        deviceName={selectedDevice || '未连接'}
        onSettingsClick={() => setShowSettings(true)}
      />

      {/* Toolbar */}
      <div className="flex gap-4 p-4 bg-dark-surface border-b border-dark-border-subtle">
        {/* 设备连接面板 */}
        <div className="flex-shrink-0 w-64">
          <DevicePanel
            devices={devices}
            selectedDevice={selectedDevice}
            onRefresh={refreshDevices}
            onSelect={handleSelectDevice}
            onConnectWifi={handleConnectWifi}
            onDisconnect={handleDisconnect}
            loading={deviceLoading}
          />
        </div>

        {/* 筛选控制面板 */}
        <div className="flex-grow">
          <FilterPanel
            selectedPackage={selectedPackage}
            onSelectPackage={handleSelectPackage}
            isCapturing={isCapturing}
            onToggleCapture={handleToggleCapture}
            onClear={clearLogs}
            onExport={handleExport}
            searchQuery={searchQuery}
            onSearchChange={setSearchQuery}
          />
        </div>
      </div>

      {/* Log Viewer */}
      <div className="flex-grow overflow-hidden flex flex-col">
        {/* 日志级别 Tabs */}
        <LevelTabs
          selectedLevels={selectedLevels}
          onLevelChange={handleLevelChange}
          counts={levelCounts}
        />

        {/* 日志内容 */}
        <div className="flex-grow overflow-hidden">
          <LogViewer
            logs={logs}
            autoScroll={config?.autoScroll ?? true}
            fontSize={config?.fontSize ?? 14}
            selectedLevels={selectedLevels}
            searchQuery={searchQuery}
          />
        </div>
      </div>

      {/* Settings Modal */}
      {showSettings && (
        <SettingsModal
          config={config}
          onClose={() => setShowSettings(false)}
          onSave={(newConfig) => {
            updateConfig(newConfig);
            showToast('success', '设置已保存');
          }}
        />
      )}
    </div>
  );
}

// App 主组件（提供 Toast Provider）
function App() {
  return (
    <ToastProvider>
      <AppContent />
    </ToastProvider>
  );
}

export default App;