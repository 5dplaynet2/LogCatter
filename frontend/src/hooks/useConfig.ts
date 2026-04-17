import { useState, useEffect, useCallback } from 'react';
import { GetConfig, SetConfig } from '../../wailsjs/go/main/App';

interface Config {
  adbPath: string;
  maxLogLines: number;
  fontSize: number;
  autoScroll: boolean;
  theme: string;
}

export function useConfig() {
  const [config, setConfig] = useState<Config | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // 加载配置
  const loadConfig = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await GetConfig();
      setConfig(result as Config);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Load config failed');
    } finally {
      setLoading(false);
    }
  }, []);

  // 更新配置
  const updateConfig = useCallback(async (newConfig: Config) => {
    setLoading(true);
    setError(null);
    try {
      await SetConfig(newConfig);
      setConfig(newConfig);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Save config failed');
    } finally {
      setLoading(false);
    }
  }, []);

  // 初始加载
  useEffect(() => {
    loadConfig();
  }, [loadConfig]);

  return {
    config,
    loading,
    error,
    loadConfig,
    updateConfig,
  };
}