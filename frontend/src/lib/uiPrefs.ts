import type { DeviceType, NavTab } from '../types/lan';
import type { DeviceFilter, SortDir, SortKey } from '../components/DeviceTable';

const STORAGE_KEY = 'lan-radar:ui-prefs:v1';

export interface UIPrefs {
  activeTab: NavTab;
  theme: 'dark' | 'light';
  deviceFilter: DeviceFilter;
  typeFilter: 'all' | DeviceType;
  subnetOnly: boolean;
  sortKey: SortKey;
  sortDir: SortDir;
}

const VALID_TABS = new Set<NavTab>(['devices', 'map', 'ports', 'alerts', 'wan', 'toolbox', 'settings']);
const VALID_THEMES = new Set<'dark' | 'light'>(['dark', 'light']);
const VALID_FILTERS = new Set<DeviceFilter>([
  'all',
  'online',
  'offline',
  'pinned',
  'recent',
  'ports',
  'untrusted',
]);
const VALID_TYPES = new Set<'all' | DeviceType>([
  'all',
  'router',
  'nas',
  'server',
  'windows',
  'mac',
  'mobile',
  'printer',
  'camera',
  'iot',
  'unknown',
]);
const VALID_SORT_KEYS = new Set<SortKey>([
  'status',
  'type',
  'ip',
  'name',
  'rtt',
  'uptime',
  'ports',
  'lastSeen',
]);
const VALID_SORT_DIRS = new Set<SortDir>(['asc', 'desc']);

const DEFAULT_PREFS: UIPrefs = {
  activeTab: 'devices',
  theme: 'dark',
  deviceFilter: 'all',
  typeFilter: 'all',
  subnetOnly: false,
  sortKey: 'ip',
  sortDir: 'asc',
};

export function loadUIPrefs(): UIPrefs {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return { ...DEFAULT_PREFS };
    const parsed = JSON.parse(raw) as Partial<Record<keyof UIPrefs, unknown>>;
    return {
      activeTab: VALID_TABS.has(parsed.activeTab as NavTab)
        ? (parsed.activeTab as NavTab)
        : DEFAULT_PREFS.activeTab,
      theme: VALID_THEMES.has(parsed.theme as 'dark' | 'light')
        ? (parsed.theme as 'dark' | 'light')
        : DEFAULT_PREFS.theme,
      deviceFilter: VALID_FILTERS.has(parsed.deviceFilter as DeviceFilter)
        ? (parsed.deviceFilter as DeviceFilter)
        : DEFAULT_PREFS.deviceFilter,
      typeFilter: VALID_TYPES.has(parsed.typeFilter as 'all' | DeviceType)
        ? (parsed.typeFilter as 'all' | DeviceType)
        : DEFAULT_PREFS.typeFilter,
      subnetOnly: typeof parsed.subnetOnly === 'boolean' ? parsed.subnetOnly : DEFAULT_PREFS.subnetOnly,
      sortKey: VALID_SORT_KEYS.has(parsed.sortKey as SortKey)
        ? (parsed.sortKey as SortKey)
        : DEFAULT_PREFS.sortKey,
      sortDir: VALID_SORT_DIRS.has(parsed.sortDir as SortDir)
        ? (parsed.sortDir as SortDir)
        : DEFAULT_PREFS.sortDir,
    };
  } catch {
    return { ...DEFAULT_PREFS };
  }
}

export function patchUIPrefs(partial: Partial<UIPrefs>): void {
  try {
    const next: UIPrefs = { ...loadUIPrefs(), ...partial };
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  } catch {
    // ignore storage quota/privacy mode errors
  }
}
