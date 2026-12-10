import { useEffect, useState } from 'react';
import {
  Calculator,
  Check,
  Copy,
  Download,
  Gauge,
  Layers,
  Network,
  Play,
  Plus,
  Radio,
  RefreshCw,
  ShieldCheck,
  Trash2,
} from 'lucide-react';
import { api, isWailsRuntime } from '../lib/bridge';
import type {
  ARPEntry,
  InterfaceDetail,
  ListeningPort,
  LocalVLANInterface,
  MTUResult,
  RouteEntry,
  SpeedTestResult,
  SubnetInfo,
  VLANProfile,
  VLANReachability,
} from '../types/lan';
import { CustomSelect, type SelectOption } from './CustomSelect';

interface ToolboxViewProps {
  vlans: VLANProfile[];
  onScanVLAN: (cidr: string) => void;
  onNotify: (title: string, body: string) => void;
}

type ToolboxTab = 'vlan' | 'inspector' | 'subnet' | 'ports' | 'mtu';

const VLAN_COLORS = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#0ea5e9', '#ec4899'];

const SPEED_SIZE_OPTIONS: SelectOption<number>[] = [
  { value: 10, label: '標準測速 (10 MB)' },
  { value: 25, label: '深度測速 (25 MB)' },
];

export function ToolboxView({ vlans, onScanVLAN, onNotify }: ToolboxViewProps) {
  const [subTab, setSubTab] = useState<ToolboxTab>('vlan');
  const [copiedReport, setCopiedReport] = useState(false);

  // Tab 1: VLAN Manager
  const [localVLANs, setLocalVLANs] = useState<LocalVLANInterface[]>([]);
  const [vlanIdInput, setVlanIdInput] = useState('10');
  const [vlanName, setVlanName] = useState('');
  const [vlanCidr, setVlanCidr] = useState('');
  const [vlanGw, setVlanGw] = useState('');
  const [vlanColor, setVlanColor] = useState(VLAN_COLORS[0]);
  const [testingReach, setTestingReach] = useState(false);
  const [reachResults, setReachResults] = useState<VLANReachability[]>([]);

  // Tab 2: Local Inspector (Interfaces / Routes / ARP)
  const [ifaces, setIfaces] = useState<InterfaceDetail[]>([]);
  const [routes, setRoutes] = useState<RouteEntry[]>([]);
  const [arpEntries, setArpEntries] = useState<ARPEntry[]>([]);
  const [inspectorQuery, setInspectorQuery] = useState('');
  const [loadingInspector, setLoadingInspector] = useState(false);

  // Tab 3: Subnet Calculator & Splitter
  const [calcInput, setCalcInput] = useState('192.168.10.0/22');
  const [calcInfo, setCalcInfo] = useState<SubnetInfo | null>(null);
  const [splitPrefix, setSplitPrefix] = useState(24);
  const [splitList, setSplitList] = useState<SubnetInfo[]>([]);

  // Tab 4: Listening Ports
  const [listeningPorts, setListeningPorts] = useState<ListeningPort[]>([]);
  const [portQuery, setPortQuery] = useState('');
  const [loadingPorts, setLoadingPorts] = useState(false);

  // Tab 5: Path MTU & Speed Test
  const [mtuTarget, setMtuTarget] = useState('1.1.1.1');
  const [mtuRunning, setMtuRunning] = useState(false);
  const [mtuResult, setMtuResult] = useState<MTUResult | null>(null);
  const [speedSize, setSpeedSize] = useState(10);
  const [speedRunning, setSpeedRunning] = useState(false);
  const [speedResult, setSpeedResult] = useState<SpeedTestResult | null>(null);

  useEffect(() => {
    void api.detectLocalVLANs().then(setLocalVLANs);
  }, []);

  const loadInspector = async () => {
    setLoadingInspector(true);
    try {
      const [ifList, rtList, arpList] = await Promise.all([
        api.getLocalInterfacesDetail(),
        api.getRoutingTable(),
        api.getARPTableEntries(),
      ]);
      setIfaces(ifList);
      setRoutes(rtList);
      setArpEntries(arpList);
    } finally {
      setLoadingInspector(false);
    }
  };

  const loadListeningPorts = async () => {
    setLoadingPorts(true);
    try {
      const list = await api.getLocalListeningPorts();
      setListeningPorts(list);
    } finally {
      setLoadingPorts(false);
    }
  };

  useEffect(() => {
    if (subTab === 'inspector' && ifaces.length === 0) {
      void loadInspector();
    } else if (subTab === 'ports' && listeningPorts.length === 0) {
      void loadListeningPorts();
    } else if (subTab === 'subnet' && !calcInfo) {
      void handleCalcSubnet('192.168.10.0/22');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [subTab]);

  const handleAddVLAN = async () => {
    try {
      await api.saveVLAN({
        id: '',
        vlanId: Number(vlanIdInput) || 1,
        name: vlanName,
        cidr: vlanCidr,
        gateway: vlanGw,
        color: vlanColor,
        note: '',
      });
      setVlanName('');
      setVlanCidr('');
      setVlanGw('');
      onNotify('VLAN 設定檔已儲存', `VLAN ${vlanIdInput} 已加入清單並同步至主畫面`);
    } catch (err) {
      onNotify('新增 VLAN 失敗', String(err));
    }
  };

  const handleDeleteVLAN = async (id: string) => {
    await api.deleteVLAN(id);
    setReachResults((prev) => prev.filter((r) => r.profileId !== id));
  };

  const handleTestReachability = async () => {
    setTestingReach(true);
    try {
      const res = await api.testVLANReachability();
      setReachResults(res);
    } finally {
      setTestingReach(false);
    }
  };

  const handleCalcSubnet = async (inputStr = calcInput) => {
    try {
      const info = await api.calculateSubnet(inputStr);
      setCalcInfo(info);
      const suggestedSplit = Math.min(30, info.prefix + 2);
      setSplitPrefix(suggestedSplit);
      setSplitList([]);
    } catch (err) {
      onNotify('子網計算錯誤', String(err));
    }
  };

  const handleSplitSubnet = async () => {
    if (!calcInfo) return;
    try {
      const list = await api.splitSubnet(calcInfo.cidr, splitPrefix);
      setSplitList(list);
    } catch (err) {
      onNotify('切割子網失敗', String(err));
    }
  };

  const handleAddSubnetAsVLAN = async (sub: SubnetInfo, idx: number) => {
    const vid = (vlans.length + 1) * 10 + idx;
    try {
      await api.saveVLAN({
        id: '',
        vlanId: vid,
        name: `子網 ${sub.network}/${sub.prefix}`,
        cidr: sub.cidr,
        gateway: sub.firstUsable,
        color: VLAN_COLORS[idx % VLAN_COLORS.length],
        note: '由 CIDR 計算機匯入',
      });
      onNotify('已加入為 VLAN 設定檔', `${sub.cidr} 已建立為 VLAN ${vid}`);
    } catch (err) {
      onNotify('匯入失敗', String(err));
    }
  };

  const handleProbeMTU = async () => {
    setMtuRunning(true);
    try {
      const res = await api.probePathMTU(mtuTarget);
      setMtuResult(res);
    } finally {
      setMtuRunning(false);
    }
  };

  const handleSpeedTest = async () => {
    setSpeedRunning(true);
    try {
      const res = await api.runSpeedTest(speedSize);
      setSpeedResult(res);
    } finally {
      setSpeedRunning(false);
    }
  };

  const handleCopyReport = async () => {
    try {
      const md = await api.generateDiagnosticReport();
      await navigator.clipboard.writeText(md);
      setCopiedReport(true);
      onNotify('診斷報告已複製', 'Markdown 排障報告已複製到剪貼簿，可直接貼入工單');
      window.setTimeout(() => setCopiedReport(false), 1800);
    } catch (err) {
      onNotify('複製失敗', String(err));
    }
  };

  const handleSaveReport = async () => {
    try {
      if (isWailsRuntime()) {
        const saved = await api.saveDiagnosticReportToFile();
        if (saved) onNotify('診斷報告匯出成功', `已儲存至 ${saved}`);
        return;
      }
      const md = await api.generateDiagnosticReport();
      const blob = new Blob([md], { type: 'text/markdown;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'lan-radar-diagnostics.md';
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      onNotify('匯出失敗', String(err));
    }
  };

  const iq = inspectorQuery.trim().toLowerCase();
  const filteredRoutes = routes.filter(
    (r) => !iq || r.destination.toLowerCase().includes(iq) || r.gateway.toLowerCase().includes(iq) || r.interface.toLowerCase().includes(iq)
  );
  const filteredARP = arpEntries.filter(
    (a) => !iq || a.ip.includes(iq) || a.mac.toLowerCase().includes(iq) || a.vendor.toLowerCase().includes(iq)
  );

  const pq = portQuery.trim().toLowerCase();
  const filteredPorts = listeningPorts.filter(
    (p) => !pq || String(p.port).includes(pq) || p.protocol.toLowerCase().includes(pq) || p.process.toLowerCase().includes(pq) || p.localAddr.toLowerCase().includes(pq)
  );

  const splitPrefixOptions: SelectOption<number>[] = calcInfo
    ? Array.from({ length: Math.min(6, Math.max(0, 30 - calcInfo.prefix)) }, (_, i) => {
        const p = calcInfo.prefix + i + 1;
        return { value: p, label: `/${p}（切成 ${1 << (i + 1)} 個子網）` };
      })
    : [];

  return (
    <div className="page-scroll">
      <div className="page-header">
        <div>
          <h1 className="page-title">VLAN 管理與網路工具百寶箱</h1>
          <p className="page-subtitle">
            多 VLAN 網段與隔離驗證、系統路由表 / ARP / 監聽埠檢視、CIDR 切網段規劃、Path MTU 與外網下載測速
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px' }}>
          <button type="button" className="btn btn-sm" onClick={handleCopyReport}>
            {copiedReport ? <Check size={13} style={{ color: 'var(--status-online)' }} /> : <Copy size={13} />}
            {copiedReport ? '已複製報告' : '複製診斷報告'}
          </button>
          <button type="button" className="btn btn-primary btn-sm" onClick={handleSaveReport}>
            <Download size={13} />
            匯出 Markdown 報告
          </button>
        </div>
      </div>

      <section className="wan-workspace">
        <div className="subtab-bar" role="tablist">
          {(
            [
              ['vlan', 'VLAN 與隔離測試', Layers],
              ['inspector', '網卡 / 路由 / ARP', Network],
              ['subnet', 'CIDR 子網計算機', Calculator],
              ['ports', '本機監聽埠', Radio],
              ['mtu', 'Path MTU 與測速', Gauge],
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
          {/* Tab 1: VLAN Manager & Isolation Matrix */}
          {subTab === 'vlan' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
              {localVLANs.length > 0 && (
                <div className="wan-result-box">
                  <div style={{ fontWeight: 600, fontSize: '12.5px', marginBottom: '8px' }}>
                    本機偵測到的 802.1Q VLAN 介面 ({localVLANs.length})
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: '8px' }}>
                    {localVLANs.map((lv) => (
                      <span key={lv.name} className="port-pill">
                        VLAN {lv.vlanId} · {lv.name} ({lv.ips.join(', ') || '無 IP'})
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Add VLAN Form */}
              <div className="wan-result-box">
                <div style={{ fontWeight: 600, fontSize: '13px', marginBottom: '10px' }}>
                  新增 VLAN 網段設定檔（將同步於裝置總覽標籤與頂部快速切換）
                </div>
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '8px', alignItems: 'center' }}>
                  <input
                    type="number"
                    className="control-input tabular-mono"
                    style={{ width: '88px' }}
                    value={vlanIdInput}
                    onChange={(e) => setVlanIdInput(e.target.value)}
                    placeholder="VLAN ID"
                    title="VLAN ID (1–4094)"
                  />
                  <input
                    type="text"
                    className="control-input"
                    style={{ width: '150px' }}
                    value={vlanName}
                    onChange={(e) => setVlanName(e.target.value)}
                    placeholder="名稱 (如 機房伺服器)"
                  />
                  <input
                    type="text"
                    className="control-input tabular-mono"
                    style={{ width: '165px' }}
                    value={vlanCidr}
                    onChange={(e) => setVlanCidr(e.target.value)}
                    placeholder="CIDR (10.0.20.0/24)"
                  />
                  <input
                    type="text"
                    className="control-input tabular-mono"
                    style={{ width: '140px' }}
                    value={vlanGw}
                    onChange={(e) => setVlanGw(e.target.value)}
                    placeholder="閘道 (選填)"
                  />
                  <div style={{ display: 'inline-flex', gap: '4px', alignItems: 'center' }}>
                    {VLAN_COLORS.map((c) => (
                      <button
                        key={c}
                        type="button"
                        onClick={() => setVlanColor(c)}
                        style={{
                          width: '18px',
                          height: '18px',
                          borderRadius: '999px',
                          background: c,
                          border: vlanColor === c ? '2px solid var(--text-primary)' : '1px solid transparent',
                          cursor: 'pointer',
                        }}
                        aria-label={`選擇顏色 ${c}`}
                      />
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    onClick={handleAddVLAN}
                    style={{ marginLeft: 'auto' }}
                  >
                    <Plus size={13} />
                    新增 VLAN
                  </button>
                </div>
              </div>

              {/* Saved VLANs & Reachability Matrix */}
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span style={{ fontWeight: 600, fontSize: '13.5px' }}>
                  已建立的 VLAN 清單 ({vlans.length})
                </span>
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={handleTestReachability}
                  disabled={testingReach || vlans.length === 0}
                >
                  <ShieldCheck size={13} />
                  {testingReach ? '測試連通與隔離中...' : '一鍵測試跨 VLAN 互通 / 隔離'}
                </button>
              </div>

              {vlans.length === 0 ? (
                <div className="empty-state" style={{ padding: '28px 16px' }}>
                  <Layers size={28} style={{ color: 'var(--text-muted)' }} />
                  <div style={{ fontSize: '13px' }}>
                    尚未建立 VLAN 設定檔。新增後即可在主畫面自動標記裝置所屬 VLAN、一鍵切換掃描，並測試各 VLAN 間的隔離狀態。
                  </div>
                </div>
              ) : (
                <div className="ports-grid">
                  {vlans.map((v) => {
                    const reach = reachResults.find((r) => r.profileId === v.id);
                    return (
                      <div key={v.id} className="port-group-card" style={{ borderLeft: `3px solid ${v.color}` }}>
                        <div className="port-group-head">
                          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                            <span
                              className="vlan-tag"
                              style={{ background: `${v.color}22`, color: v.color, borderColor: `${v.color}55` }}
                            >
                              VLAN {v.vlanId}
                            </span>
                            <span style={{ fontWeight: 600 }}>{v.name}</span>
                          </div>
                          <button
                            type="button"
                            className="btn btn-icon btn-sm"
                            onClick={() => handleDeleteVLAN(v.id)}
                            title="刪除 VLAN"
                          >
                            <Trash2 size={12} />
                          </button>
                        </div>

                        <div className="tabular-mono" style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                          網段：{v.cidr} · 閘道：{v.gateway || '—'}
                        </div>

                        {reach && (
                          <div
                            style={{
                              fontSize: '11.5px',
                              padding: '5px 8px',
                              borderRadius: 'var(--radius-sm)',
                              background: reach.reachable ? 'var(--status-online-bg)' : 'var(--status-warning-bg)',
                              color: reach.reachable ? 'var(--status-online)' : 'var(--status-warning)',
                            }}
                          >
                            {reach.note}
                          </div>
                        )}

                        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '6px' }}>
                          <button
                            type="button"
                            className="btn btn-primary btn-sm"
                            onClick={() => onScanVLAN(v.cidr)}
                          >
                            <Play size={11} fill="currentColor" />
                            掃描此 VLAN
                          </button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}

          {/* Tab 2: Local Interfaces, Routing Table & ARP */}
          {subTab === 'inspector' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '8px' }}>
                <input
                  type="text"
                  className="control-input"
                  style={{ width: '260px' }}
                  value={inspectorQuery}
                  onChange={(e) => setInspectorQuery(e.target.value)}
                  placeholder="搜尋路由網段、閘道、ARP IP/MAC/廠商..."
                />
                <button type="button" className="btn btn-sm" onClick={loadInspector} disabled={loadingInspector}>
                  <RefreshCw size={13} />
                  {loadingInspector ? '讀取中...' : '重新整理'}
                </button>
              </div>

              <div className="wan-result-box">
                <div style={{ fontWeight: 600, fontSize: '13px', marginBottom: '8px' }}>
                  本機網卡 ({ifaces.length})
                </div>
                <div style={{ overflowX: 'auto' }}>
                  <table className="data-table" style={{ tableLayout: 'auto' }}>
                    <thead>
                      <tr>
                        <th>網卡</th>
                        <th>狀態</th>
                        <th>IPv4</th>
                        <th>MAC</th>
                        <th className="align-right">MTU</th>
                      </tr>
                    </thead>
                    <tbody>
                      {ifaces.map((ifc) => (
                        <tr key={ifc.name} style={{ cursor: 'default' }}>
                          <td className="tabular-mono" style={{ fontWeight: 600 }}>
                            {ifc.name} {ifc.vlanId > 0 ? `(VLAN ${ifc.vlanId})` : ''}
                          </td>
                          <td>
                            <span className="status-cell">
                              <span className={`status-dot ${ifc.up ? 'online' : 'offline'}`} />
                              {ifc.up ? 'UP' : 'DOWN'}
                            </span>
                          </td>
                          <td className="tabular-mono">{ifc.ipv4.join(', ') || '—'}</td>
                          <td className="tabular-mono">{ifc.mac || '—'}</td>
                          <td className="align-right tabular-mono">{ifc.mtu}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>

              <div className="wan-result-box">
                <div style={{ fontWeight: 600, fontSize: '13px', marginBottom: '8px' }}>
                  系統 IPv4 路由表 ({filteredRoutes.length})
                </div>
                <div style={{ overflowX: 'auto', maxHeight: '220px', overflowY: 'auto' }}>
                  <table className="data-table" style={{ tableLayout: 'auto' }}>
                    <thead>
                      <tr>
                        <th>目的地</th>
                        <th>閘道 (Gateway)</th>
                        <th>網卡</th>
                        <th className="align-right">Metric</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredRoutes.map((r, i) => (
                        <tr key={i} style={{ cursor: 'default' }}>
                          <td className="tabular-mono" style={{ fontWeight: 500 }}>{r.destination}</td>
                          <td className="tabular-mono">{r.gateway}</td>
                          <td className="tabular-mono">{r.interface || '—'}</td>
                          <td className="align-right tabular-mono">{r.metric || '—'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>

              <div className="wan-result-box">
                <div style={{ fontWeight: 600, fontSize: '13px', marginBottom: '8px' }}>
                  系統 ARP 快取表 ({filteredARP.length})
                </div>
                <div style={{ overflowX: 'auto', maxHeight: '220px', overflowY: 'auto' }}>
                  <table className="data-table" style={{ tableLayout: 'auto' }}>
                    <thead>
                      <tr>
                        <th>IP 位址</th>
                        <th>MAC 位址</th>
                        <th>網卡廠商 (OUI)</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredARP.map((a) => (
                        <tr key={a.ip} style={{ cursor: 'default' }}>
                          <td className="tabular-mono" style={{ fontWeight: 500 }}>{a.ip}</td>
                          <td className="tabular-mono">{a.mac}</td>
                          <td>{a.vendor}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          )}

          {/* Tab 3: CIDR Subnet Calculator & VLSM Splitter */}
          {subTab === 'subnet' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
              <div style={{ display: 'flex', gap: '8px', alignItems: 'center', flexWrap: 'wrap' }}>
                <input
                  type="text"
                  className="control-input tabular-mono"
                  style={{ width: '230px' }}
                  value={calcInput}
                  onChange={(e) => setCalcInput(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && void handleCalcSubnet()}
                  placeholder="例如 10.20.0.0/22"
                />
                <button type="button" className="btn btn-primary btn-sm" onClick={() => handleCalcSubnet()}>
                  <Calculator size={13} />
                  計算子網
                </button>
                {calcInfo && splitPrefixOptions.length > 0 && (
                  <>
                    <CustomSelect
                      value={splitPrefix}
                      options={splitPrefixOptions}
                      onChange={setSplitPrefix}
                      compact
                      minWidth={170}
                      ariaLabel="目標切割遮罩"
                    />
                    <button type="button" className="btn btn-sm" onClick={handleSplitSubnet}>
                      切割子網 (VLAN 規劃)
                    </button>
                  </>
                )}
              </div>

              {calcInfo && (
                <div className="wan-result-box">
                  <div className="info-grid" style={{ background: 'transparent', border: 'none', padding: 0, gridTemplateColumns: '120px 1fr 120px 1fr' }}>
                    <span className="info-label">標準 CIDR</span>
                    <span className="info-value tabular-mono" style={{ fontWeight: 600 }}>{calcInfo.cidr}</span>
                    <span className="info-label">可用主機數</span>
                    <span className="info-value tabular-mono" style={{ color: 'var(--status-online)', fontWeight: 600 }}>
                      {calcInfo.usableHosts.toLocaleString()} 台（總 {calcInfo.totalIps.toLocaleString()}）
                    </span>
                    <span className="info-label">網路位址</span>
                    <span className="info-value tabular-mono">{calcInfo.network}</span>
                    <span className="info-label">廣播位址</span>
                    <span className="info-value tabular-mono">{calcInfo.broadcast}</span>
                    <span className="info-label">可用 IP 範圍</span>
                    <span className="info-value tabular-mono">{calcInfo.firstUsable} – {calcInfo.lastUsable}</span>
                    <span className="info-label">網段屬性</span>
                    <span className="info-value">{calcInfo.class} · {calcInfo.isPrivate ? 'RFC1918 私有內網' : '公網 IP'}</span>
                    <span className="info-label">子網遮罩</span>
                    <span className="info-value tabular-mono">{calcInfo.subnetMask}</span>
                    <span className="info-label">Wildcard Mask</span>
                    <span className="info-value tabular-mono">{calcInfo.wildcardMask}</span>
                  </div>
                </div>
              )}

              {splitList.length > 0 && (
                <div className="wan-result-box">
                  <div style={{ fontWeight: 600, fontSize: '13px', marginBottom: '8px' }}>
                    子網切割規劃結果 ({splitList.length} 個子網)
                  </div>
                  <div style={{ maxHeight: '260px', overflowY: 'auto' }}>
                    <table className="data-table" style={{ tableLayout: 'auto' }}>
                      <thead>
                        <tr>
                          <th>#</th>
                          <th>CIDR</th>
                          <th>可用 IP 範圍</th>
                          <th className="align-right">可用主機</th>
                          <th className="align-right">操作</th>
                        </tr>
                      </thead>
                      <tbody>
                        {splitList.map((s, idx) => (
                          <tr key={s.cidr} style={{ cursor: 'default' }}>
                            <td className="tabular-mono" style={{ color: 'var(--text-muted)' }}>{idx + 1}</td>
                            <td className="tabular-mono" style={{ fontWeight: 600 }}>{s.cidr}</td>
                            <td className="tabular-mono">{s.firstUsable} – {s.lastUsable}</td>
                            <td className="align-right tabular-mono">{s.usableHosts}</td>
                            <td className="align-right">
                              <button
                                type="button"
                                className="btn btn-sm"
                                onClick={() => handleAddSubnetAsVLAN(s, idx)}
                              >
                                <Plus size={11} />
                                加入 VLAN
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Tab 4: Local Listening Ports */}
          {subTab === 'ports' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '8px' }}>
                <input
                  type="text"
                  className="control-input"
                  style={{ width: '250px' }}
                  value={portQuery}
                  onChange={(e) => setPortQuery(e.target.value)}
                  placeholder="搜尋埠號 (如 8080)、協議或程式名..."
                />
                <button type="button" className="btn btn-sm" onClick={loadListeningPorts} disabled={loadingPorts}>
                  <RefreshCw size={13} />
                  {loadingPorts ? '讀取中...' : '刷新監聽埠'}
                </button>
              </div>

              <div className="wan-result-box" style={{ maxHeight: '380px', overflowY: 'auto' }}>
                <table className="data-table" style={{ tableLayout: 'auto' }}>
                  <thead>
                    <tr>
                      <th>協議</th>
                      <th>監聽位址</th>
                      <th>Port</th>
                      <th>程式 / PID</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredPorts.map((p, i) => (
                      <tr key={`${p.protocol}-${p.localAddr}-${p.port}-${i}`} style={{ cursor: 'default' }}>
                        <td className="tabular-mono">{p.protocol}</td>
                        <td className="tabular-mono">{p.localAddr}</td>
                        <td className="tabular-mono" style={{ fontWeight: 600 }}>{p.port}</td>
                        <td className="tabular-mono" style={{ color: 'var(--text-secondary)' }}>{p.process || '—'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* Tab 5: Path MTU & Pure-Go Download Speed Test */}
          {subTab === 'mtu' && (
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(340px, 1fr))', gap: '14px' }}>
              <div className="wan-result-box" style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}>
                <div style={{ fontWeight: 600, fontSize: '13.5px' }}>Path MTU 路徑最大傳輸單元探測</div>
                <p style={{ margin: 0, fontSize: '12px', color: 'var(--text-secondary)' }}>
                  使用不分片 Ping 二分搜尋最大無分片封包大小，快速排除 VPN / PPPoE 造成的網頁卡住或封包黑洞。
                </p>
                <div style={{ display: 'flex', gap: '8px' }}>
                  <input
                    type="text"
                    className="control-input tabular-mono"
                    style={{ flex: 1 }}
                    value={mtuTarget}
                    onChange={(e) => setMtuTarget(e.target.value)}
                    placeholder="1.1.1.1 或 VPN 閘道 IP"
                    disabled={mtuRunning}
                  />
                  <button type="button" className="btn btn-primary btn-sm" onClick={handleProbeMTU} disabled={mtuRunning}>
                    {mtuRunning ? '探測中...' : '開始探測'}
                  </button>
                </div>

                {mtuResult && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', marginTop: '4px' }}>
                    {mtuResult.error ? (
                      <div style={{ color: 'var(--status-danger)', fontSize: '12.5px' }}>{mtuResult.error}</div>
                    ) : (
                      <>
                        <div className="tabular-mono" style={{ fontSize: '20px', fontWeight: 700, color: 'var(--status-online)' }}>
                          最佳 MTU：{mtuResult.optimalMtu} bytes
                        </div>
                        <div style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                          {mtuResult.recommendation}
                        </div>
                      </>
                    )}
                    {mtuResult.steps && mtuResult.steps.length > 0 && (
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '4px', marginTop: '4px' }}>
                        {mtuResult.steps.map((st, idx) => (
                          <span
                            key={idx}
                            className="port-pill"
                            style={{
                              borderColor: st.success ? 'var(--status-online-border)' : 'var(--status-danger-border)',
                              color: st.success ? 'var(--status-online)' : 'var(--status-danger)',
                            }}
                          >
                            MTU {st.mtuSize} {st.success ? '✓' : '✗'}
                          </span>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </div>

              <div className="wan-result-box" style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}>
                <div style={{ fontWeight: 600, fontSize: '13.5px' }}>外網下載頻寬測速 (Cloudflare)</div>
                <p style={{ margin: 0, fontSize: '12px', color: 'var(--text-secondary)' }}>
                  透過純 Go 串流下載 Cloudflare 測速端點，免開瀏覽器即可量測目前對外下載頻寬 (Mbps) 與 TTFB 延遲。
                </p>
                <div style={{ display: 'flex', gap: '8px', alignItems: 'center' }}>
                  <CustomSelect
                    value={speedSize}
                    options={SPEED_SIZE_OPTIONS}
                    onChange={setSpeedSize}
                    disabled={speedRunning}
                    compact
                    minWidth={160}
                    ariaLabel="測速檔案大小"
                  />
                  <button type="button" className="btn btn-primary btn-sm" onClick={handleSpeedTest} disabled={speedRunning}>
                    <Gauge size={13} />
                    {speedRunning ? '測速中...' : '開始測速'}
                  </button>
                </div>

                {speedResult && (
                  <div style={{ marginTop: '4px' }}>
                    {speedResult.error ? (
                      <div style={{ color: 'var(--status-danger)', fontSize: '12.5px' }}>{speedResult.error}</div>
                    ) : (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
                        <div className="tabular-mono" style={{ fontSize: '24px', fontWeight: 700, color: 'var(--accent-primary)' }}>
                          {speedResult.mbps.toFixed(1)} Mbps
                        </div>
                        <div className="tabular-mono" style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                          下載 {(speedResult.bytes / 1_000_000).toFixed(1)} MB · 耗時 {(speedResult.elapsedMs / 1000).toFixed(2)}s · TTFB {speedResult.ttfbMs.toFixed(0)} ms
                        </div>
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
          )}
        </div>
      </section>
    </div>
  );
}
