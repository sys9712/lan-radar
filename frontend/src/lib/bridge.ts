import type {
  ARPEntry,
  AlertEvent,
  DashboardSummary,
  Host,
  InterfaceDetail,
  ListeningPort,
  LivePingSample,
  LocalVLANInterface,
  MTUResult,
  NetworkInterface,
  RouteEntry,
  ScanConfig,
  ScanProgress,
  SpeedTestResult,
  SubnetInfo,
  TracerouteHop,
  VLANProfile,
  VLANReachability,
  WanDNSResult,
  WanHealthCheckResult,
  WanHeartbeat,
  WanPingSample,
  WanProbeResult,
  WanPublicIPInfo,
  WanTracerouteHop,
} from '../types/lan';

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetInterfaces(): Promise<NetworkInterface[]>;
          GetHosts(): Promise<Host[]>;
          GetSummary(): Promise<DashboardSummary>;
          GetConfig(): Promise<ScanConfig>;
          SaveConfig(cfg: ScanConfig): Promise<ScanConfig>;
          StartScan(cidr: string, portPreset: string, customPorts: string): Promise<void>;
          StopScan(): Promise<void>;
          DeepScanHost(hostID: string, preset: string, customPorts: string): Promise<Host>;
          UpdateHostMeta(
            hostID: string,
            customName: string,
            note: string,
            customDeviceType: string,
            trusted: boolean,
            pinned: boolean
          ): Promise<Host>;
          ToggleHostPin(hostID: string): Promise<Host>;
          TrustAllHosts(): Promise<void>;
          ClearOfflineHosts(): Promise<number>;
          RunTraceroute(hostID: string): Promise<TracerouteHop[]>;
          TestWebhook(webhookURL: string): Promise<void>;
          SendWakeOnLAN(hostID: string): Promise<void>;
          OpenWebURL(rawURL: string): Promise<void>;
          StartLivePing(hostID: string): Promise<void>;
          StopLivePing(): Promise<void>;
          DeleteHost(hostID: string): Promise<void>;
          GetAlerts(): Promise<AlertEvent[]>;
          MarkAlertRead(alertID: string): Promise<void>;
          MarkAllAlertsRead(): Promise<void>;
          ClearAlerts(): Promise<void>;
          ExportReport(format: string): Promise<string>;
          SaveReportToFile(format: string): Promise<string>;
          GetWANHeartbeat(): Promise<WanHeartbeat>;
          RefreshWANHeartbeat(): Promise<WanHeartbeat>;
          GetWANInfo(): Promise<WanPublicIPInfo>;
          RunWANHealthCheck(): Promise<WanHealthCheckResult>;
          StartWANPing(targets: string[]): Promise<void>;
          StopWANPing(): Promise<void>;
          RunWANTraceroute(target: string): Promise<WanTracerouteHop[]>;
          RunWANDNSLookup(domain: string, recordType: string, server: string): Promise<WanDNSResult>;
          RunWANEndpointProbe(target: string, port: number): Promise<WanProbeResult>;
          GetVLANs(): Promise<VLANProfile[]>;
          SaveVLAN(v: VLANProfile): Promise<VLANProfile>;
          DeleteVLAN(id: string): Promise<void>;
          DetectLocalVLANs(): Promise<LocalVLANInterface[]>;
          TestVLANReachability(): Promise<VLANReachability[]>;
          GetLocalInterfacesDetail(): Promise<InterfaceDetail[]>;
          GetRoutingTable(): Promise<RouteEntry[]>;
          GetARPTableEntries(): Promise<ARPEntry[]>;
          GetLocalListeningPorts(): Promise<ListeningPort[]>;
          CalculateSubnet(cidr: string): Promise<SubnetInfo>;
          SplitSubnet(cidr: string, newPrefix: number): Promise<SubnetInfo[]>;
          ProbePathMTU(target: string): Promise<MTUResult>;
          RunSpeedTest(sizeMB: number): Promise<SpeedTestResult>;
          GenerateDiagnosticReport(): Promise<string>;
          SaveDiagnosticReportToFile(): Promise<string>;
          QuitApp(): Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void;
    };
  }
}

function getApp() {
  return window.go?.main?.App;
}

export function isWailsRuntime(): boolean {
  return Boolean(getApp());
}

export const api = {
  async getInterfaces(): Promise<NetworkInterface[]> {
    const app = getApp();
    if (!app) {
      return [
        {
          name: 'eth0',
          ip: '192.168.1.100',
          cidr: '192.168.1.0/24',
          subnet: '192.168.1.100/24',
          mac: '00:15:5D:01:02:03',
          isDefault: true,
        },
      ];
    }
    return (await app.GetInterfaces()) ?? [];
  },

  async getHosts(): Promise<Host[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetHosts()) ?? [];
  },

  async getSummary(): Promise<DashboardSummary> {
    const app = getApp();
    if (!app) {
      return {
        onlineHosts: 0,
        totalHosts: 0,
        untrustedHosts: 0,
        avgRttMs: 0,
        totalOpenPorts: 0,
        unreadAlerts: 0,
        lastScanAt: 0,
        nextScanAt: 0,
      };
    }
    return app.GetSummary();
  },

  async getConfig(): Promise<ScanConfig> {
    const app = getApp();
    if (!app) {
      return {
        cidr: '192.168.1.0/24',
        portPreset: 'top25',
        customPorts: '22,80,443,445,3389,8080',
        concurrency: 64,
        timeoutMs: 800,
        autoIntervalMin: 0,
        scanOnStartup: true,
        closeToBackground: false,
        launchAtLogin: false,
        enableOsNotify: true,
        notifyNewDevice: true,
        notifyOffline: true,
        offlinePinnedOnly: false,
        notifyPortChange: true,
        notifyIpChange: true,
        webhookUrl: '',
      };
    }
    return app.GetConfig();
  },

  async saveConfig(cfg: ScanConfig): Promise<ScanConfig> {
    const app = getApp();
    if (!app) return cfg;
    return app.SaveConfig(cfg);
  },

  async startScan(cidr: string, portPreset: string, customPorts: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StartScan(cidr, portPreset, customPorts);
  },

  async stopScan(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StopScan();
  },

  async deepScanHost(hostID: string, preset: string, customPorts: string): Promise<Host | null> {
    const app = getApp();
    if (!app) return null;
    return app.DeepScanHost(hostID, preset, customPorts);
  },

  async updateHostMeta(
    hostID: string,
    customName: string,
    note: string,
    customDeviceType: string,
    trusted: boolean,
    pinned: boolean
  ): Promise<Host | null> {
    const app = getApp();
    if (!app) return null;
    return app.UpdateHostMeta(hostID, customName, note, customDeviceType, trusted, pinned);
  },

  async toggleHostPin(hostID: string): Promise<Host | null> {
    const app = getApp();
    if (!app) return null;
    return app.ToggleHostPin(hostID);
  },

  async trustAllHosts(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.TrustAllHosts();
  },

  async clearOfflineHosts(): Promise<number> {
    const app = getApp();
    if (!app) return 0;
    return app.ClearOfflineHosts();
  },

  async runTraceroute(hostID: string): Promise<TracerouteHop[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.RunTraceroute(hostID)) ?? [];
  },

  async testWebhook(webhookURL: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.TestWebhook(webhookURL);
  },

  async sendWakeOnLAN(hostID: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.SendWakeOnLAN(hostID);
  },

  async openWebURL(rawURL: string): Promise<void> {
    const app = getApp();
    if (!app) {
      window.open(rawURL, '_blank', 'noopener,noreferrer');
      return;
    }
    return app.OpenWebURL(rawURL);
  },

  async startLivePing(hostID: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StartLivePing(hostID);
  },

  async stopLivePing(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StopLivePing();
  },

  async deleteHost(hostID: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.DeleteHost(hostID);
  },

  async getAlerts(): Promise<AlertEvent[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetAlerts()) ?? [];
  },

  async markAlertRead(alertID: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.MarkAlertRead(alertID);
  },

  async markAllAlertsRead(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.MarkAllAlertsRead();
  },

  async clearAlerts(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.ClearAlerts();
  },

  async exportReport(format: 'csv' | 'json'): Promise<string> {
    const app = getApp();
    if (!app) return '';
    return app.ExportReport(format);
  },

  async saveReportToFile(format: 'csv' | 'json'): Promise<string> {
    const app = getApp();
    if (!app) return '';
    return app.SaveReportToFile(format);
  },

  onScanProgress(cb: (p: ScanProgress) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('scan:progress', (data) => cb(data as ScanProgress));
  },

  onHostFound(cb: (host: Host) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('scan:host_found', (data) => cb(data as Host));
  },

  onHostsUpdated(cb: (hosts: Host[]) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('hosts:updated', (data) => cb((data as Host[]) ?? []));
  },

  onSummaryUpdated(cb: (summary: DashboardSummary) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('summary:updated', (data) => cb(data as DashboardSummary));
  },

  onNewAlerts(cb: (alerts: AlertEvent[]) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('alerts:new', (data) => cb((data as AlertEvent[]) ?? []));
  },

  onScanError(cb: (msg: string) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('scan:error', (data) => cb(String(data ?? '')));
  },

  onLivePingSample(cb: (sample: LivePingSample) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('ping:sample', (data) => cb(data as LivePingSample));
  },

  async getWANHeartbeat(): Promise<WanHeartbeat> {
    const app = getApp();
    if (!app) {
      return { online: false, target: '1.1.1.1', rttMs: 0, checkedAt: 0 };
    }
    return app.GetWANHeartbeat();
  },

  async refreshWANHeartbeat(): Promise<WanHeartbeat> {
    const app = getApp();
    if (!app) {
      return { online: false, target: '1.1.1.1', rttMs: 0, checkedAt: 0 };
    }
    return app.RefreshWANHeartbeat();
  },

  async getWANInfo(): Promise<WanPublicIPInfo> {
    const app = getApp();
    if (!app) {
      return { ip: '—', isp: '—', country: '', city: '', asn: '', checkedAt: 0 };
    }
    return app.GetWANInfo();
  },

  async runWANHealthCheck(): Promise<WanHealthCheckResult> {
    const app = getApp();
    if (!app) {
      return { status: 'offline', summary: '非桌面環境', steps: [], checkedAt: Date.now() };
    }
    return app.RunWANHealthCheck();
  },

  async startWANPing(targets: string[]): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StartWANPing(targets);
  },

  async stopWANPing(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.StopWANPing();
  },

  async runWANTraceroute(target: string): Promise<WanTracerouteHop[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.RunWANTraceroute(target)) ?? [];
  },

  async runWANDNSLookup(domain: string, recordType: string, server: string): Promise<WanDNSResult> {
    const app = getApp();
    if (!app) {
      return { domain, recordType, server, elapsedMs: 0, records: [], error: '非桌面環境' };
    }
    return app.RunWANDNSLookup(domain, recordType, server);
  },

  async runWANEndpointProbe(target: string, port: number): Promise<WanProbeResult> {
    const app = getApp();
    if (!app) {
      return { target, port, scheme: 'https', reachable: false, tcpMs: 0, error: '非桌面環境' };
    }
    return app.RunWANEndpointProbe(target, port);
  },

  onWANHeartbeat(cb: (hb: WanHeartbeat) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('wan:heartbeat', (data) => cb(data as WanHeartbeat));
  },

  onWANPingBatch(cb: (batch: WanPingSample[]) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('wan:ping_batch', (data) => cb((data as WanPingSample[]) ?? []));
  },

  async getVLANs(): Promise<VLANProfile[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetVLANs()) ?? [];
  },

  async saveVLAN(v: VLANProfile): Promise<VLANProfile> {
    const app = getApp();
    if (!app) return v;
    return app.SaveVLAN(v);
  },

  async deleteVLAN(id: string): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.DeleteVLAN(id);
  },

  async detectLocalVLANs(): Promise<LocalVLANInterface[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.DetectLocalVLANs()) ?? [];
  },

  async testVLANReachability(): Promise<VLANReachability[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.TestVLANReachability()) ?? [];
  },

  async getLocalInterfacesDetail(): Promise<InterfaceDetail[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetLocalInterfacesDetail()) ?? [];
  },

  async getRoutingTable(): Promise<RouteEntry[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetRoutingTable()) ?? [];
  },

  async getARPTableEntries(): Promise<ARPEntry[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetARPTableEntries()) ?? [];
  },

  async getLocalListeningPorts(): Promise<ListeningPort[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.GetLocalListeningPorts()) ?? [];
  },

  async calculateSubnet(cidr: string): Promise<SubnetInfo> {
    const app = getApp();
    if (!app) {
      throw new Error('非桌面環境');
    }
    return app.CalculateSubnet(cidr);
  },

  async splitSubnet(cidr: string, newPrefix: number): Promise<SubnetInfo[]> {
    const app = getApp();
    if (!app) return [];
    return (await app.SplitSubnet(cidr, newPrefix)) ?? [];
  },

  async probePathMTU(target: string): Promise<MTUResult> {
    const app = getApp();
    if (!app) {
      return { target, maxPayload: 0, optimalMtu: 0, steps: [], recommendation: '', error: '非桌面環境' };
    }
    return app.ProbePathMTU(target);
  },

  async runSpeedTest(sizeMB: number): Promise<SpeedTestResult> {
    const app = getApp();
    if (!app) {
      return { url: '', bytes: 0, elapsedMs: 0, mbps: 0, ttfbMs: 0, error: '非桌面環境' };
    }
    return app.RunSpeedTest(sizeMB);
  },

  async generateDiagnosticReport(): Promise<string> {
    const app = getApp();
    if (!app) return '';
    return app.GenerateDiagnosticReport();
  },

  async saveDiagnosticReportToFile(): Promise<string> {
    const app = getApp();
    if (!app) return '';
    return app.SaveDiagnosticReportToFile();
  },

  onVLANsUpdated(cb: (vlans: VLANProfile[]) => void): () => void {
    if (!window.runtime?.EventsOn) return () => {};
    return window.runtime.EventsOn('vlans:updated', (data) => cb((data as VLANProfile[]) ?? []));
  },

  async quitApp(): Promise<void> {
    const app = getApp();
    if (!app) return;
    return app.QuitApp();
  },
};
