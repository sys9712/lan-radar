import { useCallback, useEffect, useRef, useState } from 'react';
import { api, isWailsRuntime } from './lib/bridge';
import { loadUIPrefs, patchUIPrefs } from './lib/uiPrefs';
import type {
  AlertEvent,
  DashboardSummary,
  DeviceType,
  Host,
  LivePingSample,
  NavTab,
  NetworkInterface,
  ScanConfig,
  ScanProgress,
  TracerouteHop,
  VLANProfile,
  WanHeartbeat,
} from './types/lan';
import { TopBar } from './components/TopBar';
import { Sidebar } from './components/Sidebar';
import { KpiStrip } from './components/KpiStrip';
import { DeviceTable, type DeviceFilter } from './components/DeviceTable';
import { HostDrawer } from './components/HostDrawer';
import { NetworkMapView } from './components/NetworkMapView';
import { PortsView } from './components/PortsView';
import { AlertsView } from './components/AlertsView';
import { WanDiagnosticsView } from './components/WanDiagnosticsView';
import { ToolboxView } from './components/ToolboxView';
import { SettingsView } from './components/SettingsView';

interface ToastMsg {
  id: string;
  title: string;
  body: string;
}

const DEFAULT_CONFIG: ScanConfig = {
  cidr: '192.168.1.0/24',
  portPreset: 'top25',
  customPorts: '22,80,443,445,3389,8080',
  concurrency: 64,
  timeoutMs: 800,
  autoIntervalMin: 0,
  scanOnStartup: true,
  closeToBackground: true,
  launchAtLogin: false,
  enableOsNotify: true,
  notifyNewDevice: true,
  notifyOffline: true,
  offlinePinnedOnly: false,
  notifyPortChange: true,
  notifyIpChange: true,
  webhookUrl: '',
};

const DEFAULT_SUMMARY: DashboardSummary = {
  onlineHosts: 0,
  totalHosts: 0,
  untrustedHosts: 0,
  avgRttMs: 0,
  totalOpenPorts: 0,
  unreadAlerts: 0,
  lastScanAt: 0,
  nextScanAt: 0,
};

const IDLE_PROGRESS: ScanProgress = {
  scanning: false,
  phase: 'idle',
  current: 0,
  total: 0,
  percent: 0,
  message: '',
  onlineFound: 0,
};

export function App() {
  const initialPrefsRef = useRef<ReturnType<typeof loadUIPrefs> | null>(null);
  if (!initialPrefsRef.current) {
    initialPrefsRef.current = loadUIPrefs();
  }
  const [theme, setTheme] = useState<'dark' | 'light'>(initialPrefsRef.current.theme);
  const [activeTab, setActiveTab] = useState<NavTab>(initialPrefsRef.current.activeTab);
  const [interfaces, setInterfaces] = useState<NetworkInterface[]>([]);
  const [vlans, setVlans] = useState<VLANProfile[]>([]);
  const [config, setConfig] = useState<ScanConfig>(DEFAULT_CONFIG);
  const [hosts, setHosts] = useState<Host[]>([]);
  const [summary, setSummary] = useState<DashboardSummary>(DEFAULT_SUMMARY);
  const [alerts, setAlerts] = useState<AlertEvent[]>([]);
  const [progress, setProgress] = useState<ScanProgress>(IDLE_PROGRESS);
  const [wanHeartbeat, setWanHeartbeat] = useState<WanHeartbeat | null>(null);

  const [selectedHostId, setSelectedHostId] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [deviceFilter, setDeviceFilter] = useState<DeviceFilter>(initialPrefsRef.current.deviceFilter);
  const [typeFilter, setTypeFilter] = useState<'all' | DeviceType>(initialPrefsRef.current.typeFilter);
  const [subnetOnly, setSubnetOnly] = useState(initialPrefsRef.current.subnetOnly);
  const [livePingHostId, setLivePingHostId] = useState<string | null>(null);
  const [livePingSamples, setLivePingSamples] = useState<LivePingSample[]>([]);
  const [toasts, setToasts] = useState<ToastMsg[]>([]);

  const searchInputRef = useRef<HTMLInputElement | null>(null);
  const didAutoScanRef = useRef(false);

  const pushToast = useCallback((title: string, body: string) => {
    const id = `${Date.now()}-${Math.random()}`;
    setToasts((prev) => [...prev.slice(-2), { id, title, body }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id));
    }, 4200);
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
  }, [theme]);

  useEffect(() => {
    patchUIPrefs({ theme, activeTab, deviceFilter, typeFilter, subnetOnly });
  }, [theme, activeTab, deviceFilter, typeFilter, subnetOnly]);

  // Stop live ping whenever selected host changes or drawer closes
  useEffect(() => {
    if (livePingHostId && livePingHostId !== selectedHostId) {
      void api.stopLivePing();
      setLivePingHostId(null);
      setLivePingSamples([]);
    }
  }, [selectedHostId, livePingHostId]);

  // Subscribe to backend events before initial load so startup auto-scan events are never missed.
  useEffect(() => {
    let active = true;

    const offProgress = api.onScanProgress((p) => setProgress(p));
    const offWanHb = api.onWANHeartbeat((hb) => setWanHeartbeat(hb));
    const offVlans = api.onVLANsUpdated((list) => setVlans(list));
    const offHostFound = api.onHostFound((found) => {
      setHosts((prev) => {
        const idx = prev.findIndex((h) => h.ip === found.ip || (!h.ip && h.id === found.id));
        if (idx >= 0) {
          const next = [...prev];
          next[idx] = {
            ...next[idx],
            online: true,
            rttMs: found.rttMs,
            hostname: next[idx].hostname || found.hostname,
            lastSeen: found.lastSeen,
          };
          return next;
        }
        return [
          ...prev,
          {
            ...found,
            latencyHistory: found.latencyHistory ?? [],
            ports: found.ports ?? [],
          },
        ];
      });
    });
    const offHosts = api.onHostsUpdated((list) => setHosts(list));
    const offSummary = api.onSummaryUpdated((sum) => setSummary(sum));
    const offAlerts = api.onNewAlerts((newEvents) => {
      setAlerts((prev) => [...newEvents, ...prev].slice(0, 200));
      if (newEvents.length === 1) {
        pushToast(newEvents[0].title, newEvents[0].message);
      } else if (newEvents.length > 1) {
        pushToast(`偵測到 ${newEvents.length} 項網路異動`, newEvents[0].message);
      }
    });
    const offError = api.onScanError((msg) => {
      if (msg) pushToast('掃描發生錯誤', msg);
    });
    const offPing = api.onLivePingSample((sample) => {
      setLivePingSamples((prev) => [...prev.slice(-39), sample]);
    });

    (async () => {
      try {
        const [ifaces, cfg, hostList, sum, alertList, hb, vlanList] = await Promise.all([
          api.getInterfaces(),
          api.getConfig(),
          api.getHosts(),
          api.getSummary(),
          api.getAlerts(),
          api.getWANHeartbeat(),
          api.getVLANs(),
        ]);
        if (!active) return;
        setInterfaces(ifaces);
        setConfig(cfg);
        setHosts(hostList);
        setSummary(sum);
        setAlerts(alertList);
        setWanHeartbeat(hb);
        setVlans(vlanList);

        if (cfg.scanOnStartup && cfg.cidr && !didAutoScanRef.current) {
          didAutoScanRef.current = true;
          void api
            .startScan(cfg.cidr, cfg.portPreset, cfg.customPorts)
            .catch((err) => pushToast('無法啟動自動掃描', String(err)));
        }
      } catch (err) {
        pushToast('初始化失敗', String(err));
      }
    })();

    return () => {
      active = false;
      offProgress();
      offWanHb();
      offVlans();
      offHostFound();
      offHosts();
      offSummary();
      offAlerts();
      offError();
      offPing();
    };
  }, [pushToast]);

  const handleStartScan = useCallback(async () => {
    try {
      await api.startScan(config.cidr, config.portPreset, config.customPorts);
    } catch (err) {
      pushToast('無法啟動掃描', String(err));
    }
  }, [config.cidr, config.portPreset, config.customPorts, pushToast]);

  const handleStopScan = useCallback(async () => {
    await api.stopScan();
  }, []);

  const handleQuitApp = useCallback(async () => {
    await api.quitApp();
  }, []);

  // Global keyboard shortcuts (Ctrl/Cmd+K, Ctrl/Cmd+R, Esc)
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const mod = e.metaKey || e.ctrlKey;
      if (mod && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setActiveTab('devices');
        window.setTimeout(() => searchInputRef.current?.focus(), 20);
        return;
      }
      if (mod && e.key.toLowerCase() === 'r') {
        e.preventDefault();
        if (progress.scanning) {
          void handleStopScan();
        } else {
          void handleStartScan();
        }
        return;
      }
      if (e.key === 'Escape') {
        if (document.activeElement === searchInputRef.current) {
          if (searchQuery) {
            setSearchQuery('');
          } else {
            searchInputRef.current?.blur();
          }
          return;
        }
        if (selectedHostId) {
          setSelectedHostId(null);
        } else if (searchQuery) {
          setSearchQuery('');
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [selectedHostId, searchQuery, progress.scanning, handleStartScan, handleStopScan]);

  const handleSaveConfig = async (next: ScanConfig) => {
    try {
      const saved = await api.saveConfig(next);
      setConfig(saved);
      pushToast('設定已儲存', '新的掃描與通知設定已生效');
    } catch (err) {
      pushToast('儲存設定失敗', String(err));
    }
  };

  const handleTestWebhook = async (url: string) => {
    try {
      await api.testWebhook(url);
      pushToast('Webhook 測試成功', '已成功送出測試通知至您的端點');
    } catch (err) {
      pushToast('Webhook 測試失敗', String(err));
    }
  };

  const handleAutoIntervalChange = async (minutes: number) => {
    const next = { ...config, autoIntervalMin: minutes };
    setConfig(next);
    try {
      const saved = await api.saveConfig(next);
      setConfig(saved);
      const sum = await api.getSummary();
      setSummary(sum);
    } catch (err) {
      pushToast('更新自動掃描失敗', String(err));
    }
  };

  const handleSaveHostMeta = async (
    hostId: string,
    customName: string,
    note: string,
    customDeviceType: string,
    trusted: boolean,
    pinned: boolean
  ) => {
    try {
      await api.updateHostMeta(hostId, customName, note, customDeviceType, trusted, pinned);
      pushToast('已儲存裝置設定', customName || '裝置資訊已更新');
    } catch (err) {
      pushToast('儲存失敗', String(err));
    }
  };

  const handleTogglePin = async (hostId: string) => {
    try {
      await api.toggleHostPin(hostId);
    } catch (err) {
      pushToast('釘選失敗', String(err));
    }
  };

  const handleTrustAll = async () => {
    try {
      await api.trustAllHosts();
      pushToast('已信任全部裝置', '所有目前已知裝置皆已加入可信任白名單');
    } catch (err) {
      pushToast('操作失敗', String(err));
    }
  };

  const handleClearOffline = async () => {
    try {
      const count = await api.clearOfflineHosts();
      pushToast('已清理離線裝置', `共移除 ${count} 筆未釘選的離線舊裝置紀錄`);
    } catch (err) {
      pushToast('清理失敗', String(err));
    }
  };

  const handleRunTraceroute = async (hostId: string): Promise<TracerouteHop[]> => {
    try {
      const hops = await api.runTraceroute(hostId);
      if (hops.length === 0) {
        pushToast('Traceroute 完成', '未取得路由跳點回應');
      }
      return hops;
    } catch (err) {
      pushToast('Traceroute 失敗', String(err));
      return [];
    }
  };

  const handleWakeOnLAN = async (hostId: string) => {
    try {
      await api.sendWakeOnLAN(hostId);
      pushToast('已發送 Wake-on-LAN', 'Magic Packet 喚醒封包已廣播至內網');
    } catch (err) {
      pushToast('WoL 喚醒失敗', String(err));
    }
  };

  const handleOpenWebURL = async (url: string) => {
    try {
      await api.openWebURL(url);
    } catch (err) {
      pushToast('開啟網址失敗', String(err));
    }
  };

  const handleToggleLivePing = async (hostId: string) => {
    if (livePingHostId === hostId) {
      await api.stopLivePing();
      setLivePingHostId(null);
      return;
    }
    setLivePingSamples([]);
    setLivePingHostId(hostId);
    try {
      await api.startLivePing(hostId);
    } catch (err) {
      setLivePingHostId(null);
      pushToast('無法啟動連續 Ping', String(err));
    }
  };

  const handleDeepScanHost = async (hostId: string, preset: string, customPorts: string) => {
    try {
      const updated = await api.deepScanHost(hostId, preset, customPorts);
      if (updated) {
        pushToast(
          '單機深度掃描完成',
          `${updated.ip} 偵測到 ${updated.ports.length} 個開放 Port`
        );
      }
    } catch (err) {
      pushToast('深度掃描失敗', String(err));
    }
  };

  const handleDeleteHost = async (hostId: string) => {
    try {
      await api.deleteHost(hostId);
      setSelectedHostId(null);
      pushToast('已移除裝置紀錄', '該主機已從已知裝置清單刪除');
    } catch (err) {
      pushToast('移除失敗', String(err));
    }
  };

  const handleMarkAlertRead = async (alertId: string) => {
    await api.markAlertRead(alertId);
    setAlerts((prev) => prev.map((a) => (a.id === alertId ? { ...a, read: true } : a)));
  };

  const handleMarkAllRead = async () => {
    await api.markAllAlertsRead();
    setAlerts((prev) => prev.map((a) => ({ ...a, read: true })));
  };

  const handleClearAlerts = async () => {
    await api.clearAlerts();
    setAlerts([]);
  };

  const handleExport = async (format: 'csv' | 'json') => {
    try {
      if (isWailsRuntime()) {
        const savedPath = await api.saveReportToFile(format);
        if (savedPath) {
          pushToast('報表匯出成功', `已儲存至 ${savedPath}`);
        }
        return;
      }
      const content = await api.exportReport(format);
      const blob = new Blob([content], {
        type: format === 'csv' ? 'text/csv;charset=utf-8' : 'application/json',
      });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `lan-radar-report.${format}`;
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      pushToast('匯出失敗', String(err));
    }
  };

  const handleInspectHost = (hostId: string) => {
    setActiveTab('devices');
    setSelectedHostId(hostId);
  };

  const selectedHost = hosts.find((h) => h.id === selectedHostId) ?? null;

  const renderDrawer = () =>
    selectedHost ? (
      <HostDrawer
        host={selectedHost}
        defaultCustomPorts={config.customPorts}
        livePingActive={livePingHostId === selectedHost.id}
        livePingSamples={livePingHostId === selectedHost.id ? livePingSamples : []}
        onClose={() => setSelectedHostId(null)}
        onSaveMeta={handleSaveHostMeta}
        onDeepScan={handleDeepScanHost}
        onWakeOnLAN={handleWakeOnLAN}
        onOpenWebURL={handleOpenWebURL}
        onToggleLivePing={handleToggleLivePing}
        onRunTraceroute={handleRunTraceroute}
        onDelete={handleDeleteHost}
      />
    ) : null;

  return (
    <div className="app-shell">
      <TopBar
        interfaces={interfaces}
        vlans={vlans}
        config={config}
        progress={progress}
        nextScanAt={summary.nextScanAt}
        theme={theme}
        onToggleTheme={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
        onCidrChange={(cidr) => setConfig((c) => ({ ...c, cidr }))}
        onPortPresetChange={(portPreset) => setConfig((c) => ({ ...c, portPreset }))}
        onAutoIntervalChange={handleAutoIntervalChange}
        onStartScan={handleStartScan}
        onStopScan={handleStopScan}
      />

      <div className="app-body">
        <Sidebar
          activeTab={activeTab}
          unreadAlerts={summary.unreadAlerts}
          lastScanAt={summary.lastScanAt}
          wanHeartbeat={wanHeartbeat}
          closeToBackground={config.closeToBackground}
          onSelectTab={setActiveTab}
          onToggleMini={() => void api.toggleMiniWindow()}
          onQuitApp={() => void handleQuitApp()}
        />

        <main className="main-content">
          {activeTab === 'devices' && (
            <>
              <KpiStrip
                summary={summary}
                onClickAlerts={() => setActiveTab('alerts')}
              />
              <div className="split-view">
                <DeviceTable
                  hosts={hosts}
                  alerts={alerts}
                  vlans={vlans}
                  cidr={config.cidr}
                  selectedHostId={selectedHostId}
                  searchQuery={searchQuery}
                  filter={deviceFilter}
                  typeFilter={typeFilter}
                  subnetOnly={subnetOnly}
                  scanning={progress.scanning}
                  searchInputRef={searchInputRef}
                  onSearchChange={setSearchQuery}
                  onFilterChange={setDeviceFilter}
                  onTypeFilterChange={setTypeFilter}
                  onToggleSubnetOnly={() => setSubnetOnly((v) => !v)}
                  onSelectHost={(id) =>
                    setSelectedHostId((prev) => (prev === id ? null : id))
                  }
                  onOpenHost={(id) => setSelectedHostId(id)}
                  onTogglePin={handleTogglePin}
                  onStartScan={handleStartScan}
                  onTrustAll={handleTrustAll}
                  onClearOffline={handleClearOffline}
                />
                {renderDrawer()}
              </div>
            </>
          )}

          {activeTab === 'map' && (
            <div className="split-view">
              <NetworkMapView
                cidr={config.cidr}
                hosts={hosts}
                selectedHostId={selectedHostId}
                onSelectHost={(id) =>
                  setSelectedHostId((prev) => (prev === id ? null : id))
                }
              />
              {renderDrawer()}
            </div>
          )}

          {activeTab === 'ports' && (
            <PortsView hosts={hosts} onInspectHost={handleInspectHost} />
          )}

          {activeTab === 'alerts' && (
            <AlertsView
              alerts={alerts}
              onMarkRead={handleMarkAlertRead}
              onMarkAllRead={handleMarkAllRead}
              onClearAll={handleClearAlerts}
              onInspectHost={handleInspectHost}
            />
          )}

          {activeTab === 'wan' && (
            <WanDiagnosticsView
              wanHeartbeat={wanHeartbeat}
              gatewayIP={
                hosts.find((h) => h.online && (h.customDeviceType === 'router' || h.deviceType === 'router'))?.ip ||
                hosts.find((h) => h.online && (h.ip.endsWith('.1') || h.ip.endsWith('.254')))?.ip ||
                ''
              }
              onNotify={pushToast}
            />
          )}

          {activeTab === 'toolbox' && (
            <ToolboxView
              vlans={vlans}
              onScanVLAN={(cidr) => {
                setConfig((c) => ({ ...c, cidr }));
                setActiveTab('devices');
                void api.startScan(cidr, config.portPreset, config.customPorts).catch((err) =>
                  pushToast('無法啟動 VLAN 掃描', String(err))
                );
              }}
              onNotify={pushToast}
            />
          )}

          {activeTab === 'settings' && (
            <SettingsView
              config={config}
              onSaveConfig={handleSaveConfig}
              onTestWebhook={handleTestWebhook}
              onExport={handleExport}
              onQuitApp={handleQuitApp}
            />
          )}
        </main>
      </div>

      {toasts.length > 0 && (
        <div className="toast-stack" aria-live="polite">
          {toasts.map((t) => (
            <div key={t.id} className="toast-item">
              <div style={{ fontWeight: 600 }}>{t.title}</div>
              <div style={{ color: 'var(--text-secondary)', marginTop: '2px' }}>{t.body}</div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default App;
