export type DeviceType =
  | 'router'
  | 'nas'
  | 'server'
  | 'windows'
  | 'mac'
  | 'mobile'
  | 'printer'
  | 'camera'
  | 'iot'
  | 'unknown';

export interface NetworkInterface {
  name: string;
  ip: string;
  cidr: string;
  subnet: string;
  mac: string;
  isDefault: boolean;
}

export interface PortInfo {
  port: number;
  protocol: string;
  service: string;
  banner: string;
  httpTitle?: string;
  tlsCn?: string;
  tlsExpiresAt?: number;
  tlsExpiring?: boolean;
  risk: 'normal' | 'sensitive';
  lastSeen: number;
}

export interface LatencySample {
  timestamp: number;
  rttMs: number;
  lossPct: number;
}

export interface LivePingSample {
  hostId: string;
  ip: string;
  seq: number;
  alive: boolean;
  rttMs: number;
  timestamp: number;
}

export interface TracerouteHop {
  hop: number;
  ip: string;
  rttMs: number;
  timeout: boolean;
}

export interface Host {
  id: string;
  ip: string;
  mac: string;
  hostname: string;
  vendor: string;
  deviceType: DeviceType;
  customDeviceType: DeviceType | '';
  trusted: boolean;
  pinned: boolean;
  checksTotal: number;
  checksOnline: number;
  discoveryInfo: string;
  customName: string;
  note: string;
  online: boolean;
  rttMs: number;
  minRttMs: number;
  maxRttMs: number;
  lossPct: number;
  latencyHistory: LatencySample[];
  ports: PortInfo[];
  firstSeen: number;
  lastSeen: number;
}

export type AlertType =
  | 'NEW_DEVICE'
  | 'IP_CHANGED'
  | 'HOST_OFFLINE'
  | 'HOST_ONLINE'
  | 'PORT_OPENED'
  | 'PORT_CLOSED';

export interface AlertEvent {
  id: string;
  type: AlertType;
  hostId: string;
  ip: string;
  mac: string;
  hostname: string;
  title: string;
  message: string;
  details: string;
  timestamp: number;
  read: boolean;
}

export interface ScanConfig {
  cidr: string;
  portPreset: 'top25' | 'top100' | 'custom';
  customPorts: string;
  concurrency: number;
  timeoutMs: number;
  autoIntervalMin: number;
  enableOsNotify: boolean;
  notifyNewDevice: boolean;
  notifyOffline: boolean;
  offlinePinnedOnly: boolean;
  notifyPortChange: boolean;
  notifyIpChange: boolean;
  webhookUrl: string;
}

export interface ScanProgress {
  scanning: boolean;
  phase: 'idle' | 'discovering' | 'ports' | 'finalizing';
  current: number;
  total: number;
  percent: number;
  message: string;
  onlineFound: number;
}

export interface DashboardSummary {
  onlineHosts: number;
  totalHosts: number;
  untrustedHosts: number;
  avgRttMs: number;
  totalOpenPorts: number;
  unreadAlerts: number;
  lastScanAt: number;
  nextScanAt: number;
}

export interface WanHeartbeat {
  online: boolean;
  target: string;
  rttMs: number;
  checkedAt: number;
}

export interface WanPublicIPInfo {
  ip: string;
  isp: string;
  country: string;
  city: string;
  asn: string;
  checkedAt: number;
}

export interface WanHealthStep {
  name: string;
  target: string;
  ok: boolean;
  rttMs: number;
  detail: string;
}

export interface WanHealthCheckResult {
  status: 'healthy' | 'degraded' | 'offline';
  summary: string;
  steps: WanHealthStep[];
  checkedAt: number;
}

export interface WanPingSample {
  target: string;
  seq: number;
  alive: boolean;
  rttMs: number;
  timestamp: number;
}

export interface WanTracerouteHop {
  hop: number;
  ip: string;
  hostname: string;
  rttMs: number;
  timeout: boolean;
}

export interface WanDNSResult {
  domain: string;
  recordType: string;
  server: string;
  elapsedMs: number;
  records: string[];
  error?: string;
}

export interface WanProbeResult {
  target: string;
  port: number;
  scheme: string;
  reachable: boolean;
  tcpMs: number;
  httpStatus?: number;
  ttfbMs?: number;
  httpTitle?: string;
  tlsCn?: string;
  tlsExpiresAt?: number;
  tlsExpiring?: boolean;
  error?: string;
}

export type NavTab = 'devices' | 'map' | 'ports' | 'alerts' | 'wan' | 'settings';
