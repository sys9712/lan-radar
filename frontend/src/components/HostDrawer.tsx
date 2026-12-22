import { useEffect, useState } from 'react';
import {
  Activity,
  Check,
  Copy,
  ExternalLink,
  Pin,
  Power,
  RefreshCw,
  Route,
  Save,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  Terminal,
  Trash2,
  X,
} from 'lucide-react';
import type { DeviceType, Host, LivePingSample, TracerouteHop } from '../types/lan';
import {
  DEVICE_TYPE_META,
  DEVICE_TYPE_OPTIONS,
  getEffectiveDeviceType,
  getWebPortUrl,
} from '../lib/deviceTypes';
import { suggestDeviceName } from '../lib/suggestName';
import { CustomSelect, type SelectOption } from './CustomSelect';
import { Sparkline } from './Sparkline';

interface HostDrawerProps {
  host: Host;
  defaultCustomPorts: string;
  livePingActive: boolean;
  livePingSamples: LivePingSample[];
  onClose: () => void;
  onSaveMeta: (
    hostId: string,
    customName: string,
    note: string,
    customDeviceType: string,
    trusted: boolean,
    pinned: boolean
  ) => Promise<void>;
  onDeepScan: (hostId: string, preset: string, customPorts: string) => Promise<void>;
  onWakeOnLAN: (hostId: string) => Promise<void>;
  onOpenWebURL: (url: string) => Promise<void>;
  onToggleLivePing: (hostId: string) => Promise<void>;
  onRunTraceroute: (hostId: string) => Promise<TracerouteHop[]>;
  onDelete: (hostId: string) => Promise<void>;
}

const DEEP_SCAN_OPTIONS: SelectOption<'top100' | 'custom'>[] = [
  { value: 'top100', label: '深度 Top 100' },
  { value: 'custom', label: '自訂區間' },
];

const DEVICE_TYPE_SELECT_OPTIONS: SelectOption<string>[] = [
  { value: '', label: '跟隨自動推斷' },
  ...DEVICE_TYPE_OPTIONS.map((t: DeviceType) => ({
    value: t,
    label: DEVICE_TYPE_META[t].label,
  })),
];

export function HostDrawer({
  host,
  defaultCustomPorts,
  livePingActive,
  livePingSamples,
  onClose,
  onSaveMeta,
  onDeepScan,
  onWakeOnLAN,
  onOpenWebURL,
  onToggleLivePing,
  onRunTraceroute,
  onDelete,
}: HostDrawerProps) {
  const [customName, setCustomName] = useState(host.customName);
  const [note, setNote] = useState(host.note);
  const [customDeviceType, setCustomDeviceType] = useState<string>(host.customDeviceType || '');
  const [trusted, setTrusted] = useState<boolean>(host.trusted);
  const [pinned, setPinned] = useState<boolean>(host.pinned);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [savingMeta, setSavingMeta] = useState(false);
  const [deepScanning, setDeepScanning] = useState(false);
  const [waking, setWaking] = useState(false);
  const [tracing, setTracing] = useState(false);
  const [traceHops, setTraceHops] = useState<TracerouteHop[]>([]);
  const [scanPreset, setScanPreset] = useState<'top100' | 'custom'>('top100');
  const [customPortRange, setCustomPortRange] = useState(defaultCustomPorts);

  useEffect(() => {
    setCustomName(host.customName);
    setNote(host.note);
    setCustomDeviceType(host.customDeviceType || '');
    setTrusted(host.trusted);
    setPinned(host.pinned);
    setTraceHops([]);
  }, [host.id, host.customName, host.note, host.customDeviceType, host.trusted, host.pinned]);

  const copyText = async (key: string, text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopiedKey(key);
      window.setTimeout(() => setCopiedKey(null), 1400);
    } catch {
      // ignore clipboard errors
    }
  };

  const handleSaveMeta = async () => {
    setSavingMeta(true);
    try {
      await onSaveMeta(host.id, customName, note, customDeviceType, trusted, pinned);
    } finally {
      setSavingMeta(false);
    }
  };

  const handleToggleTrustQuick = async () => {
    const next = !trusted;
    setTrusted(next);
    await onSaveMeta(host.id, customName, note, customDeviceType, next, pinned);
  };

  const handleTogglePinQuick = async () => {
    const next = !pinned;
    setPinned(next);
    await onSaveMeta(host.id, customName, note, customDeviceType, trusted, next);
  };

  const handleDeepScan = async () => {
    setDeepScanning(true);
    try {
      await onDeepScan(host.id, scanPreset, customPortRange);
    } finally {
      setDeepScanning(false);
    }
  };

  const handleWoL = async () => {
    setWaking(true);
    try {
      await onWakeOnLAN(host.id);
    } finally {
      setWaking(false);
    }
  };

  const handleTraceroute = async () => {
    setTracing(true);
    try {
      const hops = await onRunTraceroute(host.id);
      setTraceHops(hops);
    } finally {
      setTracing(false);
    }
  };

  const effType = getEffectiveDeviceType(host);
  const TypeIcon = DEVICE_TYPE_META[effType].icon;

  const portNums = new Set(host.ports.map((p) => p.port));
  const firstWebPort = host.ports.find((p) => getWebPortUrl(host.ip, p.port) !== null);
  const firstWebUrl = firstWebPort ? getWebPortUrl(host.ip, firstWebPort.port) : null;

  const pingSent = livePingSamples.length;
  const pingRecv = livePingSamples.filter((s) => s.alive).length;
  const pingLoss = pingSent > 0 ? ((pingSent - pingRecv) / pingSent) * 100 : 0;
  const pingAvg =
    pingRecv > 0
      ? livePingSamples.filter((s) => s.alive).reduce((acc, s) => acc + s.rttMs, 0) / pingRecv
      : 0;

  const uptimePct =
    host.checksTotal > 0
      ? Math.round((host.checksOnline / host.checksTotal) * 100)
      : host.online
        ? 100
        : 0;

  return (
    <aside className="host-drawer" aria-label="主機詳情">
      <div className="drawer-header">
        <div style={{ minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span className={`status-dot ${host.online ? 'online' : 'offline'}`} />
            <span className="tabular-mono" style={{ fontSize: '16px', fontWeight: 600 }}>
              {host.ip}
            </span>
            <button
              type="button"
              className="btn btn-icon btn-sm"
              onClick={() => copyText('ip', host.ip)}
              title="複製 IP 位址"
              aria-label="複製 IP 位址"
            >
              {copiedKey === 'ip' ? (
                <Check size={13} style={{ color: 'var(--status-online)' }} />
              ) : (
                <Copy size={13} />
              )}
            </button>
          </div>
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: '6px',
              fontSize: '12px',
              color: 'var(--text-secondary)',
              marginTop: '5px',
            }}
          >
            <span className="device-type-chip">
              <TypeIcon size={12} />
              {DEVICE_TYPE_META[effType].label}
            </span>
            <button
              type="button"
              className={`trust-badge ${trusted ? 'trusted' : 'untrusted'}`}
              onClick={handleToggleTrustQuick}
              title="點擊切換信任狀態"
            >
              {trusted ? <ShieldCheck size={12} /> : <ShieldAlert size={12} />}
              {trusted ? '已信任' : '陌生設備'}
            </button>
            <button
              type="button"
              className={`trust-badge ${pinned ? 'trusted' : ''}`}
              style={
                pinned
                  ? {
                      background: 'var(--accent-primary-bg)',
                      borderColor: 'var(--accent-primary)',
                      color: 'var(--accent-primary)',
                    }
                  : {
                      background: 'var(--bg-subtle)',
                      borderColor: 'var(--border-default)',
                      color: 'var(--text-secondary)',
                    }
              }
              onClick={handleTogglePinQuick}
              title="釘選為重要核心設備（置頂 + 專屬上下線告警）"
            >
              <Pin size={11} fill={pinned ? 'currentColor' : 'none'} />
              {pinned ? '已釘選' : '釘選'}
            </button>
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
        {/* Quick Admin Actions */}
        <div className="drawer-section">
          <div className="drawer-section-title">快捷操作與連線診斷</div>
          <div className="quick-actions-row">
            {firstWebUrl && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => onOpenWebURL(firstWebUrl)}
                title={`以瀏覽器開啟 ${firstWebUrl}`}
              >
                <ExternalLink size={12} />
                開啟 Web
              </button>
            )}
            {host.mac && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={handleWoL}
                disabled={waking}
                title={`發送 Wake-on-LAN Magic Packet 至 ${host.mac}`}
              >
                <Power size={12} />
                {waking ? '喚醒中...' : 'WoL 開機'}
              </button>
            )}
            <button
              type="button"
              className={`btn btn-sm ${livePingActive ? 'btn-danger' : ''}`}
              onClick={() => onToggleLivePing(host.id)}
              title="每秒即時 Ping 監控延遲與掉包"
            >
              <Activity size={12} />
              {livePingActive ? '停止 Ping' : '連續 Ping'}
            </button>
            <button
              type="button"
              className="btn btn-sm"
              onClick={handleTraceroute}
              disabled={tracing}
              title="追蹤到達此主機的路由跳點 (Traceroute)"
            >
              <Route size={12} />
              {tracing ? '追蹤中...' : 'Traceroute'}
            </button>
            {portNums.has(22) && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => copyText('ssh', `ssh ${host.ip}`)}
              >
                <Terminal size={12} />
                {copiedKey === 'ssh' ? '已複製 SSH' : '複製 SSH'}
              </button>
            )}
            {portNums.has(3389) && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => copyText('rdp', `mstsc /v:${host.ip}`)}
              >
                <Copy size={12} />
                {copiedKey === 'rdp' ? '已複製 RDP' : '複製 RDP'}
              </button>
            )}
            {portNums.has(445) && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => copyText('smb', `\\\\${host.ip}`)}
              >
                <Copy size={12} />
                {copiedKey === 'smb' ? '已複製 SMB' : '複製 SMB'}
              </button>
            )}
          </div>
        </div>

        {/* Traceroute Hops Panel */}
        {traceHops.length > 0 && (
          <div className="drawer-section">
            <div className="drawer-section-title">
              <span>路由追蹤結果 ({traceHops.length} 跳)</span>
            </div>
            <div className="traceroute-list">
              {traceHops.map((hop) => (
                <div key={hop.hop} className="traceroute-row tabular-mono">
                  <span style={{ color: 'var(--text-muted)' }}>#{hop.hop}</span>
                  <span>{hop.timeout ? '* (逾時未回應)' : hop.ip}</span>
                  <span style={{ textAlign: 'right', color: 'var(--text-secondary)' }}>
                    {hop.timeout ? '—' : `${hop.rttMs.toFixed(1)} ms`}
                  </span>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Live Continuous Ping Panel */}
        {(livePingActive || livePingSamples.length > 0) && (
          <div className="drawer-section">
            <div className="drawer-section-title">
              <span>即時連續 Ping 診斷</span>
              {livePingActive && <span style={{ color: 'var(--status-info)' }}>監控中 (1s)</span>}
            </div>
            <div className="latency-box">
              <div className="latency-stats">
                <div className="latency-stat-item">
                  <span className="latency-stat-label">已傳送</span>
                  <span className="latency-stat-val">{pingSent}</span>
                </div>
                <div className="latency-stat-item">
                  <span className="latency-stat-label">已收到</span>
                  <span className="latency-stat-val">{pingRecv}</span>
                </div>
                <div className="latency-stat-item">
                  <span className="latency-stat-label">平均 RTT</span>
                  <span className="latency-stat-val">
                    {pingRecv > 0 ? `${pingAvg.toFixed(1)} ms` : '—'}
                  </span>
                </div>
                <div className="latency-stat-item">
                  <span className="latency-stat-label">遺失率</span>
                  <span
                    className="latency-stat-val"
                    style={{
                      color: pingLoss > 0 ? 'var(--status-danger)' : 'var(--status-online)',
                    }}
                  >
                    {pingLoss.toFixed(0)}%
                  </span>
                </div>
              </div>
              <Sparkline
                samples={livePingSamples.map((s) => ({
                  timestamp: s.timestamp,
                  rttMs: s.rttMs,
                  lossPct: s.alive ? 0 : 100,
                }))}
                width={360}
                height={52}
                showArea
              />
            </div>
          </div>
        )}

        {/* Hardware & Identity */}
        <div className="drawer-section">
          <div className="drawer-section-title">硬體與網路識別</div>
          <div className="info-grid">
            <span className="info-label">MAC 位址</span>
            <span className="info-value tabular-mono">{host.mac || '無法取得（跨網段/隔離）'}</span>
            <span className="info-label">網卡廠商</span>
            <span className="info-value">{host.vendor || '未知廠商'}</span>
            <span className="info-label">主機名稱</span>
            <span className="info-value">{host.hostname || '—'}</span>
            <span className="info-label">歷史可用率</span>
            <span className="info-value tabular-mono">
              {uptimePct}%（{host.checksOnline || (host.online ? 1 : 0)} / {host.checksTotal || 1} 次在線）
            </span>
            {host.discoveryInfo && (
              <>
                <span className="info-label">協定探索</span>
                <span className="info-value" style={{ fontSize: '11.5px', whiteSpace: 'normal' }}>
                  {host.discoveryInfo}
                </span>
              </>
            )}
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
          <div className="drawer-section-title">歷史延遲與健康度</div>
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
            <Sparkline samples={host.latencyHistory} width={360} height={60} showArea />
          </div>
        </div>

        {/* Deep Port Scan */}
        <div className="drawer-section">
          <div className="drawer-section-title">
            <span>開放 Port 與服務 ({host.ports.length})</span>
          </div>

          <div style={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
            <CustomSelect
              value={scanPreset}
              options={DEEP_SCAN_OPTIONS}
              onChange={setScanPreset}
              disabled={deepScanning}
              ariaLabel="深度掃描預設"
              compact
              minWidth={112}
            />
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
              <RefreshCw size={12} />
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
              {host.ports.map((p) => {
                const webUrl = getWebPortUrl(host.ip, p.port);
                return (
                  <div key={p.port} className="drawer-port-row">
                    <div style={{ minWidth: 0, flex: 1 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '6px', flexWrap: 'wrap' }}>
                        <span
                          className={`port-pill ${p.risk === 'sensitive' ? 'sensitive' : ''}`}
                        >
                          {p.risk === 'sensitive' && <span className="port-pill-dot" />}
                          {p.port} / {p.protocol.toUpperCase()}
                        </span>
                        <span style={{ fontWeight: 600, fontSize: '12.5px' }}>{p.service}</span>
                        {p.risk === 'sensitive' && (
                          <span style={{ fontSize: '10.5px', color: 'var(--status-warning)' }}>
                            敏感埠
                          </span>
                        )}
                      </div>
                      {p.httpTitle && (
                        <div style={{ fontSize: '12px', color: 'var(--text-primary)', marginTop: '4px' }}>
                          標題：{p.httpTitle}
                        </div>
                      )}
                      {p.tlsCn && (
                        <div
                          className="tabular-mono"
                          style={{
                            fontSize: '11px',
                            marginTop: '3px',
                            color: p.tlsExpiring ? 'var(--status-warning)' : 'var(--text-secondary)',
                          }}
                        >
                          TLS 憑證：{p.tlsCn}
                          {p.tlsExpiresAt
                            ? `（到期 ${new Date(p.tlsExpiresAt).toLocaleDateString()}${p.tlsExpiring ? ' · 即將到期/過期' : ''}）`
                            : ''}
                        </div>
                      )}
                      {p.banner && p.banner !== p.httpTitle && (
                        <div className="drawer-port-banner">{p.banner}</div>
                      )}
                    </div>
                    {webUrl && (
                      <button
                        type="button"
                        className="btn btn-icon btn-sm"
                        onClick={() => onOpenWebURL(webUrl)}
                        title={`開啟 ${webUrl}`}
                        aria-label={`開啟 ${webUrl}`}
                      >
                        <ExternalLink size={12} />
                      </button>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* Custom Name, Device Type & Note */}
        <div className="drawer-section">
          <div className="drawer-section-title">自訂別名、設備種類與備註（依 MAC 永久保留）</div>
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
            {(() => {
              const suggestion = suggestDeviceName(host);
              if (!suggestion || customName.trim() === suggestion.name) return null;
              return (
                <div className="name-suggestion-bar">
                  <Sparkles size={12} style={{ color: 'var(--accent-primary)', flexShrink: 0 }} />
                  <span
                    className="name-suggestion-text"
                    title={`建議：${suggestion.name}（來源：${suggestion.sourceLabel}）`}
                  >
                    建議：{suggestion.name}（{suggestion.sourceLabel}）
                  </span>
                  <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => {
                      setCustomName(suggestion.name);
                      void onSaveMeta(host.id, suggestion.name, note, customDeviceType, trusted, pinned);
                    }}
                  >
                    採用建議
                  </button>
                </div>
              );
            })()}
          </div>

          <div className="field-row">
            <span className="field-label">
              設備種類（自動推斷：{DEVICE_TYPE_META[host.deviceType || 'unknown'].label}）
            </span>
            <CustomSelect
              value={customDeviceType}
              options={DEVICE_TYPE_SELECT_OPTIONS}
              onChange={setCustomDeviceType}
              ariaLabel="手動設定設備種類"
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
              {savingMeta ? '儲存中...' : '儲存設定'}
            </button>
          </div>
        </div>
      </div>
    </aside>
  );
}
