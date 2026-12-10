import type { VLANProfile } from '../types/lan';

function ipv4ToUint32(ip: string): number | null {
  const parts = ip.trim().split('.');
  if (parts.length !== 4) return null;
  let num = 0;
  for (const p of parts) {
    const n = Number(p);
    if (!Number.isInteger(n) || n < 0 || n > 255) return null;
    num = ((num << 8) | n) >>> 0;
  }
  return num;
}

export function ipInCIDR(ip: string, cidr: string): boolean {
  const [netStr, prefixStr] = cidr.split('/');
  if (!netStr || !prefixStr) return false;
  const ipNum = ipv4ToUint32(ip);
  const netNum = ipv4ToUint32(netStr);
  const prefix = Number(prefixStr);
  if (ipNum === null || netNum === null || !Number.isInteger(prefix) || prefix < 0 || prefix > 32) {
    return false;
  }
  if (prefix === 0) return true;
  const mask = (0xffffffff << (32 - prefix)) >>> 0;
  return (ipNum & mask) === (netNum & mask);
}

export function findMatchingVLAN(ip: string, vlans: VLANProfile[]): VLANProfile | null {
  if (!ip || vlans.length === 0) return null;
  // Prefer most specific prefix match if overlapping
  let best: VLANProfile | null = null;
  let bestPrefix = -1;
  for (const v of vlans) {
    if (ipInCIDR(ip, v.cidr)) {
      const prefix = Number(v.cidr.split('/')[1] ?? 0);
      if (prefix > bestPrefix) {
        best = v;
        bestPrefix = prefix;
      }
    }
  }
  return best;
}
