import React, { useState } from 'react';

interface Device {
  id: string;
  type: string;
  model: string;
  name: string;
  ip: string;
  port: number;
  isWifi: boolean;
}

interface DevicePanelProps {
  devices: Device[];
  selectedDevice: string | null;
  onRefresh: () => void;
  onSelect: (deviceId: string) => void;
  onConnectWifi: (ip: string, port: number) => Promise<void>;
  onDisconnect: (deviceId: string) => void;
  loading?: boolean;
}

// WiFi 连接弹窗组件 - 内部管理连接状态
const WifiConnectModal: React.FC<{
  onConnect: (ip: string, port: number) => Promise<void>;
  onClose: () => void;
}> = ({ onConnect, onClose }) => {
  const [ip, setIp] = useState('');
  const [port, setPort] = useState('5555');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  const handleConnect = async () => {
    if (!ip || !port) {
      setError('请输入 IP 地址和端口');
      return;
    }

    // 验证端口格式
    const portNum = parseInt(port);
    if (isNaN(portNum) || portNum < 1 || portNum > 65535) {
      setError('端口必须是 1-65535 之间的数字');
      return;
    }

    setLoading(true);
    setError(null);
    setSuccess(false);

    try {
      await onConnect(ip, portNum);
      setSuccess(true);
      // 成功后延迟关闭弹窗，让用户看到成功状态
      setTimeout(() => {
        onClose();
      }, 800);
    } catch (err) {
      setError(err instanceof Error ? err.message : '连接失败');
      setLoading(false);
    }
  };

  // 处理输入变化时清除错误
  const handleIpChange = (value: string) => {
    setIp(value);
    if (error) setError(null);
  };

  const handlePortChange = (value: string) => {
    setPort(value);
    if (error) setError(null);
  };

  return (
    <div className="fixed inset-0 flex items-center justify-center z-modal">
      {/* 背景遮罩 */}
      <div
        className="absolute inset-0 bg-black/50 backdrop-blur-sm"
        onClick={loading ? undefined : onClose}
      />

      {/* 弹窗 */}
      <div className="relative bg-dark-surface border border-dark-border rounded-lg w-[360px] shadow-xl animate-fade-in">
        {/* 头部 */}
        <div className="flex items-center justify-between p-4 border-b border-dark-border-subtle">
          <h2 className="text-base font-semibold flex items-center gap-2">
            <svg className="w-5 h-5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.141 0M1.394 9.394c5.857-5.857 15.355-5.857 21.213 0" />
            </svg>
            WiFi 连接设备
          </h2>
          <button
            className="text-text-muted hover:text-text-primary transition-colors disabled:opacity-50"
            onClick={onClose}
            disabled={loading}
          >
            <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {/* 内容 */}
        <div className="p-4 space-y-4">
          {/* 成功状态 */}
          {success && (
            <div className="p-3 bg-green-900/50 border border-green-500 rounded-md flex items-center gap-3 animate-fade-in">
              <svg className="w-5 h-5 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
              </svg>
              <span className="text-green-200">连接成功！</span>
            </div>
          )}

          {/* 错误提示 */}
          {error && (
            <div className="p-3 bg-red-900/50 border border-red-500 rounded-md flex items-start gap-3 animate-fade-in">
              <svg className="w-5 h-5 text-red-400 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <div className="flex-grow">
                <span className="text-red-200 text-sm">{error}</span>
              </div>
              <button
                className="text-red-300 hover:text-red-100 flex-shrink-0"
                onClick={() => setError(null)}
              >
                <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          )}

          {/* IP 输入 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">设备 IP 地址</label>
            <input
              type="text"
              className="input input-mono w-full"
              placeholder="192.168.1.100"
              value={ip}
              onChange={(e) => handleIpChange(e.target.value)}
              disabled={loading || success}
              autoFocus={!loading && !success}
            />
          </div>

          {/* 端口输入 */}
          <div>
            <label className="block text-sm text-text-secondary mb-2">端口</label>
            <input
              type="text"
              className="input input-mono w-full"
              placeholder="5555"
              value={port}
              onChange={(e) => handlePortChange(e.target.value)}
              disabled={loading || success}
            />
          </div>

          {/* 提示信息 */}
          <div className="p-3 bg-bg-tertiary/50 rounded-md space-y-2">
            <div className="flex items-start gap-2">
              <svg className="w-4 h-4 text-text-muted mt-0.5 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <div className="text-xs text-text-muted space-y-1">
                <p>确保手机已开启无线调试，并与电脑处于同一网络</p>
                <p>首次连接需先 USB 连接后执行：</p>
                <code className="block mt-1 px-2 py-1 bg-bg-primary rounded font-mono text-text-secondary">
                  adb tcpip 5555
                </code>
              </div>
            </div>
          </div>
        </div>

        {/* 底部按钮 */}
        <div className="flex gap-3 p-4 border-t border-dark-border-subtle">
          <button
            className="btn btn-secondary btn-md flex-1"
            onClick={onClose}
            disabled={loading}
          >
            取消
          </button>
          <button
            className="btn btn-primary btn-md flex-1"
            onClick={handleConnect}
            disabled={loading || success}
          >
            {loading ? (
              <div className="flex items-center justify-center gap-2">
                <span className="spinner" />
                <span>连接中...</span>
              </div>
            ) : success ? (
              <div className="flex items-center justify-center gap-2">
                <svg className="w-5 h-5 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                </svg>
                <span>已连接</span>
              </div>
            ) : (
              '连接'
            )}
          </button>
        </div>
      </div>
    </div>
  );
};

const DevicePanel: React.FC<DevicePanelProps> = ({
  devices,
  selectedDevice,
  onRefresh,
  onSelect,
  onConnectWifi,
  onDisconnect,
  loading = false,
}) => {
  const [showWifiModal, setShowWifiModal] = useState(false);

  return (
    <div className="panel">
      {/* 面板标题 */}
      <div className="panel-header flex items-center justify-between">
        <span>设备列表</span>
        <div className="flex gap-1">
          {/* 添加 WiFi 设备按钮 */}
          <button
            className="btn btn-primary btn-sm"
            onClick={() => setShowWifiModal(true)}
            disabled={loading}
            title="添加 WiFi 设备"
          >
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
            </svg>
          </button>
          {/* 刷新按钮 */}
          <button
            className="btn btn-secondary btn-sm"
            onClick={onRefresh}
            disabled={loading}
            title="刷新设备列表"
          >
            <svg className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
                d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        </div>
      </div>

      {/* 设备列表 */}
      <div className="space-y-2">
        {loading && devices.length === 0 ? (
          <div className="flex items-center justify-center py-8">
            <span className="spinner" />
            <span className="ml-3 text-sm text-text-muted">检测设备...</span>
          </div>
        ) : devices.length === 0 ? (
          <div className="py-6 text-center">
            <svg className="w-12 h-12 mx-auto mb-2 text-text-muted opacity-50" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z" />
            </svg>
            <p className="text-sm text-text-muted">未检测到设备</p>
            <p className="text-xs text-text-muted mt-1">请连接手机或点击 + 添加 WiFi 设备</p>
          </div>
        ) : (
          devices.map((device) => (
            <div
              key={device.id}
              className={`p-3 rounded-md border cursor-pointer transition-all duration-150 group ${
                selectedDevice === device.id
                  ? 'border-accent-primary bg-accent-primary/10 shadow-sm'
                  : 'border-dark-border-subtle hover:border-dark-border hover:bg-bg-hover'
              }`}
              onClick={() => onSelect(device.id)}
            >
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  {device.isWifi ? (
                    <svg className="w-4 h-4 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.141 0M1.394 9.394c5.857-5.857 15.355-5.857 21.213 0" />
                    </svg>
                  ) : (
                    <svg className="w-4 h-4 text-text-muted" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z" />
                    </svg>
                  )}
                  <span className="text-sm font-medium">{device.model || device.id}</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className={`tag ${device.type === 'device' ? 'tag-success' : 'tag-error'}`}>
                    {device.type === 'device' ? '在线' : device.type}
                  </span>
                  {/* WiFi 设备断开按钮 */}
                  {device.isWifi && (
                    <button
                      className="opacity-0 group-hover:opacity-100 transition-opacity text-text-muted hover:text-red-400"
                      onClick={(e) => {
                        e.stopPropagation();
                        onDisconnect(device.id);
                      }}
                      title="断开连接"
                    >
                      <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                      </svg>
                    </button>
                  )}
                </div>
              </div>
              {device.isWifi && (
                <div className="mt-1 text-xs text-text-muted font-mono pl-6">
                  {device.ip}:{device.port}
                </div>
              )}
            </div>
          ))
        )}
      </div>

      {/* WiFi 连接弹窗 */}
      {showWifiModal && (
        <WifiConnectModal
          onConnect={onConnectWifi}
          onClose={() => setShowWifiModal(false)}
        />
      )}
    </div>
  );
};

export default DevicePanel;