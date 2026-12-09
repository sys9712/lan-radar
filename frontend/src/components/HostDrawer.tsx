import { useEffect, useState } from 'react';
import {
  Check,
  Copy,
  RefreshCw,
  Save,
  Trash2,
  X,
} from 'lucide-react';
import type { Host } from '../types/lan';
import { Sparkline } from './Sparkline';

interface HostDrawerProps {
  host: Host;
  defaultCustomPorts: string;
  onClose: () => void;
  onSaveMeta: (hostId: string, customName: string, note: string) => Promise<void>;
  onDeepScan: (hostId: string, preset: string, customPorts: string) => Promise<void>;
  onDelete: (hostId: string) => Promise<void>;
}

export function HostDrawer({
  host,
  defaultCustomPorts,
  onClose,
  onSaveMeta,
  onDeepScan,
  onDelete,
}: HostDrawerProps) {
  const [customName, setCustomName] = useState(host.customName);
  const [note, setNote] = useState(host.note);
  const [copied, setCopied] = useState(false);
  const [savingMeta, setSavingMeta] = useState(false);
  const [deepScanning, setDeepScanning] = useState(false);
  const [scanPreset, setScanPreset] = useState<'top100' | 'custom'>('top100');
  const [customPortRange, setCustomPortRange] = useState(defaultCustomPorts);

  useEffect(() => {
    setCustomName(host.customName);
    setNote(host.note);
  }, [host.id, host.customName, host.note]);

  const handleCopyIP = async () => {
    try {
      await navigator.clipboard.writeText(host.ip);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1400);
    } catch {
      // ignore clipboard errors in restricted environments
    }
  };

  const handleSaveMeta = async () => {
    setSavingMeta(true);
    try {
      await onSaveMeta(host.id, customName, note);
    } finally {
      setSavingMeta(false);
    }
  };

  const handleDeepScan = async () => {
    setDeepScanning(true);
    try {
      await onDeepScan(host.id, scanPreset, customPortRange);
    } finally {
      setDeepScanning(false);
    }
  };

  return (
    <aside className="host-drawer" aria-label="主機詳情">
      <div className="drawer-header">
        <div style={{ minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span className={`status-dot ${host.online ? 'online' : 'offline'}`} />
            <span
              className="tabular-mono"
              style={{ fontSize: '16px', fontWeight: 600 }}
            >
              {host.ip}
            </span>
            <button
              type="button"
              className="btn btn-icon btn-sm"
              onClick={handleCopyIP}
              title="複製 IP 位址"
              aria-label="複製 IP 位址"
            >
              {copied ? <Check size={13} style={{ color: 'var(--status-online)' }} /> : <Copy size={13} />}
            </button>
          </div>
          <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginTop: '3px' }}>
            {host.customName || host.hostname || host.vendor || '未知裝置'}
          </div>
        </div>

        <button
          type="button"
          className="btn btn-icon btn-sm"
          onClick={onClose}
          title="關閉詳情 (Esc)"
          aria-label="關閉主機詳情"
        >
          <X size={15} />
        </button>
      </div>

      <div className="drawer-body">
        {/* Hardware & Identity */}
        <div className="drawer-section">
          <div className="drawer-section-title">硬體與網路識別</div>
          <div className="info-grid">
            <span className="info-label">MAC 位址</span>
            <span className="info-value tabular-mono">{host.mac || '無法取得（跨網段）'}</span>
            <span className="info-label">網卡廠商</span>
            <span className="info-value">{host.vendor || '未知廠商'}</span>
            <span className="info-label">主機名稱</span>
            <span className="info-value">{host.hostname || '—'}</span>
            <span className="info-label">首次發現</span>
            <span className="info-value tabular-mono">
              {host.firstSeen ? new Date(host.firstSeen).toLocaleString() : '—'}
            </span>
            <span className="info-label">最後在線</span>
            <span className="info-value tabular-mono">
              {host.lastSeen ? new Date(host.lastSeen).toLocaleString() : '—'}
            </span>
          </div>
        </div>

        {/* Latency Telemetry */}
        <div className="drawer-section">
          <div className="drawer-section-title">網路延遲與健康度</div>
          <div className="latency-box">
            <div className="latency-stats">
              <div className="latency-stat-item">
                <span className="latency-stat-label">平均 RTT</span>
                <span className="latency-stat-val">
                  {host.online ? `${host.rttMs.toFixed(1)} ms` : '—'}
                </span>
              </div>
              <div className="latency-stat-item">
                <span className="latency-stat-label">最小</span>
                <span className="latency-stat-val">
                  {host.online ? `${host.minRttMs.toFixed(1)} ms` : '—'}
                </span>
              </div>
              <div className="latency-stat-item">
                <span className="latency-stat-label">最大</span>
                <span className="latency-stat-val">
                  {host.online ? `${host.maxRttMs.toFixed(1)} ms` : '—'}
                </span>
              </div>
              <div className="latency-stat-item">
                <span className="latency-stat-label">封包遺失</span>
                <span
                  className="latency-stat-val"
                  style={{
                    color: host.lossPct > 0 ? 'var(--status-danger)' : 'var(--status-online)',
                  }}
                >
                  {host.lossPct.toFixed(0)}%
                </span>
              </div>
            </div>
            <Sparkline samples={host.latencyHistory} width={360} height={64} showArea />
          </div>
        </div>

        {/* Deep Port Scan */}
        <div className="drawer-section">
          <div className="drawer-section-title">
            <span>開放 Port 與服務 ({host.ports.length})</span>
          </div>

          <div style={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
            <select
              className="control-select"
              style={{ height: '28px', fontSize: '12px' }}
              value={scanPreset}
              onChange={(e) => setScanPreset(e.target.value as 'top100' | 'custom')}
              disabled={deepScanning}
            >
              <option value="top100">深度 Top 100</option>
              <option value="custom">自訂區間</option>
            </select>
            {scanPreset === 'custom' && (
              <input
                type="text"
                className="control-input tabular-mono"
                style={{ height: '28px', flex: 1, fontSize: '12px' }}
                value={customPortRange}
                onChange={(e) => setCustomPortRange(e.target.value)}
                placeholder="1-1024, 8080"
                disabled={deepScanning}
              />
            )}
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={handleDeepScan}
              disabled={deepScanning}
              style={{ marginLeft: 'auto' }}
            >
              <RefreshCw size={12} className={deepScanning ? 'spin' : ''} />
              {deepScanning ? '掃描中...' : '單機深度掃描'}
            </button>
          </div>

          {host.ports.length === 0 ? (
            <div
              style={{
                padding: '12px',
                background: 'var(--bg-subtle)',
                border: '1px solid var(--border-subtle)',
                borderRadius: 'var(--radius-md)',
                color: 'var(--text-muted)',
                fontSize: '12px',
              }}
            >
              目前未偵測到開放的 TCP Port，可嘗試上方「單機深度掃描」。
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '6px' }}>
              {host.ports.map((p) => (
                <div key={p.port} className="drawer-port-row">
                  <div style={{ minWidth: 0 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                      <span
                        className={`port-pill ${p.risk === 'sensitive' ? 'sensitive' : ''}`}
                      >
                        {p.risk === 'sensitive' && <span className="port-pill-dot" />}
                        {p.port} / {p.protocol.toUpperCase()}
                      </span>
                      <span style={{ fontWeight: 600, fontSize: '12.5px' }}>{p.service}</span>
                    </div>
                    {p.banner && <div className="drawer-port-banner">{p.banner}</div>}
                  </div>
                  {p.risk === 'sensitive' && (
                    <span
                      style={{
                        fontSize: '10.5px',
                        color: 'var(--status-warning)',
                        whiteSpace: 'nowrap',
                      }}
                    >
                      敏感埠
                    </span>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Custom Name & Note */}
        <div className="drawer-section">
          <div className="drawer-section-title">自訂別名與備註（依 MAC 永久保留）</div>
          <div className="field-row">
            <label className="field-label" htmlFor="host-custom-name">
              裝置別名
            </label>
            <input
              id="host-custom-name"
              type="text"
              className="control-input"
              value={customName}
              onChange={(e) => setCustomName(e.target.value)}
              placeholder="例如：財務部 NAS、主路由器"
            />
          </div>
          <div className="field-row">
            <label className="field-label" htmlFor="host-note">
              管理備註
            </label>
            <textarea
              id="host-note"
              className="control-input"
              style={{ height: '64px', padding: '8px 10px', resize: 'vertical' }}
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="記錄設備位置、負責人或用途..."
            />
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: '4px' }}>
            <button
              type="button"
              className="btn btn-danger btn-sm"
              onClick={() => onDelete(host.id)}
            >
              <Trash2 size={12} />
              移除紀錄
            </button>
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={handleSaveMeta}
              disabled={savingMeta}
            >
              <Save size={12} />
              {savingMeta ? '儲存中...' : '儲存備註'}
            </button>
          </div>
        </div>
      </div>
    </aside>
  );
}
