/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        // UI 基础颜色
        'dark-bg': '#0F172A',
        'dark-surface': '#1E293B',
        'dark-border': '#475569',
        'dark-border-subtle': '#334155',
        
        // 日志级别颜色
        'log-verbose': '#9E9E9E',
        'log-debug': '#2196F3',
        'log-info': '#4CAF50',
        'log-warning': '#FF9800',
        'log-error': '#F44336',
        'log-fatal': '#E91E63',
        
        // 状态颜色
        'status-success': '#22C55E',
        'status-warning': '#F59E0B',
        'status-error': '#EF4444',
        'status-info': '#3B82F6',
        'status-loading': '#6366F1',
        
        // CTA
        'cta': '#22C55E',
        'cta-hover': '#16A34A',
      },
      fontFamily: {
        'mono': ['JetBrains Mono', 'Consolas', 'Monaco', 'monospace'],
        'sans': ['IBM Plex Sans', 'Inter', 'system-ui', 'sans-serif'],
      },
      spacing: {
        '18': '4.5rem',
      },
      zIndex: {
        'dropdown': '10',
        'sticky': '20',
        'overlay': '30',
        'modal': '40',
        'toast': '50',
      },
      animation: {
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
      },
      transitionDuration: {
        '150': '150ms',
        '250': '250ms',
      },
    },
  },
  plugins: [],
}