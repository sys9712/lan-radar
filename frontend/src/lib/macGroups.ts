import {
  Boxes,
  GitBranch,
  Layers,
  Link2,
  Network,
  Share2,
  Split,
  Workflow,
  type LucideIcon,
} from 'lucide-react';
import type { Host } from '../types/lan';

export interface MACGroupStyle {
  color: string;
  bg: string;
  bgHover: string;
  border: string;
  icon: LucideIcon;
}

export interface SharedMACGroup extends MACGroupStyle {
  mac: string;
  index: number; // 1-based group number
  label: string; // e.g. "#1"
  ips: string[];
  count: number;
}

const GROUP_PALETTES: MACGroupStyle[] = [
  {
    color: '#38BDF8',
    bg: 'rgba(56, 189, 248, 0.08)',
    bgHover: 'rgba(56, 189, 248, 0.16)',
    border: 'rgba(56, 189, 248, 0.45)',
    icon: Link2,
  },
  {
    color: '#F59E0B',
    bg: 'rgba(245, 158, 11, 0.08)',
    bgHover: 'rgba(245, 158, 11, 0.16)',
    border: 'rgba(245, 158, 11, 0.45)',
    icon: GitBranch,
  },
  {
    color: '#34D399',
    bg: 'rgba(52, 211, 153, 0.08)',
    bgHover: 'rgba(52, 211, 153, 0.16)',
    border: 'rgba(52, 211, 153, 0.45)',
    icon: Share2,
  },
  {
    color: '#FB7185',
    bg: 'rgba(251, 113, 133, 0.08)',
    bgHover: 'rgba(251, 113, 133, 0.16)',
    border: 'rgba(251, 113, 133, 0.45)',
    icon: Layers,
  },
  {
    color: '#2DD4BF',
    bg: 'rgba(45, 212, 191, 0.08)',
    bgHover: 'rgba(45, 212, 191, 0.16)',
    border: 'rgba(45, 212, 191, 0.45)',
    icon: Network,
  },
  {
    color: '#F97316',
    bg: 'rgba(249, 115, 22, 0.08)',
    bgHover: 'rgba(249, 115, 22, 0.16)',
    border: 'rgba(249, 115, 22, 0.45)',
    icon: Boxes,
  },
  {
    color: '#A3E635',
    bg: 'rgba(163, 230, 53, 0.08)',
    bgHover: 'rgba(163, 230, 53, 0.16)',
    border: 'rgba(163, 230, 53, 0.45)',
    icon: Split,
  },
  {
    color: '#60A5FA',
    bg: 'rgba(96, 165, 250, 0.08)',
    bgHover: 'rgba(96, 165, 250, 0.16)',
    border: 'rgba(96, 165, 250, 0.45)',
    icon: Workflow,
  },
];

export function normalizeMACKey(mac: string): string {
  return mac.trim().toUpperCase();
}

export function buildSharedMACGroups(hosts: Host[]): Map<string, SharedMACGroup> {
  const byMac = new Map<string, string[]>();
  for (const h of hosts) {
    const key = normalizeMACKey(h.mac || '');
    if (!key) continue;
    const list = byMac.get(key) ?? [];
    list.push(h.ip);
    byMac.set(key, list);
  }

  const sharedMacs = Array.from(byMac.entries())
    .filter(([, ips]) => ips.length >= 2)
    .sort(([a], [b]) => a.localeCompare(b));

  const groups = new Map<string, SharedMACGroup>();
  sharedMacs.forEach(([mac, ips], idx) => {
    const palette = GROUP_PALETTES[idx % GROUP_PALETTES.length];
    groups.set(mac, {
      ...palette,
      mac,
      index: idx + 1,
      label: `#${idx + 1}`,
      ips,
      count: ips.length,
    });
  });

  return groups;
}
