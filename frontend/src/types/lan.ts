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
  scanOnStartup: boolean;
  closeToBackground: boolean;
  launchAtLogin: boolean;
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

export interface VLANProfile {
  id: string;
  vlanId: number;
  name: string;
  cidr: string;
  gateway: string;
  color: string;
  note: string;
}

export interface LocalVLANInterface {
  name: string;
  vlanId: number;
  parent: string;
  ips: string[];
  mac: string;
  mtu: number;
  up: boolean;
}

export interface VLANReachability {
  profileId: string;
  vlanId: number;
  name: string;
  cidr: string;
  gateway: string;
  reachable: boolean;
  rttMs: number;
  sameL2: boolean;
  status: 'reachable' | 'isolated' | 'no_gateway';
  note: string;
}

export interface InterfaceDetail {
  name: string;
  up: boolean;
  loopback: boolean;
  mtu: number;
  mac: string;
  ipv4: string[];
  ipv6: string[];
  flags: string;
  vlanId: number;
}

export interface RouteEntry {
  destination: string;
  gateway: string;
  interface: string;
  metric: string;
  raw: string;
}

export interface ARPEntry {
  ip: string;
  mac: string;
  vendor: string;
}

export interface ListeningPort {
  protocol: string;
  localAddr: string;
  port: number;
  process: string;
}

export interface SubnetInfo {
  cidr: string;
  inputIp: string;
  network: string;
  broadcast: string;
  firstUsable: string;
  lastUsable: string;
  subnetMask: string;
  wildcardMask: string;
  prefix: number;
  totalIps: number;
  usableHosts: number;
  class: string;
  isPrivate: boolean;
}

export interface MTUStep {
  payloadSize: number;
  mtuSize: number;
  success: boolean;
}

export interface MTUResult {
  target: string;
  maxPayload: number;
  optimalMtu: number;
  steps: MTUStep[];
  recommendation: string;
  error?: string;
}

export interface SpeedTestResult {
  url: string;
  bytes: number;
  elapsedMs: number;
  mbps: number;
  ttfbMs: number;
  error?: string;
}

export type NavTab = 'devices' | 'map' | 'ports' | 'alerts' | 'wan' | 'toolbox' | 'settings';

export type DeviceFilter =
  | 'all'
  | 'online'
  | 'offline'
  | 'pinned'
  | 'recent'
  | 'ports'
  | 'untrusted';

export type SortKey = 'status' | 'type' | 'ip' | 'name' | 'rtt' | 'uptime' | 'ports' | 'lastSeen';
export type SortDir = 'asc' | 'desc';
