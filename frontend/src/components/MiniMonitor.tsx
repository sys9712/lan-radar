import { useEffect, useMemo, useState } from 'react';
import { Bell, Maximize2, Pin, Play, Square } from 'lucide-react';
import { api } from '../lib/bridge';
import { loadUIPrefs } from '../lib/uiPrefs';
import type { DashboardSummary, Host, ScanProgress, WanHeartbeat } from '../types/lan';

const IDLE_PROGRESS: ScanProgress = {
  scanning: false,
  phase: 'idle',
  current: 0,
  total: 0,
  percent: 0,
  message: '',
  onlineFound: 0,
};

export function MiniMonitor() {
  const [hosts, setHosts] = useState<Host[]>([]);
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [wan, setWan] = useState<WanHeartbeat | null>(null);
  const [progress, setProgress] = useState<ScanProgress>(IDLE_PROGRESS);
  const [alwaysOnTop, setAlwaysOnTop] = useState(false);

  useEffect(() => {
    const applyTheme = () => {
      document.documentElement.setAttribute('data-theme', loadUIPrefs().theme);
    };
    applyTheme();
    const onStorage = () => applyTheme();
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
  }, []);

  useEffect(() => {
    let active = true;

    const offHosts = api.onHostsUpdated((list) => setHosts(list));
    const offSummary = api.onSummaryUpdated((sum) => setSummary(sum));
    const offWan = api.onWANHeartbeat((hb) => setWan(hb));
    const offProgress = api.onScanProgress((p) => setProgress(p));
    const offPin = api.onMiniAlwaysOnTop((onTop) => setAlwaysOnTop(onTop));

    (async () => {
      try {
        const [h, s, hb, onTop] = await Promise.all([
          api.getHosts(),
          api.getSummary(),
          api.getWANHeartbeat(),
          api.getMiniAlwaysOnTop(),
        ]);
        if (!active) return;
        setHosts(h);
        setSummary(s);
        setWan(hb);
        setAlwaysOnTop(onTop);
      } catch {
        // ignore startup load errors in mini window
      }
    })();

    return () => {
      active = false;
      offHosts();
      offSummary();
      offWan();
      offProgress();
      offPin();
    };
  }, []);

  const pinnedHosts = useMemo(
    () =>
      hosts
        .filter((h) => h.pinned)
        .sort((a, b) => Number(b.online) - Number(a.online) || a.ip.localeCompare(b.ip)),
    [hosts]
  );

  const onlineCount = summary?.onlineHosts ?? hosts.filter((h) => h.online).length;
  const totalCount = summary?.totalHosts ?? hosts.length;
  const unreadAlerts = summary?.unreadAlerts ?? 0;
  const wanChecked = Boolean(wan && wan.checkedAt > 0);
  const wanOnline = wan?.online ?? false;

  const handleToggleTop = async () => {
    const next = await api.setMiniAlwaysOnTop(!alwaysOnTop);
    setAlwaysOnTop(next);
  };

  const handleScanToggle = async () => {
    if (progress.scanning) {
      await api.stopScan();
      return;
    }
    const cfg = await api.getConfig();
    await api.startScan(cfg.cidr, cfg.portPreset, cfg.customPorts);
  };

  return (
    <div className="mini-monitor">
      <header className="mini-header">
        <div className="mini-brand">
          <img src="/appicon.png" alt="LAN Radar" width={18} height={18} style={{ borderRadius: '4px' }} />
          <span>LAN Radar</span>
        </div>
        <div className="mini-header-actions">
          <button
            type="button"
            className={`btn btn-icon btn-sm ${alwaysOnTop ? 'mini-pin-active' : ''}`}
            onClick={() => void handleToggleTop()}
            title={alwaysOnTop ? '取消置頂' : '視窗置頂'}
            aria-label={alwaysOnTop ? '取消置頂' : '視窗置頂'}
          >
            <Pin size={12} fill={alwaysOnTop ? 'currentColor' : 'none'} />
          </button>
          <button
            type="button"
            className="btn btn-icon btn-sm"
            onClick={() => void api.showMainWindow()}
            title="展開主視窗"
            aria-label="展開主視窗"
          >
            <Maximize2 size={12} />
          </button>
        </div>
      </header>

      <div className="mini-metrics">
        <div
          className={`mini-metric-card ${
            !wanChecked ? '' : wanOnline ? 'is-ok' : 'is-bad'
          }`}
        >
          <span className="mini-metric-label">外網</span>
          <span className="mini-metric-value tabular-mono">
            {!wanChecked ? '—' : wanOnline ? `${wan!.rttMs.toFixed(0)}ms` : '中斷'}
          </span>
        </div>
        <div className="mini-metric-card">
          <span className="mini-metric-label">在線裝置</span>
          <span className="mini-metric-value tabular-mono">
            {onlineCount}/{totalCount}
          </span>
        </div>
        <div className={`mini-metric-card ${unreadAlerts > 0 ? 'is-warn' : ''}`}>
          <span className="mini-metric-label">
            <Bell size={10} style={{ marginRight: '3px', verticalAlign: '-1px' }} />
            告警
          </span>
          <span className="mini-metric-value tabular-mono">{unreadAlerts}</span>
        </div>
      </div>

      <div className="mini-host-list">
        <div className="mini-section-title">已釘選主機 ({pinnedHosts.length})</div>
        {pinnedHosts.length === 0 ? (
          <div className="mini-empty">尚未釘選主機，請在主視窗點選圖釘。</div>
        ) : (
          <div className="mini-rows">
            {pinnedHosts.map((h) => (
              <div key={h.id} className="mini-row" title={h.ip}>
                <span className={`status-dot ${h.online ? 'online' : 'offline'}`} />
                <span className="mini-row-name">{h.customName || h.hostname || h.ip}</span>
                <span className="mini-row-rtt tabular-mono">
                  {h.online ? `${h.rttMs.toFixed(1)}ms` : '離線'}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>

      <footer className="mini-footer">
        <button
          type="button"
          className={`btn btn-sm ${progress.scanning ? 'btn-danger' : 'btn-primary'}`}
          style={{ flex: 1, justifyContent: 'center' }}
          onClick={() => void handleScanToggle()}
        >
          {progress.scanning ? (
            <>
              <Square size={11} fill="currentColor" />
              <span>停止 {Math.round(progress.percent)}%</span>
            </>
          ) : (
            <>
              <Play size={11} fill="currentColor" />
              <span>立即掃描</span>
            </>
          )}
        </button>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => void api.showMainWindow()}
        >
          主視窗
        </button>
      </footer>
    </div>
  );
}
