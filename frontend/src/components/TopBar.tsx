import { useEffect, useState } from 'react';
import {
  Clock,
  Moon,
  Play,
  Radar,
  Square,
  Sun,
} from 'lucide-react';
import type { NetworkInterface, ScanConfig, ScanProgress } from '../types/lan';

interface TopBarProps {
  interfaces: NetworkInterface[];
  config: ScanConfig;
  progress: ScanProgress;
  nextScanAt: number;
  theme: 'dark' | 'light';
  onToggleTheme: () => void;
  onCidrChange: (cidr: string) => void;
  onPortPresetChange: (preset: 'top25' | 'top100' | 'custom') => void;
  onAutoIntervalChange: (minutes: number) => void;
  onStartScan: () => void;
  onStopScan: () => void;
}

export function TopBar({
  interfaces,
  config,
  progress,
  nextScanAt,
  theme,
  onToggleTheme,
  onCidrChange,
  onPortPresetChange,
  onAutoIntervalChange,
  onStartScan,
  onStopScan,
}: TopBarProps) {
  const [countdown, setCountdown] = useState('');

  useEffect(() => {
    if (!nextScanAt || config.autoIntervalMin <= 0) {
      setCountdown('');
      return;
    }
    const update = () => {
      const diffSec = Math.max(0, Math.floor((nextScanAt - Date.now()) / 1000));
      const m = Math.floor(diffSec / 60);
      const s = diffSec % 60;
      setCountdown(`${m}:${s.toString().padStart(2, '0')}`);
    };
    update();
    const timer = window.setInterval(update, 1000);
    return () => window.clearInterval(timer);
  }, [nextScanAt, config.autoIntervalMin]);

  return (
    <header className="top-bar">
      <div className="top-bar-left">
        <div className="brand-mark">
          <div className="brand-icon">
            <Radar size={16} />
          </div>
          <span className="brand-title">LAN Radar</span>
        </div>

        <input
          type="text"
          list="lan-interfaces"
          className="control-input cidr-input"
          value={config.cidr}
          onChange={(e) => onCidrChange(e.target.value)}
          placeholder="192.168.1.0/24"
          title="輸入目標網段 CIDR（例如 192.168.1.0/24）或 IP 範圍"
          aria-label="目標網段 CIDR"
          disabled={progress.scanning}
        />
        <datalist id="lan-interfaces">
          {interfaces.map((iface) => (
            <option key={`${iface.name}-${iface.cidr}`} value={iface.cidr}>
              {iface.name} ({iface.ip})
            </option>
          ))}
        </datalist>

        <select
          className="control-select"
          value={config.portPreset}
          onChange={(e) =>
            onPortPresetChange(e.target.value as 'top25' | 'top100' | 'custom')
          }
          disabled={progress.scanning}
          aria-label="Port 掃描預設"
        >
          <option value="top25">常用 Port (Top 25)</option>
          <option value="top100">完整 Port (Top 100)</option>
          <option value="custom">自訂 Port 清單</option>
        </select>

        {progress.scanning ? (
          <button
            type="button"
            className="btn btn-danger"
            onClick={onStopScan}
            title="停止目前掃描 (Ctrl/Cmd + R)"
          >
            <Square size={13} fill="currentColor" />
            停止掃描
          </button>
        ) : (
          <button
            type="button"
            className="btn btn-primary"
            onClick={onStartScan}
            title="開始掃描內網 (Ctrl/Cmd + R)"
          >
            <Play size={13} fill="currentColor" />
            立即掃描
          </button>
        )}
      </div>

      <div className="top-bar-right">
        {progress.scanning && (
          <span
            style={{
              fontSize: '12px',
              color: 'var(--status-info)',
              display: 'inline-flex',
              alignItems: 'center',
              gap: '6px',
              marginRight: '4px',
            }}
          >
            <span className="status-dot scanning" />
            <span className="tabular-mono">{Math.round(progress.percent)}%</span>
            <span style={{ color: 'var(--text-secondary)' }}>{progress.message}</span>
          </span>
        )}

        <div
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: '6px',
          }}
        >
          <Clock size={14} style={{ color: 'var(--text-muted)' }} />
          <select
            className="control-select"
            value={config.autoIntervalMin}
            onChange={(e) => onAutoIntervalChange(Number(e.target.value))}
            aria-label="定時自動掃描間隔"
            title="定時自動掃描週期"
          >
            <option value={0}>手動掃描</option>
            <option value={1}>每 1 分鐘</option>
            <option value={5}>每 5 分鐘</option>
            <option value={15}>每 15 分鐘</option>
            <option value={30}>每 30 分鐘</option>
            <option value={60}>每 60 分鐘</option>
          </select>
          {countdown && !progress.scanning && (
            <span
              className="tabular-mono"
              style={{ fontSize: '11.5px', color: 'var(--text-muted)', minWidth: '38px' }}
              title="距離下次自動掃描"
            >
              {countdown}
            </span>
          )}
        </div>

        <button
          type="button"
          className="btn btn-icon"
          onClick={onToggleTheme}
          title={theme === 'dark' ? '切換至淺色模式' : '切換至深色模式'}
          aria-label="切換深淺色主題"
        >
          {theme === 'dark' ? <Sun size={15} /> : <Moon size={15} />}
        </button>
      </div>

      <div className="scan-progress-track">
        {progress.scanning && (
          <div
            className="scan-progress-fill"
            style={{ width: `${Math.min(100, Math.max(2, progress.percent))}%` }}
          />
        )}
      </div>
    </header>
  );
}
