import { Events } from '@wailsio/runtime';
import * as AppBinding from '../../bindings/github.com/sys9712/lan-radar/app';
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

export function isWailsRuntime(): boolean {
  return typeof window !== 'undefined' && typeof (window as { _wails?: { invoke?: unknown } })._wails?.invoke === 'function';
}

function onEvent<T>(eventName: string, cb: (data: T) => void): () => void {
  return Events.On(eventName, (ev) => {
    cb(ev.data as T);
  });
}

export const api = {
  async getInterfaces(): Promise<NetworkInterface[]> {
    return ((await AppBinding.GetInterfaces()) ?? []) as unknown as NetworkInterface[];
  },

  async getHosts(): Promise<Host[]> {
    return ((await AppBinding.GetHosts()) ?? []) as unknown as Host[];
  },

  async getSummary(): Promise<DashboardSummary> {
    return (await AppBinding.GetSummary()) as unknown as DashboardSummary;
  },

  async getConfig(): Promise<ScanConfig> {
    return (await AppBinding.GetConfig()) as unknown as ScanConfig;
  },

  async saveConfig(cfg: ScanConfig): Promise<ScanConfig> {
    return (await AppBinding.SaveConfig(cfg as unknown as Parameters<typeof AppBinding.SaveConfig>[0])) as unknown as ScanConfig;
  },

  async startScan(cidr: string, portPreset: string, customPorts: string): Promise<void> {
    return AppBinding.StartScan(cidr, portPreset, customPorts);
  },

  async stopScan(): Promise<void> {
    return AppBinding.StopScan();
  },

  async deepScanHost(hostID: string, preset: string, customPorts: string): Promise<Host | null> {
    return (await AppBinding.DeepScanHost(hostID, preset, customPorts)) as unknown as Host;
  },

  async updateHostMeta(
    hostID: string,
    customName: string,
    note: string,
    customDeviceType: string,
    trusted: boolean,
    pinned: boolean
  ): Promise<Host | null> {
    return (await AppBinding.UpdateHostMeta(
      hostID,
      customName,
      note,
      customDeviceType,
      trusted,
      pinned
    )) as unknown as Host;
  },

  async toggleHostPin(hostID: string): Promise<Host | null> {
    return (await AppBinding.ToggleHostPin(hostID)) as unknown as Host;
  },

  async trustAllHosts(): Promise<void> {
    return AppBinding.TrustAllHosts();
  },

  async clearOfflineHosts(): Promise<number> {
    return AppBinding.ClearOfflineHosts();
  },

  async runTraceroute(hostID: string): Promise<TracerouteHop[]> {
    return ((await AppBinding.RunTraceroute(hostID)) ?? []) as unknown as TracerouteHop[];
  },

  async testWebhook(webhookURL: string): Promise<void> {
    return AppBinding.TestWebhook(webhookURL);
  },

  async sendWakeOnLAN(hostID: string): Promise<void> {
    return AppBinding.SendWakeOnLAN(hostID);
  },

  async openWebURL(rawURL: string): Promise<void> {
    return AppBinding.OpenWebURL(rawURL);
  },

  async startLivePing(hostID: string): Promise<void> {
    return AppBinding.StartLivePing(hostID);
  },

  async stopLivePing(): Promise<void> {
    return AppBinding.StopLivePing();
  },

  async deleteHost(hostID: string): Promise<void> {
    return AppBinding.DeleteHost(hostID);
  },

  async getAlerts(): Promise<AlertEvent[]> {
    return ((await AppBinding.GetAlerts()) ?? []) as unknown as AlertEvent[];
  },

  async markAlertRead(alertID: string): Promise<void> {
    return AppBinding.MarkAlertRead(alertID);
  },

  async markAllAlertsRead(): Promise<void> {
    return AppBinding.MarkAllAlertsRead();
  },

  async clearAlerts(): Promise<void> {
    return AppBinding.ClearAlerts();
  },

  async exportReport(format: 'csv' | 'json'): Promise<string> {
    return AppBinding.ExportReport(format);
  },

  async saveReportToFile(format: 'csv' | 'json'): Promise<string> {
    return AppBinding.SaveReportToFile(format);
  },

  onScanProgress(cb: (p: ScanProgress) => void): () => void {
    return onEvent<ScanProgress>('scan:progress', cb);
  },

  onHostFound(cb: (host: Host) => void): () => void {
    return onEvent<Host>('scan:host_found', cb);
  },

  onHostsUpdated(cb: (hosts: Host[]) => void): () => void {
    return onEvent<Host[]>('hosts:updated', (data) => cb(data ?? []));
  },

  onSummaryUpdated(cb: (summary: DashboardSummary) => void): () => void {
    return onEvent<DashboardSummary>('summary:updated', cb);
  },

  onNewAlerts(cb: (alerts: AlertEvent[]) => void): () => void {
    return onEvent<AlertEvent[]>('alerts:new', (data) => cb(data ?? []));
  },

  onScanError(cb: (msg: string) => void): () => void {
    return onEvent<string>('scan:error', (data) => cb(String(data ?? '')));
  },

  onLivePingSample(cb: (sample: LivePingSample) => void): () => void {
    return onEvent<LivePingSample>('ping:sample', cb);
  },

  async getWANHeartbeat(): Promise<WanHeartbeat> {
    return (await AppBinding.GetWANHeartbeat()) as unknown as WanHeartbeat;
  },

  async refreshWANHeartbeat(): Promise<WanHeartbeat> {
    return (await AppBinding.RefreshWANHeartbeat()) as unknown as WanHeartbeat;
  },

  async getWANInfo(): Promise<WanPublicIPInfo> {
    return (await AppBinding.GetWANInfo()) as unknown as WanPublicIPInfo;
  },

  async runWANHealthCheck(): Promise<WanHealthCheckResult> {
    return (await AppBinding.RunWANHealthCheck()) as unknown as WanHealthCheckResult;
  },

  async startWANPing(targets: string[]): Promise<void> {
    return AppBinding.StartWANPing(targets);
  },

  async stopWANPing(): Promise<void> {
    return AppBinding.StopWANPing();
  },

  async runWANTraceroute(target: string): Promise<WanTracerouteHop[]> {
    return ((await AppBinding.RunWANTraceroute(target)) ?? []) as unknown as WanTracerouteHop[];
  },

  async runWANDNSLookup(domain: string, recordType: string, server: string): Promise<WanDNSResult> {
    return (await AppBinding.RunWANDNSLookup(domain, recordType, server)) as unknown as WanDNSResult;
  },

  async runWANEndpointProbe(target: string, port: number): Promise<WanProbeResult> {
    return (await AppBinding.RunWANEndpointProbe(target, port)) as unknown as WanProbeResult;
  },

  onWANHeartbeat(cb: (hb: WanHeartbeat) => void): () => void {
    return onEvent<WanHeartbeat>('wan:heartbeat', cb);
  },

  onWANPingBatch(cb: (batch: WanPingSample[]) => void): () => void {
    return onEvent<WanPingSample[]>('wan:ping_batch', (data) => cb(data ?? []));
  },

  async getVLANs(): Promise<VLANProfile[]> {
    return ((await AppBinding.GetVLANs()) ?? []) as unknown as VLANProfile[];
  },

  async saveVLAN(v: VLANProfile): Promise<VLANProfile> {
    return (await AppBinding.SaveVLAN(v as unknown as Parameters<typeof AppBinding.SaveVLAN>[0])) as unknown as VLANProfile;
  },

  async deleteVLAN(id: string): Promise<void> {
    return AppBinding.DeleteVLAN(id);
  },

  async detectLocalVLANs(): Promise<LocalVLANInterface[]> {
    return ((await AppBinding.DetectLocalVLANs()) ?? []) as unknown as LocalVLANInterface[];
  },

  async testVLANReachability(): Promise<VLANReachability[]> {
    return ((await AppBinding.TestVLANReachability()) ?? []) as unknown as VLANReachability[];
  },

  async getLocalInterfacesDetail(): Promise<InterfaceDetail[]> {
    return ((await AppBinding.GetLocalInterfacesDetail()) ?? []) as unknown as InterfaceDetail[];
  },

  async getRoutingTable(): Promise<RouteEntry[]> {
    return ((await AppBinding.GetRoutingTable()) ?? []) as unknown as RouteEntry[];
  },

  async getARPTableEntries(): Promise<ARPEntry[]> {
    return ((await AppBinding.GetARPTableEntries()) ?? []) as unknown as ARPEntry[];
  },

  async getLocalListeningPorts(): Promise<ListeningPort[]> {
    return ((await AppBinding.GetLocalListeningPorts()) ?? []) as unknown as ListeningPort[];
  },

  async calculateSubnet(cidr: string): Promise<SubnetInfo> {
    return (await AppBinding.CalculateSubnet(cidr)) as unknown as SubnetInfo;
  },

  async splitSubnet(cidr: string, newPrefix: number): Promise<SubnetInfo[]> {
    return ((await AppBinding.SplitSubnet(cidr, newPrefix)) ?? []) as unknown as SubnetInfo[];
  },

  async probePathMTU(target: string): Promise<MTUResult> {
    return (await AppBinding.ProbePathMTU(target)) as unknown as MTUResult;
  },

  async runSpeedTest(sizeMB: number): Promise<SpeedTestResult> {
    return (await AppBinding.RunSpeedTest(sizeMB)) as unknown as SpeedTestResult;
  },

  async generateDiagnosticReport(): Promise<string> {
    return AppBinding.GenerateDiagnosticReport();
  },

  async saveDiagnosticReportToFile(): Promise<string> {
    return AppBinding.SaveDiagnosticReportToFile();
  },

  onVLANsUpdated(cb: (vlans: VLANProfile[]) => void): () => void {
    return onEvent<VLANProfile[]>('vlans:updated', (data) => cb(data ?? []));
  },

  async showMainWindow(): Promise<void> {
    return AppBinding.ShowMainWindow();
  },

  async toggleMainWindow(): Promise<void> {
    return AppBinding.ToggleMainWindow();
  },

  async showMiniWindow(): Promise<void> {
    return AppBinding.ShowMiniWindow();
  },

  async hideMiniWindow(): Promise<void> {
    return AppBinding.HideMiniWindow();
  },

  async toggleMiniWindow(): Promise<void> {
    return AppBinding.ToggleMiniWindow();
  },

  async getMiniAlwaysOnTop(): Promise<boolean> {
    return AppBinding.GetMiniAlwaysOnTop();
  },

  async setMiniAlwaysOnTop(onTop: boolean): Promise<boolean> {
    return AppBinding.SetMiniAlwaysOnTop(onTop);
  },

  onMiniAlwaysOnTop(cb: (onTop: boolean) => void): () => void {
    return onEvent<boolean>('mini:always_on_top', (data) => cb(Boolean(data)));
  },

  async quitApp(): Promise<void> {
    return AppBinding.QuitApp();
  },
};
