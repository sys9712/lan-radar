import test from 'node:test';
import assert from 'node:assert/strict';
import { suggestDeviceName } from '../src/lib/suggestName.ts';
import type { Host } from '../src/types/lan.ts';

function baseHost(overrides: Partial<Host> = {}): Host {
  return {
    id: 'AA:BB:CC:DD:EE:FF',
    ip: '192.168.0.10',
    mac: 'AA:BB:CC:DD:EE:FF',
    hostname: '',
    vendor: '',
    deviceType: 'unknown',
    customDeviceType: '',
    trusted: false,
    pinned: false,
    checksTotal: 1,
    checksOnline: 1,
    discoveryInfo: '',
    customName: '',
    note: '',
    online: true,
    rttMs: 1,
    minRttMs: 1,
    maxRttMs: 1,
    lossPct: 0,
    latencyHistory: [],
    ports: [],
    firstSeen: 0,
    lastSeen: 0,
    ...overrides,
  };
}

test('suggestDeviceName prefers hostname and cleans .local suffix', () => {
  const s = suggestDeviceName(
    baseHost({
      hostname: 'raspberrypi.local.',
      discoveryInfo: 'UPnP: Linux/5.0 UPnP/1.0 MiniDLNA/1.3',
      vendor: 'Raspberry Pi Trading Ltd.',
      deviceType: 'server',
      ports: [{ port: 80, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: 'Pi Dashboard', risk: 'normal', lastSeen: 0 }],
    })
  );
  assert.deepEqual(s, { name: 'raspberrypi', source: 'protocol', sourceLabel: 'mDNS / NetBIOS' });
});

test('suggestDeviceName falls back to SSDP/UPnP when hostname empty or equals IP', () => {
  const s = suggestDeviceName(
    baseHost({
      hostname: '192.168.0.10',
      discoveryInfo: 'mDNS: _http._tcp.local · UPnP: Linux/4.4 UPnP/1.0 MiniDLNA/1.2',
      ports: [{ port: 80, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: 'Media Server', risk: 'normal', lastSeen: 0 }],
    })
  );
  assert.deepEqual(s, { name: 'MiniDLNA', source: 'protocol', sourceLabel: 'SSDP / UPnP' });

  const ignored = suggestDeviceName(
    baseHost({
      discoveryInfo: 'UPnP: urn:schemas-upnp-org:device:Basic:1',
      ports: [{ port: 8080, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: 'Home Assistant', risk: 'normal', lastSeen: 0 }],
    })
  );
  assert.deepEqual(ignored, { name: 'Home Assistant', source: 'http', sourceLabel: 'HTTP 標題' });
});

test('suggestDeviceName skips generic HTTP titles and prefers web ports', () => {
  const s = suggestDeviceName(
    baseHost({
      ports: [
        { port: 9999, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: 'Other App', risk: 'normal', lastSeen: 0 },
        { port: 80, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: '404 Not Found', risk: 'normal', lastSeen: 0 },
        { port: 443, protocol: 'tcp', service: 'HTTPS', banner: '', httpTitle: 'Proxmox Virtual Environment', risk: 'normal', lastSeen: 0 },
      ],
    })
  );
  assert.deepEqual(s, { name: 'Proxmox Virtual Environment', source: 'http', sourceLabel: 'HTTP 標題' });

  const fallback = suggestDeviceName(
    baseHost({
      vendor: 'Apple, Inc.',
      deviceType: 'mobile',
      ports: [
        { port: 80, protocol: 'tcp', service: 'HTTP', banner: '', httpTitle: 'Welcome to nginx!', risk: 'normal', lastSeen: 0 },
      ],
    })
  );
  assert.deepEqual(fallback, { name: 'Apple 手機', source: 'vendor_type', sourceLabel: '廠商與類型' });
});

test('suggestDeviceName cleans corporate suffixes and avoids duplicates', () => {
  const asus = suggestDeviceName(baseHost({ vendor: 'ASUSTeK Computer Inc.', deviceType: 'router' }));
  assert.equal(asus?.name, 'ASUSTeK 路由器');

  const syn = suggestDeviceName(baseHost({ vendor: 'Synology Incorporated', deviceType: 'nas' }));
  assert.equal(syn?.name, 'Synology NAS');

  const vendorOnly = suggestDeviceName(baseHost({ vendor: 'Espressif Systems Co., Ltd.', deviceType: 'unknown' }));
  assert.equal(vendorOnly?.name, 'Espressif 裝置');

  const typeOnly = suggestDeviceName(baseHost({ vendor: '', deviceType: 'printer' }));
  assert.equal(typeOnly?.name, '印表機');

  assert.equal(suggestDeviceName(baseHost()), null);
});
