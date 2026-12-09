import { Bell, Grid, Monitor, Network, Settings } from 'lucide-react';
import type { NavTab } from '../types/lan';

interface SidebarProps {
  activeTab: NavTab;
  unreadAlerts: number;
  lastScanAt: number;
  onSelectTab: (tab: NavTab) => void;
}

export function Sidebar({
  activeTab,
  unreadAlerts,
  lastScanAt,
  onSelectTab,
}: SidebarProps) {
  const items: Array<{ id: NavTab; label: string; icon: typeof Monitor; badge?: number }> = [
    { id: 'devices', label: '裝置總覽', icon: Monitor },
    { id: 'map', label: '網路地圖', icon: Grid },
    { id: 'ports', label: 'Port 與服務', icon: Network },
    { id: 'alerts', label: '變動與告警', icon: Bell, badge: unreadAlerts },
    { id: 'settings', label: '設定與匯出', icon: Settings },
  ];

  const lastScanText = lastScanAt
    ? new Date(lastScanAt).toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      })
    : '尚未掃描';

  return (
    <aside className="sidebar" aria-label="主導覽">
      <nav className="nav-list">
        {items.map((item) => {
          const Icon = item.icon;
          const isActive = activeTab === item.id;
          return (
            <button
              key={item.id}
              type="button"
              className={`nav-item ${isActive ? 'active' : ''}`}
              onClick={() => onSelectTab(item.id)}
            >
              <span className="nav-item-label">
                <Icon size={15} />
                <span>{item.label}</span>
              </span>
              {item.badge !== undefined && item.badge > 0 && (
                <span className="nav-badge">{item.badge > 99 ? '99+' : item.badge}</span>
              )}
            </button>
          );
        })}
      </nav>

      <div className="sidebar-footer">
        <div>
          上次掃描：<span className="tabular-mono">{lastScanText}</span>
        </div>
        <div style={{ opacity: 0.75 }}>快捷鍵：Ctrl+K 搜尋 · Ctrl+R 掃描</div>
      </div>
    </aside>
  );
}
