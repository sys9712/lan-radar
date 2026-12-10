import { useEffect, useMemo, useState } from 'react';
import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  Globe,
  Play,
  RefreshCw,
  Route,
  Search,
  ShieldCheck,
  Square,
  Stethoscope,
  XCircle,
} from 'lucide-react';
import { api } from '../lib/bridge';
import type {
  WanDNSResult,
  WanHealthCheckResult,
  WanHeartbeat,
  WanPingSample,
  WanProbeResult,
  WanPublicIPInfo,
  WanTracerouteHop,
} from '../types/lan';
import { CustomSelect, type SelectOption } from './CustomSelect';
import { Sparkline } from './Sparkline';

interface WanDiagnosticsViewProps {
  wanHeartbeat: WanHeartbeat | null;
  gatewayIP: string;
  onNotify: (title: string, body: string) => void;
}

type DiagSubTab = 'ping' | 'traceroute' | 'dns' | 'probe';

const DNS_RECORD_OPTIONS: SelectOption<string>[] = [
  { value: 'A', label: 'A (IPv4)' },
  { value: 'AAAA', label: 'AAAA (IPv6)' },
  { value: 'CNAME', label: 'CNAME' },
  { value: 'MX', label: 'MX (郵件)' },
  { value: 'NS', label: 'NS (名稱伺服器)' },
  { value: 'TXT', label: 'TXT' },
];

const DNS_SERVER_OPTIONS: SelectOption<string>[] = [
  { value: '', label: '系統預設 DNS' },
  { value: '1.1.1.1', label: 'Cloudflare (1.1.1.1)' },
  { value: '8.8.8.8', label: 'Google (8.8.8.8)' },
  { value: '168.95.1.1', label: 'HiNet (168.95.1.1)' },
  { value: '9.9.9.9', label: 'Quad9 (9.9.9.9)' },
];

function computeJitter(values: number[]): number {
  if (values.length < 2) return 0;
  let sumDiff = 0;
  for (let i = 1; i < values.length; i++) {
    sumDiff += Math.abs(values[i] - values[i - 1]);
  }
  return sumDiff / (values.length - 1);
}

export function WanDiagnosticsView({
  wanHeartbeat,
  gatewayIP,
  onNotify,
}: WanDiagnosticsViewProps) {
  const [subTab, setSubTab] = useState<DiagSubTab>('ping');
  const [publicInfo, setPublicInfo] = useState<WanPublicIPInfo | null>(null);
  const [loadingInfo, setLoadingInfo] = useState(false);

  // Quick Health Check
  const [healthLoading, setHealthLoading] = useState(false);
  const [healthResult, setHealthResult] = useState<WanHealthCheckResult | null>(null);

  // Multi-target Ping
  const defaultTargets = useMemo(() => {
    const list: Array<{ label: string; target: string }> = [];
    if (gatewayIP) {
      list.push({ label: `內網閘道 (${gatewayIP})`, target: gatewayIP });
    }
    list.push(
      { label: 'HiNet ISP (168.95.1.1)', target: '168.95.1.1' },
      { label: 'Cloudflare (1.1.1.1)', target: '1.1.1.1' },
      { label: 'Google DNS (8.8.8.8)', target: '8.8.8.8' }
    );
    return list;
  }, [gatewayIP]);

  const [selectedTargets, setSelectedTargets] = useState<string[]>(() =>
    [gatewayIP, '168.95.1.1', '1.1.1.1'].filter(Boolean)
  );
  const [customPingTarget, setCustomPingTarget] = useState('');
  const [pingRunning, setPingRunning] = useState(false);
  const [pingHistoryByTarget, setPingHistoryByTarget] = useState<Record<string, WanPingSample[]>>({});

  // Traceroute
  const [traceTarget, setTraceTarget] = useState('1.1.1.1');
  const [traceRunning, setTraceRunning] = useState(false);
  const [traceHops, setTraceHops] = useState<WanTracerouteHop[]>([]);

  // DNS Lookup
  const [dnsDomain, setDnsDomain] = useState('google.com');
  const [dnsType, setDnsType] = useState('A');
  const [dnsServer, setDnsServer] = useState('');
  const [dnsRunning, setDnsRunning] = useState(false);
  const [dnsResult, setDnsResult] = useState<WanDNSResult | null>(null);

  // TCP / HTTP Probe
  const [probeTarget, setProbeTarget] = useState('https://www.google.com');
  const [probePort, setProbePort] = useState('443');
  const [probeRunning, setProbeRunning] = useState(false);
  const [probeResult, setProbeResult] = useState<WanProbeResult | null>(null);

  const fetchPublicIP = async () => {
    setLoadingInfo(true);
    try {
      const [info] = await Promise.all([api.getWANInfo(), api.refreshWANHeartbeat()]);
      setPublicInfo(info);
    } catch (err) {
      onNotify('無法取得公網資訊', String(err));
    } finally {
      setLoadingInfo(false);
    }
  };

  useEffect(() => {
    void fetchPublicIP();
    const offBatch = api.onWANPingBatch((batch) => {
      setPingHistoryByTarget((prev) => {
        const next = { ...prev };
        for (const s of batch) {
          const arr = next[s.target] ?? [];
          next[s.target] = [...arr.slice(-39), s];
        }
        return next;
      });
    });
    return () => {
      offBatch();
      void api.stopWANPing();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleQuickHealthCheck = async () => {
    setHealthLoading(true);
    try {
      const res = await api.runWANHealthCheck();
      setHealthResult(res);
      void api.refreshWANHeartbeat();
    } catch (err) {
      onNotify('網路健檢失敗', String(err));
    } finally {
      setHealthLoading(false);
    }
  };

  const togglePresetTarget = (t: string) => {
    setSelectedTargets((prev) =>
      prev.includes(t) ? prev.filter((x) => x !== t) : [...prev, t]
    );
  };

  const handleToggleWANPing = async () => {
    if (pingRunning) {
      await api.stopWANPing();
      setPingRunning(false);
      return;
    }
    const targets = [...selectedTargets];
    if (customPingTarget.trim()) {
      targets.push(customPingTarget.trim());
    }
    if (targets.length === 0) {
      onNotify('請選擇目標', '請至少勾選一個基準節點或輸入自訂 IP / 網域');
      return;
    }
    setPingHistoryByTarget({});
    setPingRunning(true);
    try {
      await api.startWANPing(targets);
    } catch (err) {
      setPingRunning(false);
      onNotify('啟動外網 Ping 失敗', String(err));
    }
  };

  const handleRunTraceroute = async () => {
    if (!traceTarget.trim()) return;
    setTraceRunning(true);
    setTraceHops([]);
    try {
      const hops = await api.runWANTraceroute(traceTarget.trim());
      setTraceHops(hops);
    } catch (err) {
      onNotify('Traceroute 失敗', String(err));
    } finally {
      setTraceRunning(false);
    }
  };

  const handleRunDNS = async () => {
    if (!dnsDomain.trim()) return;
    setDnsRunning(true);
    try {
      const res = await api.runWANDNSLookup(dnsDomain.trim(), dnsType, dnsServer);
      setDnsResult(res);
    } catch (err) {
      onNotify('DNS 查詢失敗', String(err));
    } finally {
      setDnsRunning(false);
    }
  };

  const handleRunProbe = async () => {
    if (!probeTarget.trim()) return;
    setProbeRunning(true);
    try {
      const res = await api.runWANEndpointProbe(probeTarget.trim(), Number(probePort) || 443);
      setProbeResult(res);
    } catch (err) {
      onNotify('連線測試失敗', String(err));
    } finally {
      setProbeRunning(false);
    }
  };

  const maxTraceRTT = Math.max(...traceHops.map((h) => h.rttMs), 1);

  return (
    <div className="page-scroll">
      <div className="page-header">
        <div>
          <h1 className="page-title">外網網路診斷工具箱</h1>
          <p className="page-subtitle">
            一鍵定位內網閘道、ISP、DNS 或目標網站斷點，支援多目標並排 Ping、30 跳 Traceroute、DNS 與 HTTP/TLS 探測
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px' }}>
          <button
            type="button"
            className="btn btn-sm"
            onClick={fetchPublicIP}
            disabled={loadingInfo}
          >
            <RefreshCw size={13} />
            {loadingInfo ? '更新中...' : '刷新公網資訊'}
          </button>
          <button
            type="button"
            className="btn btn-primary"
            onClick={handleQuickHealthCheck}
            disabled={healthLoading}
          >
            <Stethoscope size={14} />
            {healthLoading ? '健檢中 (約 3 秒)...' : '一鍵網路健檢'}
          </button>
        </div>
      </div>

      {/* WAN Exit Status Strip */}
      <div className="wan-overview-grid">
        <div className="wan-stat-card">
          <span className="kpi-label">外網連線狀態 (1.1.1.1)</span>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginTop: '4px' }}>
            <span
              className={`status-dot ${wanHeartbeat?.online ? 'online' : 'offline'}`}
              style={
                wanHeartbeat && !wanHeartbeat.online
                  ? { background: 'var(--status-danger)', borderColor: 'var(--status-danger)' }
                  : undefined
              }
            />
            <span className="tabular-mono" style={{ fontSize: '15px', fontWeight: 600 }}>
              {wanHeartbeat?.online ? `正常 · ${wanHeartbeat.rttMs.toFixed(1)} ms` : '離線 / 逾時'}
            </span>
          </div>
        </div>

        <div className="wan-stat-card">
          <span className="kpi-label">本機公網 IPv4</span>
          <div className="tabular-mono" style={{ fontSize: '15px', fontWeight: 600, marginTop: '4px' }}>
            {publicInfo?.ip || (loadingInfo ? '查詢中...' : '—')}
          </div>
        </div>

        <div className="wan-stat-card">
          <span className="kpi-label">ISP 電信商 / ASN</span>
          <div style={{ fontSize: '13.5px', fontWeight: 500, marginTop: '4px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {publicInfo?.isp ? `${publicInfo.isp}${publicInfo.asn ? ` (${publicInfo.asn})` : ''}` : '—'}
          </div>
        </div>

        <div className="wan-stat-card">
          <span className="kpi-label">出口位置 / 內網閘道</span>
          <div style={{ fontSize: '13px', color: 'var(--text-secondary)', marginTop: '4px' }}>
            {publicInfo?.city || publicInfo?.country
              ? `${publicInfo.city}${publicInfo.city && publicInfo.country ? ', ' : ''}${publicInfo.country}`
              : '—'}
            {gatewayIP ? ` · GW ${gatewayIP}` : ''}
          </div>
        </div>
      </div>

      {/* 3-Second Quick Health Check Result */}
      {healthResult && (
        <section className={`health-banner status-${healthResult.status}`}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', fontWeight: 600, fontSize: '13.5px' }}>
            {healthResult.status === 'healthy' && <CheckCircle2 size={16} style={{ color: 'var(--status-online)' }} />}
            {healthResult.status === 'degraded' && <AlertTriangle size={16} style={{ color: 'var(--status-warning)' }} />}
            {healthResult.status === 'offline' && <XCircle size={16} style={{ color: 'var(--status-danger)' }} />}
            <span>診斷結論：{healthResult.summary}</span>
          </div>

          <div className="health-steps-grid">
            {healthResult.steps.map((st, idx) => (
              <div key={idx} className={`health-step-card ${st.ok ? 'step-ok' : 'step-fail'}`}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '6px' }}>
                  <span style={{ fontWeight: 600, fontSize: '12px' }}>{st.name}</span>
                  <span className={`status-dot ${st.ok ? 'online' : 'offline'}`} style={!st.ok ? { background: 'var(--status-danger)', borderColor: 'var(--status-danger)' } : undefined} />
                </div>
                <div className="tabular-mono" style={{ fontSize: '11px', color: 'var(--text-muted)' }}>
                  {st.target}
                </div>
                <div className="tabular-mono" style={{ fontSize: '11.5px', color: st.ok ? 'var(--text-primary)' : 'var(--status-danger)' }}>
                  {st.detail}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Lower Tabbed Diagnostics Workspace */}
      <section className="wan-workspace">
        <div className="subtab-bar" role="tablist" aria-label="外網診斷工具活頁">
          {(
            [
              ['ping', 'Ping 延遲監控', Activity],
              ['traceroute', 'Traceroute 路由追蹤', Route],
              ['dns', 'DNS 紀錄查詢', Search],
              ['probe', 'TCP / HTTP(S) 連線測試', ShieldCheck],
            ] as const
          ).map(([id, label, Icon]) => (
            <button
              key={id}
              type="button"
              role="tab"
              aria-selected={subTab === id}
              className={`subtab-btn ${subTab === id ? 'active' : ''}`}
              onClick={() => setSubTab(id)}
            >
              <Icon size={14} />
              <span>{label}</span>
            </button>
          ))}
        </div>

        <div className="subtab-body">
          {/* Sub-tab 1: Multi-Target Live Ping */}
          {subTab === 'ping' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
              <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '8px' }}>
                {defaultTargets.map((item) => {
                  const active = selectedTargets.includes(item.target);
                  return (
                    <button
                      key={item.target}
                      type="button"
                      className={`filter-pill ${active ? 'active' : ''}`}
                      disabled={pingRunning}
                      onClick={() => togglePresetTarget(item.target)}
                    >
                      {item.label}
                    </button>
                  );
                })}
                <input
                  type="text"
                  className="control-input tabular-mono"
                  style={{ width: '190px', height: '28px', fontSize: '12px' }}
                  value={customPingTarget}
                  onChange={(e) => setCustomPingTarget(e.target.value)}
                  placeholder="自訂目標 (如 github.com)"
                  disabled={pingRunning}
                />
                <button
                  type="button"
                  className={`btn btn-sm ${pingRunning ? 'btn-danger' : 'btn-primary'}`}
                  onClick={handleToggleWANPing}
                  style={{ marginLeft: 'auto' }}
                >
                  {pingRunning ? <Square size={12} fill="currentColor" /> : <Play size={12} fill="currentColor" />}
                  {pingRunning ? '停止監控' : '開始並排 Ping'}
                </button>
              </div>

              {Object.keys(pingHistoryByTarget).length === 0 ? (
                <div className="empty-state" style={{ padding: '32px 16px' }}>
                  <Activity size={28} style={{ color: 'var(--text-muted)' }} />
                  <div style={{ fontSize: '13px' }}>
                    勾選上方多個目標（建議同時勾選「內網閘道」與「ISP / 1.1.1.1」）並點擊「開始並排 Ping」，即可即時對比延遲、抖動與掉包位置。
                  </div>
                </div>
              ) : (
                <div className="wan-ping-grid">
                  {Object.entries(pingHistoryByTarget).map(([target, samples]) => {
                    const sent = samples.length;
                    const aliveList = samples.filter((s) => s.alive);
                    const rtts = aliveList.map((s) => s.rttMs);
                    const lossPct = sent > 0 ? ((sent - aliveList.length) / sent) * 100 : 0;
                    const avg = rtts.length > 0 ? rtts.reduce((a, b) => a + b, 0) / rtts.length : 0;
                    const min = rtts.length > 0 ? Math.min(...rtts) : 0;
                    const max = rtts.length > 0 ? Math.max(...rtts) : 0;
                    const jitter = computeJitter(rtts);
                    const last = samples[samples.length - 1];

                    return (
                      <div key={target} className="wan-ping-card">
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                          <span className="tabular-mono" style={{ fontWeight: 600, fontSize: '13.5px' }}>
                            {target}
                          </span>
                          <span
                            className="tabular-mono"
                            style={{
                              fontSize: '12.5px',
                              fontWeight: 600,
                              color: !last?.alive
                                ? 'var(--status-danger)'
                                : last.rttMs < 20
                                  ? 'var(--status-online)'
                                  : last.rttMs < 80
                                    ? 'var(--text-primary)'
                                    : 'var(--status-warning)',
                            }}
                          >
                            {last?.alive ? `${last.rttMs.toFixed(1)} ms` : '逾時'}
                          </span>
                        </div>

                        <Sparkline
                          samples={samples.map((s) => ({
                            timestamp: s.timestamp,
                            rttMs: s.rttMs,
                            lossPct: s.alive ? 0 : 100,
                          }))}
                          width={340}
                          height={54}
                          showArea
                        />

                        <div className="wan-ping-metrics tabular-mono">
                          <span>Avg {avg.toFixed(1)}ms</span>
                          <span>Min {min.toFixed(1)}</span>
                          <span>Max {max.toFixed(1)}</span>
                          <span>Jitter {jitter.toFixed(1)}ms</span>
                          <span style={{ color: lossPct > 0 ? 'var(--status-danger)' : 'var(--status-online)' }}>
                            Loss {lossPct.toFixed(0)}%
                          </span>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}

          {/* Sub-tab 2: 30-Hop External Traceroute */}
          {subTab === 'traceroute' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '8px' }}>
                <input
                  type="text"
                  className="control-input tabular-mono"
                  style={{ width: '240px' }}
                  value={traceTarget}
                  onChange={(e) => setTraceTarget(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && void handleRunTraceroute()}
                  placeholder="輸入外網網域或 IP (如 1.1.1.1)"
                  disabled={traceRunning}
                />
                {['1.1.1.1', '8.8.8.8', '168.95.1.1', 'github.com'].map((preset) => (
                  <button
                    key={preset}
                    type="button"
                    className="filter-pill"
                    onClick={() => setTraceTarget(preset)}
                    disabled={traceRunning}
                  >
                    {preset}
                  </button>
                ))}
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={handleRunTraceroute}
                  disabled={traceRunning}
                  style={{ marginLeft: 'auto' }}
                >
                  <Route size={13} />
                  {traceRunning ? '追蹤中 (最多 30 跳)...' : '開始 Traceroute'}
                </button>
              </div>

              {traceHops.length === 0 ? (
                <div className="empty-state" style={{ padding: '28px 16px' }}>
                  <Route size={28} style={{ color: 'var(--text-muted)' }} />
                  <div style={{ fontSize: '13px' }}>
                    輸入外網目標後開始路由追蹤，系統會顯示每一跳節點 IP、反查主機名與延遲條。
                  </div>
                </div>
              ) : (
                <div className="wan-trace-table">
                  {traceHops.map((hop) => {
                    const barPct = hop.timeout ? 0 : Math.min(100, (hop.rttMs / maxTraceRTT) * 100);
                    return (
                      <div key={hop.hop} className="wan-trace-row">
                        <span className="tabular-mono" style={{ color: 'var(--text-muted)' }}>
                          #{hop.hop}
                        </span>
                        <span className="tabular-mono" style={{ fontWeight: 500 }}>
                          {hop.timeout ? '* (逾時未回應)' : hop.ip}
                        </span>
                        <span
                          style={{
                            color: 'var(--text-secondary)',
                            fontSize: '12px',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {hop.hostname || '—'}
                        </span>
                        <div className="trace-bar-track">
                          {!hop.timeout && (
                            <div
                              className="trace-bar-fill"
                              style={{
                                width: `${Math.max(4, barPct)}%`,
                                background:
                                  hop.rttMs >= 120
                                    ? 'var(--status-danger)'
                                    : hop.rttMs >= 50
                                      ? 'var(--status-warning)'
                                      : 'var(--status-online)',
                              }}
                            />
                          )}
                        </div>
                        <span className="tabular-mono" style={{ textAlign: 'right' }}>
                          {hop.timeout ? '—' : `${hop.rttMs.toFixed(1)} ms`}
                        </span>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}

          {/* Sub-tab 3: DNS Record Lookup */}
          {subTab === 'dns' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '8px' }}>
                <input
                  type="text"
                  className="control-input tabular-mono"
                  style={{ width: '220px' }}
                  value={dnsDomain}
                  onChange={(e) => setDnsDomain(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && void handleRunDNS()}
                  placeholder="example.com"
                />
                <CustomSelect
                  value={dnsType}
                  options={DNS_RECORD_OPTIONS}
                  onChange={setDnsType}
                  ariaLabel="DNS 紀錄類型"
                  minWidth={132}
                />
                <CustomSelect
                  value={dnsServer}
                  options={DNS_SERVER_OPTIONS}
                  onChange={setDnsServer}
                  ariaLabel="DNS 伺服器"
                  minWidth={172}
                />
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={handleRunDNS}
                  disabled={dnsRunning}
                  style={{ marginLeft: 'auto' }}
                >
                  <Search size={13} />
                  {dnsRunning ? '查詢中...' : '執行 DNS 查詢'}
                </button>
              </div>

              {dnsResult && (
                <div className="wan-result-box">
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '10px', fontSize: '12px', color: 'var(--text-secondary)' }}>
                    <span>
                      查詢 <strong className="tabular-mono" style={{ color: 'var(--text-primary)' }}>{dnsResult.domain}</strong> ({dnsResult.recordType}) · 伺服器：{dnsResult.server}
                    </span>
                    <span className="tabular-mono" style={{ color: 'var(--status-info)' }}>
                      耗時 {dnsResult.elapsedMs.toFixed(1)} ms
                    </span>
                  </div>
                  {dnsResult.error ? (
                    <div style={{ color: 'var(--status-danger)', fontSize: '12.5px' }}>
                      查詢錯誤：{dnsResult.error}
                    </div>
                  ) : dnsResult.records.length === 0 ? (
                    <div style={{ color: 'var(--text-muted)', fontSize: '12.5px' }}>
                      查無 {dnsResult.recordType} 紀錄。
                    </div>
                  ) : (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: '5px' }}>
                      {dnsResult.records.map((rec, i) => (
                        <div key={i} className="dns-record-row tabular-mono">
                          {rec}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Sub-tab 4: TCP / HTTP(S) Endpoint Probe */}
          {subTab === 'probe' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '8px' }}>
                <input
                  type="text"
                  className="control-input tabular-mono"
                  style={{ width: '280px' }}
                  value={probeTarget}
                  onChange={(e) => setProbeTarget(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && void handleRunProbe()}
                  placeholder="https://github.com 或 smtp.gmail.com:587"
                />
                <input
                  type="number"
                  className="control-input tabular-mono"
                  style={{ width: '90px' }}
                  value={probePort}
                  onChange={(e) => setProbePort(e.target.value)}
                  placeholder="Port"
                  title="當目標未包含埠號時使用的預設 Port"
                />
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={handleRunProbe}
                  disabled={probeRunning}
                  style={{ marginLeft: 'auto' }}
                >
                  <Globe size={13} />
                  {probeRunning ? '探測中...' : '測試連線'}
                </button>
              </div>

              {probeResult && (
                <div className="wan-result-box">
                  <div className="info-grid" style={{ background: 'transparent', border: 'none', padding: 0 }}>
                    <span className="info-label">目標端點</span>
                    <span className="info-value tabular-mono">
                      {probeResult.target}:{probeResult.port} ({probeResult.scheme.toUpperCase()})
                    </span>
                    <span className="info-label">TCP 連線狀態</span>
                    <span
                      className="info-value tabular-mono"
                      style={{ color: probeResult.reachable ? 'var(--status-online)' : 'var(--status-danger)', fontWeight: 600 }}
                    >
                      {probeResult.reachable ? `可連線（握手 ${probeResult.tcpMs.toFixed(1)} ms）` : '無法連線'}
                    </span>
                    {probeResult.httpStatus ? (
                      <>
                        <span className="info-label">HTTP 回應</span>
                        <span className="info-value tabular-mono">
                          HTTP {probeResult.httpStatus} · TTFB {probeResult.ttfbMs?.toFixed(1)} ms
                        </span>
                      </>
                    ) : null}
                    {probeResult.httpTitle && (
                      <>
                        <span className="info-label">網頁標題</span>
                        <span className="info-value">{probeResult.httpTitle}</span>
                      </>
                    )}
                    {probeResult.tlsCn && (
                      <>
                        <span className="info-label">TLS 憑證</span>
                        <span
                          className="info-value tabular-mono"
                          style={{ color: probeResult.tlsExpiring ? 'var(--status-warning)' : 'var(--text-primary)' }}
                        >
                          {probeResult.tlsCn}
                          {probeResult.tlsExpiresAt
                            ? `（到期 ${new Date(probeResult.tlsExpiresAt).toLocaleDateString()}${probeResult.tlsExpiring ? ' · 即將到期' : ''}）`
                            : ''}
                        </span>
                      </>
                    )}
                    {probeResult.error && (
                      <>
                        <span className="info-label">錯誤訊息</span>
                        <span className="info-value" style={{ color: 'var(--status-danger)' }}>
                          {probeResult.error}
                        </span>
                      </>
                    )}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </section>
    </div>
  );
}
