import { Bell, Globe, Grid, Monitor, Network, PictureInPicture2, Power, Settings, Wrench } from 'lucide-react';
import type { NavTab, WanHeartbeat } from '../types/lan';

interface SidebarProps {
  activeTab: NavTab;
  unreadAlerts: number;
  lastScanAt: number;
  wanHeartbeat: WanHeartbeat | null;
  closeToBackground: boolean;
  onSelectTab: (tab: NavTab) => void;
  onToggleMini: () => void;
  onQuitApp: () => void;
}

export function Sidebar({
  activeTab,
  unreadAlerts,
  lastScanAt,
  wanHeartbeat,
  closeToBackground,
  onSelectTab,
  onToggleMini,
  onQuitApp,
}: SidebarProps) {
  const items: Array<{ id: NavTab; label: string; icon: typeof Monitor; badge?: number }> = [
    { id: 'devices', label: '裝置總覽', icon: Monitor },
    { id: 'map', label: '網路地圖', icon: Grid },
    { id: 'ports', label: 'Port 與服務', icon: Network },
    { id: 'alerts', label: '變動與告警', icon: Bell, badge: unreadAlerts },
    { id: 'wan', label: '外網診斷', icon: Globe },
    { id: 'toolbox', label: 'VLAN / 百寶箱', icon: Wrench },
    { id: 'settings', label: '設定與匯出', icon: Settings },
  ];

  const lastScanText = lastScanAt
    ? new Date(lastScanAt).toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      })
    : '尚未掃描';

  const wanOnline = wanHeartbeat?.online ?? false;
  const wanChecked = Boolean(wanHeartbeat && wanHeartbeat.checkedAt > 0);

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
        <button
          type="button"
          className={`wan-status-pill ${
            !wanChecked ? 'wan-checking' : wanOnline ? 'wan-online' : 'wan-offline'
          }`}
          onClick={() => onSelectTab('wan')}
          title="每 30 秒自動探測 1.1.1.1，點擊前往外網診斷工具箱"
        >
          <span
            className={`status-dot ${
              !wanChecked ? 'scanning' : wanOnline ? 'online' : 'offline'
            }`}
            style={
              wanChecked && !wanOnline
                ? { background: 'var(--status-danger)', borderColor: 'var(--status-danger)' }
                : undefined
            }
          />
          <span style={{ fontWeight: 500 }}>
            {!wanChecked ? '外網檢查中...' : wanOnline ? '外網正常' : '外網中斷'}
          </span>
          {wanChecked && wanOnline && (
            <span className="tabular-mono" style={{ marginLeft: 'auto', opacity: 0.9 }}>
              {wanHeartbeat!.rttMs.toFixed(1)} ms
            </span>
          )}
        </button>

        <div style={{ marginTop: '6px' }}>
          上次掃描：<span className="tabular-mono">{lastScanText}</span>
        </div>
        <div style={{ opacity: 0.75 }}>快捷鍵：Ctrl+K 搜尋 · ↑↓/Enter 選取 · Ctrl+R 掃描</div>

        <button
          type="button"
          className="sidebar-mini-btn"
          onClick={onToggleMini}
          title="開啟／隱藏浮動監控小視窗"
        >
          <PictureInPicture2 size={12} />
          <span>浮動監控小視窗</span>
        </button>

        {closeToBackground && (
          <button
            type="button"
            className="sidebar-quit-btn"
            onClick={onQuitApp}
            title="完全結束 LAN Radar 與背景監控"
          >
            <Power size={12} />
            <span>結束背景監控</span>
          </button>
        )}
      </div>
    </aside>
  );
}
