import React from 'react';

interface HeaderProps {
  isConnected: boolean;
  deviceName: string;
  onSettingsClick: () => void;
}

const Header: React.FC<HeaderProps> = ({ isConnected, deviceName, onSettingsClick }) => {
  return (
    <header className="flex items-center justify-between h-14 px-4 bg-dark-surface border-b border-dark-border-subtle">
      {/* Logo & Title */}
      <div className="flex items-center gap-3">
        <div className="flex items-center justify-center w-10 h-10 rounded-xl bg-gradient-to-br from-green-500 to-emerald-600 shadow-lg shadow-green-500/20">
          <svg className="w-6 h-6 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
        </div>
        <div>
          <h1 className="text-lg font-semibold tracking-tight">LogCatter</h1>
          <p className="text-xs text-text-muted -mt-0.5">Android Logcat 分析工具</p>
        </div>
      </div>

      {/* Device Status */}
      <div className="flex items-center gap-3 px-3 py-1.5 rounded-full bg-bg-tertiary/50">
        <span className={`status-dot ${isConnected ? 'connected' : 'disconnected'}`} />
        <span className={`text-sm ${isConnected ? 'text-status-success' : 'text-text-muted'}`}>
          {isConnected ? deviceName : '未连接'}
        </span>
      </div>

      {/* Settings Button */}
      <button
        className="btn btn-secondary btn-sm flex items-center gap-2"
        onClick={onSettingsClick}
      >
        <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
            d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
        </svg>
        <span>设置</span>
      </button>
    </header>
  );
};

export default Header;