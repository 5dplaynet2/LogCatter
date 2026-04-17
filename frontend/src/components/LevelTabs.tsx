import React from 'react';

// 日志级别配置 - 包含背景色（选中状态使用）
const LOG_LEVELS = [
  { level: 'V', name: 'Verbose', color: '#9E9E9E', bgColor: 'rgba(158, 158, 158, 0.15)', hoverBg: 'rgba(158, 158, 158, 0.25)' },
  { level: 'D', name: 'Debug', color: '#64B5F6', bgColor: 'rgba(100, 181, 246, 0.15)', hoverBg: 'rgba(100, 181, 246, 0.25)' },
  { level: 'I', name: 'Info', color: '#81C784', bgColor: 'rgba(129, 199, 132, 0.15)', hoverBg: 'rgba(129, 199, 132, 0.25)' },
  { level: 'W', name: 'Warning', color: '#FFB74D', bgColor: 'rgba(255, 183, 77, 0.15)', hoverBg: 'rgba(255, 183, 77, 0.25)' },
  { level: 'E', name: 'Error', color: '#E57373', bgColor: 'rgba(229, 115, 115, 0.15)', hoverBg: 'rgba(229, 115, 115, 0.25)' },
  { level: 'F', name: 'Fatal', color: '#F48FB1', bgColor: 'rgba(244, 143, 177, 0.15)', hoverBg: 'rgba(244, 143, 177, 0.25)' },
];

interface LevelTabsProps {
  selectedLevels: string[];
  onLevelChange: (levels: string[]) => void;
  counts: Record<string, number>;
}

const LevelTabs: React.FC<LevelTabsProps> = ({ selectedLevels, onLevelChange, counts }) => {
  // 切换日志级别 - 单选模式，点击只显示该级别
  const handleLevelClick = (level: string) => {
    if (selectedLevels.includes(level) && selectedLevels.length === 1) {
      // 如果当前只选中了这一个级别，则恢复全选
      onLevelChange(['V', 'D', 'I', 'W', 'E', 'F']);
    } else if (selectedLevels.includes(level)) {
      // 如果已选中但不是唯一选中，取消选中
      onLevelChange(selectedLevels.filter(l => l !== level));
    } else {
      // 未选中，添加选中
      onLevelChange([...selectedLevels, level]);
    }
  };

  // 全选/全不选
  const allSelected = selectedLevels.length === LOG_LEVELS.length;
  const handleToggleAll = () => {
    if (allSelected) {
      onLevelChange([]); // 全不选
    } else {
      onLevelChange(['V', 'D', 'I', 'W', 'E', 'F']); // 全选
    }
  };

  return (
    <div className="level-tabs">
      {/* 全选按钮 */}
      <button
        className={`level-tab-all ${allSelected ? 'selected' : ''}`}
        onClick={handleToggleAll}
        title={allSelected ? '取消全选' : '全选'}
      >
        ALL
      </button>

      {/* 分隔符 */}
      <div className="level-tabs-divider" />

      {/* 级别按钮 */}
      {LOG_LEVELS.map(({ level, name, color, bgColor, hoverBg }) => {
        const isSelected = selectedLevels.includes(level);
        const count = counts[level] || 0;

        return (
          <button
            key={level}
            className={`level-tab ${isSelected ? 'selected' : ''}`}
            style={{
              color: isSelected ? color : undefined,
              backgroundColor: isSelected ? bgColor : undefined,
            }}
            onMouseEnter={(e) => {
              if (isSelected) {
                e.currentTarget.style.backgroundColor = hoverBg;
              }
            }}
            onMouseLeave={(e) => {
              if (isSelected) {
                e.currentTarget.style.backgroundColor = bgColor;
              }
            }}
            onClick={() => handleLevelClick(level)}
            title={`${name} (${count}条)`}
          >
            <span className="level-tab-label">{level}</span>
            {count > 0 && (
              <span className="level-tab-count">{count > 999 ? '999+' : count}</span>
            )}
          </button>
        );
      })}
    </div>
  );
};

export default LevelTabs;