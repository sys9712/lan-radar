import type { DeviceType, Host } from '../types/lan.ts';

export interface NameSuggestion {
  name: string;
  source: 'protocol' | 'http' | 'vendor_type';
  sourceLabel: string;
}

const PREFERRED_WEB_PORTS = [80, 443, 8080, 8443, 5000, 5001, 8006, 8123, 3000, 9000];

const GENERIC_HTTP_TITLES = [
  '400',
  '401',
  '403',
  '404',
  '500',
  '502',
  '503',
  'error',
  'not found',
  'forbidden',
  'unauthorized',
  'moved permanently',
  '301 moved',
  '302 found',
  'index of',
  'welcome to nginx',
  'apache2 ubuntu default',
  'apache2 debian default',
  'iis windows server',
  'document',
  'untitled',
  'login',
];

const CORP_SUFFIX_RE =
  /[\s,.-]+(?:incorporated|corporation|international|communications|technologies|technology|electronics|computer|networks|systems|trading|limited|gmbh|corp\.?|inc\.?|ltd\.?|llc\.?|co\.?|s\.a\.?)\s*$/i;

const TYPE_LABELS: Record<DeviceType, string> = {
  router: '路由器',
  nas: 'NAS',
  server: '伺服器',
  windows: 'Windows 電腦',
  mac: 'Mac',
  mobile: '手機',
  printer: '印表機',
  camera: '攝影機',
  iot: 'IoT 裝置',
  unknown: '',
};

function truncateChars(s: string, maxLen: number): string {
  const chars = [...s];
  if (chars.length <= maxLen) return s;
  return `${chars.slice(0, maxLen - 1).join('')}…`;
}

function cleanHostname(hostname: string, ip: string): string {
  let name = hostname.trim();
  if (!name || name === ip) return '';
  name = name.replace(/\.+$/, '');
  name = name.replace(/\.(local|lan|home)$/i, '');
  return name.trim();
}

function extractSSDPName(discoveryInfo: string): string {
  if (!discoveryInfo) return '';
  const segments = discoveryInfo.split(' · ');
  for (const seg of segments) {
    const trimmed = seg.trim();
    if (!/^upnp:/i.test(trimmed)) continue;
    let body = trimmed.replace(/^upnp:\s*/i, '').trim();
    const lower = body.toLowerCase();
    if (!body || lower.startsWith('urn:') || lower.startsWith('uuid:') || lower === 'upnp:rootdevice') {
      continue;
    }
    const upnpIdx = body.search(/upnp\/[\d.]+\s+/i);
    if (upnpIdx >= 0) {
      const after = body.slice(upnpIdx).replace(/^upnp\/[\d.]+\s+/i, '').trim();
      if (after) {
        body = after.replace(/\/[\d.]+.*$/, '').trim() || after;
      }
    }
    if (body) return truncateChars(body, 40);
  }
  return '';
}

function isGenericTitle(raw: string): boolean {
  const cleaned = raw.trim().replace(/[!.,:;]+$/g, '').trim().toLowerCase();
  if (!cleaned) return true;
  return GENERIC_HTTP_TITLES.some(
    (g) =>
      cleaned === g ||
      cleaned.startsWith(`${g} `) ||
      cleaned.startsWith(`${g}:`) ||
      cleaned.startsWith(`${g}-`) ||
      cleaned.startsWith(`${g}/`)
  );
}

function extractHTTPTitle(host: Host): string {
  const ports = host.ports ?? [];
  if (ports.length === 0) return '';

  const ordered = [
    ...PREFERRED_WEB_PORTS.flatMap((num) => ports.filter((p) => p.port === num)),
    ...ports.filter((p) => !PREFERRED_WEB_PORTS.includes(p.port)),
  ];

  for (const p of ordered) {
    const title = p.httpTitle?.trim() ?? '';
    if (title && !isGenericTitle(title)) {
      return truncateChars(title, 40);
    }
  }
  return '';
}

function shortenVendor(vendor: string): string {
  const orig = vendor.trim();
  if (!orig) return '';
  let cur = orig.replace(/[,\s.]+$/g, '').trim();
  for (let i = 0; i < 6; i++) {
    const next = cur.replace(CORP_SUFFIX_RE, '').replace(/[,\s.]+$/g, '').trim();
    if (next === cur) break;
    cur = next;
  }
  return cur || orig;
}

export function suggestDeviceName(host: Host): NameSuggestion | null {
  // Priority 1: mDNS / NetBIOS hostname or SSDP / UPnP info
  const cleanHost = cleanHostname(host.hostname || '', host.ip || '');
  if (cleanHost) {
    return { name: truncateChars(cleanHost, 40), source: 'protocol', sourceLabel: 'mDNS / NetBIOS' };
  }
  const ssdpName = extractSSDPName(host.discoveryInfo || '');
  if (ssdpName) {
    return { name: ssdpName, source: 'protocol', sourceLabel: 'SSDP / UPnP' };
  }

  // Priority 2: meaningful HTTP page title
  const httpTitle = extractHTTPTitle(host);
  if (httpTitle) {
    return { name: httpTitle, source: 'http', sourceLabel: 'HTTP 標題' };
  }

  // Priority 3: vendor + device type
  const shortVendor = shortenVendor(host.vendor || '');
  const effType: DeviceType = host.customDeviceType || host.deviceType || 'unknown';
  const typeLabel = TYPE_LABELS[effType] ?? '';

  if (shortVendor && typeLabel) {
    const vl = shortVendor.toLowerCase();
    const tl = typeLabel.toLowerCase();
    const name = vl.includes(tl) || tl.includes(vl) ? shortVendor : `${shortVendor} ${typeLabel}`;
    return { name: truncateChars(name, 40), source: 'vendor_type', sourceLabel: '廠商與類型' };
  }
  if (shortVendor) {
    return { name: truncateChars(`${shortVendor} 裝置`, 40), source: 'vendor_type', sourceLabel: '廠商與類型' };
  }
  if (typeLabel) {
    return { name: typeLabel, source: 'vendor_type', sourceLabel: '廠商與類型' };
  }
  return null;
}
