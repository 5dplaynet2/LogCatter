import { useState, useEffect, useCallback } from 'react';
import {
  ListDevices,
  ConnectDevice,
  DisconnectDevice,
  SelectDevice,
  CheckAdbAvailable
} from '../../wailsjs/go/main/App';

interface Device {
  id: string;
  type: string;
  model: string;
  name: string;
  ip: string;
  port: number;
  isWifi: boolean;
}

export function useDevice() {
  const [devices, setDevices] = useState<Device[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 检查 ADB 是否可用
  const checkAdb = useCallback(async () => {
    try {
      const result = await CheckAdbAvailable();
      if (!result.available) {
        setError(result.message);
      }
      return result;
    } catch (err) {
      setError(err instanceof Error ? err.message : 'ADB check failed');
      return { available: false, message: 'ADB check failed' };
    }
  }, []);

  // 刷新设备列表
  const refreshDevices = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await ListDevices();
      // 转换类型
      const deviceList: Device[] = (result || []).map((d: any) => ({
        id: d.id || '',
        type: d.type || '',
        model: d.model || '',
        name: d.name || '',
        ip: d.ip || '',
        port: d.port || 0,
        isWifi: d.isWifi || false,
      }));
      setDevices(deviceList);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to list devices');
      setDevices([]);
    } finally {
      setLoading(false);
    }
  }, []);

  // WiFi 连接 - 不设置全局 error，让调用者自行处理
  const connectWifi = useCallback(async (ip: string, port: number) => {
    console.log('[useDevice] connectWifi called with:', { ip, port });
    setLoading(true);
    try {
      console.log('[useDevice] Calling ConnectDevice...');
      await ConnectDevice(ip, port);
      console.log('[useDevice] ConnectDevice success, refreshing devices...');
      await refreshDevices();
    } catch (err) {
      console.error('[useDevice] ConnectDevice error:', err);
      // 重新抛出错误，让弹窗处理，不设置全局 error
      throw err;
    } finally {
      setLoading(false);
    }
  }, [refreshDevices]);

  // 断开连接
  const disconnect = useCallback(async (deviceId: string) => {
    try {
      await DisconnectDevice(deviceId);
      await refreshDevices();
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : '断开失败';
      setError(errorMsg);
      throw new Error(errorMsg);
    }
  }, [refreshDevices]);

  // 选择设备
  const selectDevice = useCallback(async (deviceId: string) => {
    try {
      await SelectDevice(deviceId);
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : '选择设备失败';
      setError(errorMsg);
      throw new Error(errorMsg); // 重新抛出错误
    }
  }, []);

  // 初始加载
  useEffect(() => {
    checkAdb();
    refreshDevices();
  }, [checkAdb, refreshDevices]);

  return {
    devices,
    loading,
    error,
    refreshDevices,
    connectWifi,
    disconnect,
    selectDevice,
    checkAdb,
  };
}