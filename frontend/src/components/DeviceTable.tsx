import { useEffect, useMemo, useRef, useState, type CSSProperties, type RefObject } from 'react';
import {
  ArrowDown,
  ArrowUp,
  Pin,
  Radar,
  Search,
  ShieldAlert,
  ShieldCheck,
  Trash2,
} from 'lucide-react';
import type { AlertEvent, DeviceType, Host, VLANProfile } from '../types/lan';
import {
  DEVICE_TYPE_META,
  DEVICE_TYPE_OPTIONS,
  getEffectiveDeviceType,
} from '../lib/deviceTypes';
import { scoreHostMatch } from '../lib/fuzzyMatch';
import { buildSharedMACGroups, normalizeMACKey } from '../lib/macGroups';
import { suggestDeviceName, type NameSuggestion } from '../lib/suggestName';
import { loadUIPrefs, patchUIPrefs } from '../lib/uiPrefs';
import { findMatchingVLAN } from '../lib/vlanMatch';
import { CustomSelect, type SelectOption } from './CustomSelect';
import { Sparkline } from './Sparkline';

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

interface DeviceTableProps {
  hosts: Host[];
  alerts: AlertEvent[];
  vlans: VLANProfile[];
  cidr: string;
  selectedHostId: string | null;
  searchQuery: string;
  filter: DeviceFilter;
  typeFilter: 'all' | DeviceType;
  subnetOnly: boolean;
  scanning: boolean;
  searchInputRef: RefObject<HTMLInputElement | null>;
  onSearchChange: (q: string) => void;
  onFilterChange: (f: DeviceFilter) => void;
  onTypeFilterChange: (t: 'all' | DeviceType) => void;
  onToggleSubnetOnly: () => void;
  onSelectHost: (hostId: string) => void;
  onOpenHost: (hostId: string) => void;
  onTogglePin: (hostId: string) => void;
  onStartScan: () => void;
  onTrustAll: () => void;
  onClearOffline: () => void;
}

const TYPE_FILTER_OPTIONS: SelectOption<'all' | DeviceType>[] = [
  { value: 'all', label: '所有種類' },
  ...DEVICE_TYPE_OPTIONS.map((t) => ({ value: t, label: DEVICE_TYPE_META[t].label })),
];

function getRttClass(rttMs: number, lossPct: number): string {
  if (lossPct > 0 || rttMs >= 150) return 'rtt-bad';
  if (rttMs >= 50) return 'rtt-warn';
  if (rttMs < 10) return 'rtt-good';
  return 'rtt-normal';
}

function formatRelativeTime(ts: number): string {
  if (!ts) return '—';
  const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
  if (diffSec < 60) return '剛剛';
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)} 分鐘前`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)} 小時前`;
  return new Date(ts).toLocaleDateString();
}

function ipToNum(ip: string): number {
  const parts = ip.split('.').map(Number);
  if (parts.length !== 4 || parts.some(Number.isNaN)) return 0;
  return (((parts[0] << 24) >>> 0) + (parts[1] << 16) + (parts[2] << 8) + parts[3]) >>> 0;
}

function getUptimePct(h: Host): number {
  if (!h.checksTotal || h.checksTotal <= 0) return h.online ? 100 : 0;
  return Math.round((h.checksOnline / h.checksTotal) * 100);
}

function extractSubnetPrefix(cidr: string): string {
  const ip = cidr.split('/')[0]?.trim() || '';
  const parts = ip.split('.');
  if (parts.length === 4) {
    return `${parts[0]}.${parts[1]}.${parts[2]}.`;
  }
  return '';
}

export function DeviceTable({
  hosts,
  alerts,
  vlans,
  cidr,
  selectedHostId,
  searchQuery,
  filter,
  typeFilter,
  subnetOnly,
  scanning,
  searchInputRef,
  onSearchChange,
  onFilterChange,
  onTypeFilterChange,
  onToggleSubnetOnly,
  onSelectHost,
  onOpenHost,
  onTogglePin,
  onStartScan,
  onTrustAll,
  onClearOffline,
}: DeviceTableProps) {
  const initialPrefsRef = useRef<ReturnType<typeof loadUIPrefs> | null>(null);
  if (!initialPrefsRef.current) {
    initialPrefsRef.current = loadUIPrefs();
  }
  const [sortKey, setSortKey] = useState<SortKey>(initialPrefsRef.current.sortKey);
  const [sortDir, setSortDir] = useState<SortDir>(initialPrefsRef.current.sortDir);
  const [vlanFilter, setVlanFilter] = useState<string>('all');
  const [focusedHostId, setFocusedHostId] = useState<string | null>(null);
  const tbodyRef = useRef<HTMLTableSectionElement | null>(null);

  const subnetPrefix = useMemo(() => extractSubnetPrefix(cidr), [cidr]);
  const sharedMACGroups = useMemo(() => buildSharedMACGroups(hosts), [hosts]);

  const vlanFilterOptions = useMemo<SelectOption<string>[]>(
    () => [
      { value: 'all', label: '所有 VLAN' },
      ...vlans.map((v) => ({ value: v.id, label: `VLAN ${v.vlanId} · ${v.name}` })),
    ],
    [vlans]
  );

  const recentChangedIds = useMemo(() => {
    const cutoff = Date.now() - 86_400_000;
    const ids = new Set<string>();
    for (const h of hosts) {
      if (h.firstSeen >= cutoff) ids.add(h.id);
    }
    for (const a of alerts) {
      if (a.timestamp >= cutoff && a.hostId) ids.add(a.hostId);
    }
    return ids;
  }, [hosts, alerts]);

  const suggestions = useMemo(() => {
    const map = new Map<string, NameSuggestion | null>();
    for (const h of hosts) {
      map.set(h.id, suggestDeviceName(h));
    }
    return map;
  }, [hosts]);

  const scopedHosts = useMemo(() => {
    let list = hosts;
    if (subnetOnly && subnetPrefix) {
      list = list.filter((h) => h.ip.startsWith(subnetPrefix));
    }
    if (vlanFilter !== 'all') {
      list = list.filter((h) => findMatchingVLAN(h.ip, vlans)?.id === vlanFilter);
    }
    return list;
  }, [hosts, subnetOnly, subnetPrefix, vlanFilter, vlans]);

  const counts = {
    all: scopedHosts.length,
    online: scopedHosts.filter((h) => h.online).length,
    offline: scopedHosts.filter((h) => !h.online).length,
    pinned: scopedHosts.filter((h) => h.pinned).length,
    recent: scopedHosts.filter((h) => recentChangedIds.has(h.id)).length,
    ports: scopedHosts.filter((h) => h.online && h.ports.length > 0).length,
    untrusted: scopedHosts.filter((h) => !h.trusted).length,
    removableOffline: scopedHosts.filter((h) => !h.online && !h.pinned).length,
  };

  const handleSort = (key: SortKey) => {
    let nextKey = key;
    let nextDir: SortDir;
    if (sortKey === key) {
      nextDir = sortDir === 'asc' ? 'desc' : 'asc';
    } else {
      nextKey = key;
      nextDir = key === 'rtt' || key === 'ports' || key === 'lastSeen' ? 'desc' : 'asc';
    }
    setSortKey(nextKey);
    setSortDir(nextDir);
    patchUIPrefs({ sortKey: nextKey, sortDir: nextDir });
  };

  const q = searchQuery.trim().toLowerCase();
  const filteredAndSorted = useMemo(() => {
    const entries: Array<{ host: Host; score: number; tier: number }> = [];
    for (const h of scopedHosts) {
      const effType = getEffectiveDeviceType(h);
      if (filter === 'online' && !h.online) continue;
      if (filter === 'offline' && h.online) continue;
      if (filter === 'ports' && (!h.online || h.ports.length === 0)) continue;
      if (filter === 'untrusted' && h.trusted) continue;
      if (filter === 'pinned' && !h.pinned) continue;
      if (filter === 'recent' && !recentChangedIds.has(h.id)) continue;
      if (typeFilter !== 'all' && effType !== typeFilter) continue;

      if (!q) {
        entries.push({ host: h, score: 1, tier: 4 });
        continue;
      }

      const fields = [
        h.customName,
        suggestions.get(h.id)?.name ?? '',
        h.hostname,
        h.ip,
        h.mac,
        h.vendor,
        h.note,
        h.discoveryInfo,
        DEVICE_TYPE_META[effType].label,
        ...h.ports.map((p) => `${p.port} ${p.service} ${p.httpTitle ?? ''} ${p.tlsCn ?? ''}`),
      ];
      const match = scoreHostMatch(fields, q);
      if (match.tier > 0) {
        entries.push({ host: h, score: match.score, tier: match.tier });
      }
    }

    const dir = sortDir === 'asc' ? 1 : -1;
    entries.sort((ea, eb) => {
      if (q) {
        if (ea.tier !== eb.tier) return eb.tier - ea.tier;
        if (ea.tier === 1 && ea.score !== eb.score) return eb.score - ea.score;
      }
      const a = ea.host;
      const b = eb.host;

      // Pinned hosts always stay at top
      if (a.pinned !== b.pinned) return a.pinned ? -1 : 1;

      switch (sortKey) {
        case 'status':
          return (Number(b.online) - Number(a.online)) * dir;
        case 'type':
          return getEffectiveDeviceType(a).localeCompare(getEffectiveDeviceType(b)) * dir;
        case 'ip':
          if (a.online !== b.online && sortDir === 'asc') {
            return a.online ? -1 : 1;
          }
          return (ipToNum(a.ip) - ipToNum(b.ip)) * dir;
        case 'name': {
          const na = (a.customName || suggestions.get(a.id)?.name || a.hostname || a.ip).toLowerCase();
          const nb = (b.customName || suggestions.get(b.id)?.name || b.hostname || b.ip).toLowerCase();
          return na.localeCompare(nb) * dir;
        }
        case 'rtt': {
          const ra = a.online ? a.rttMs : Number.MAX_SAFE_INTEGER;
          const rb = b.online ? b.rttMs : Number.MAX_SAFE_INTEGER;
          return (ra - rb) * dir;
        }
        case 'uptime':
          return (getUptimePct(a) - getUptimePct(b)) * dir;
        case 'ports':
          return (a.ports.length - b.ports.length) * dir;
        case 'lastSeen':
          return (a.lastSeen - b.lastSeen) * dir;
        default:
          return 0;
      }
    });

    return entries.map((e) => e.host);
  }, [scopedHosts, filter, typeFilter, q, sortKey, sortDir, recentChangedIds, suggestions]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return;
      if (document.querySelector('.custom-select-menu')) return;

      const active = document.activeElement;
      const inOtherInput =
        active?.tagName === 'TEXTAREA' ||
        active?.tagName === 'SELECT' ||
        (active?.tagName === 'INPUT' && active !== searchInputRef.current);
      if (inOtherInput) return;

      if (e.key === 'Escape') {
        if (!selectedHostId && !searchQuery && focusedHostId && active !== searchInputRef.current) {
          setFocusedHostId(null);
        }
        return;
      }

      if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && filteredAndSorted.length > 0) {
        e.preventDefault();
        const curId = focusedHostId ?? selectedHostId;
        const idx = filteredAndSorted.findIndex((h) => h.id === curId);
        const nextIdx =
          e.key === 'ArrowDown'
            ? idx < 0
              ? 0
              : Math.min(filteredAndSorted.length - 1, idx + 1)
            : idx <= 0
              ? 0
              : idx - 1;
        const nextId = filteredAndSorted[nextIdx].id;
        setFocusedHostId(nextId);
        const rows = tbodyRef.current?.querySelectorAll('tr[data-host-id]');
        if (rows) {
          for (const row of rows) {
            if ((row as HTMLElement).dataset.hostId === nextId) {
              row.scrollIntoView({ block: 'nearest' });
              break;
            }
          }
        }
        return;
      }

      if (e.key === 'Enter' && filteredAndSorted.length > 0) {
        if (active?.tagName === 'BUTTON' || active?.tagName === 'A') return;
        const hasFocused = focusedHostId && filteredAndSorted.some((h) => h.id === focusedHostId);
        const targetId = hasFocused
          ? focusedHostId
          : active === searchInputRef.current
            ? filteredAndSorted[0].id
            : null;
        if (targetId) {
          e.preventDefault();
          setFocusedHostId(targetId);
          onOpenHost(targetId);
        }
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [filteredAndSorted, focusedHostId, selectedHostId, searchQuery, searchInputRef, onOpenHost]);

  const renderSortIcon = (key: SortKey) => {
    if (sortKey !== key) return null;
    return sortDir === 'asc' ? <ArrowUp size={11} /> : <ArrowDown size={11} />;
  };

  return (
    <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
      <div className="filter-bar" style={{ flexWrap: 'wrap', height: 'auto', padding: '7px 14px', gap: '8px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px', minWidth: 0 }}>
          <div className="search-box" style={{ width: '215px' }}>
            <Search size={14} className="search-box-icon" />
            <input
              ref={searchInputRef}
              type="text"
              className="search-input"
              value={searchQuery}
              onChange={(e) => onSearchChange(e.target.value)}
              placeholder="搜尋 IP、主機、種類、MAC..."
              aria-label="搜尋裝置"
            />
            <span className="search-kbd">⌘K</span>
          </div>

          <CustomSelect
            value={typeFilter}
            options={TYPE_FILTER_OPTIONS}
            onChange={onTypeFilterChange}
            ariaLabel="依設備種類篩選"
            compact
            minWidth={122}
          />

          {vlans.length > 0 && (
            <CustomSelect
              value={vlanFilter}
              options={vlanFilterOptions}
              onChange={setVlanFilter}
              ariaLabel="依 VLAN 篩選"
              compact
              minWidth={128}
            />
          )}

          <button
            type="button"
            className={`filter-pill ${subnetOnly ? 'active' : ''}`}
            onClick={onToggleSubnetOnly}
            title="切換只顯示目前目標網段或顯示所有歷史網段"
          >
            {subnetOnly ? '僅目前網段' : '全部網段'}
          </button>
        </div>

        <div className="filter-pills" style={{ flexWrap: 'wrap' }}>
          {(
            [
              ['all', '全部', counts.all],
              ['online', '在線', counts.online],
              ['offline', '離線', counts.offline],
              ['pinned', '已釘選', counts.pinned],
              ['recent', '最近變動', counts.recent],
              ['ports', '有埠', counts.ports],
              ['untrusted', '陌生', counts.untrusted],
            ] as const
          ).map(([key, label, count]) => (
            <button
              key={key}
              type="button"
              className={`filter-pill ${filter === key ? 'active' : ''} ${
                key === 'untrusted' && count > 0 ? 'pill-warn' : ''
              }`}
              onClick={() => onFilterChange(key)}
            >
              <span>{label}</span>
              <span className="tabular-mono" style={{ opacity: 0.78 }}>
                {count}
              </span>
            </button>
          ))}

          {counts.untrusted > 0 && (
            <button
              type="button"
              className="btn btn-sm"
              onClick={onTrustAll}
              title="將目前清單中的所有裝置標記為已信任"
            >
              <ShieldCheck size={13} style={{ color: 'var(--status-online)' }} />
              全部信任
            </button>
          )}

          {counts.removableOffline > 0 && (
            <button
              type="button"
              className="btn btn-sm"
              onClick={onClearOffline}
              title="清除所有未釘選的離線舊裝置紀錄"
            >
              <Trash2 size={12} />
              清理離線
            </button>
          )}
        </div>
      </div>

      {hosts.length === 0 ? (
        <div className="empty-state">
          <Radar size={36} style={{ color: 'var(--text-muted)' }} />
          <div style={{ fontSize: '15px', fontWeight: 600, color: 'var(--text-primary)' }}>
            尚未掃描任何內網裝置
          </div>
          <div style={{ maxWidth: '360px', fontSize: '12.5px' }}>
            確認上方目標網段（CIDR）後，點擊「立即掃描」即可即時串流顯示所有電腦 IP、種類、MAC、延遲與開放 Port。
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={onStartScan}
            disabled={scanning}
            style={{ marginTop: '6px' }}
          >
            立即開始首次掃描
          </button>
        </div>
      ) : filteredAndSorted.length === 0 ? (
        <div className="empty-state">
          <div style={{ fontSize: '14px', fontWeight: 600, color: 'var(--text-primary)' }}>
            沒有符合篩選條件的裝置
          </div>
          <div style={{ fontSize: '12.5px' }}>請調整關鍵字、網段範圍或狀態 / 種類 / VLAN 篩選條件。</div>
        </div>
      ) : (
        <div className="table-scroll">
          <table className="data-table">
            <thead>
              <tr>
                <th style={{ width: '32px' }} title="釘選重要主機置頂" />
                <th style={{ width: '64px' }} className="sortable-th" onClick={() => handleSort('status')}>
                  <span className="th-inner">狀態 {renderSortIcon('status')}</span>
                </th>
                <th style={{ width: '88px' }} className="sortable-th" onClick={() => handleSort('type')}>
                  <span className="th-inner">種類 {renderSortIcon('type')}</span>
                </th>
                <th style={{ width: '192px' }} className="sortable-th" onClick={() => handleSort('ip')}>
                  <span className="th-inner">IP 位址 {renderSortIcon('ip')}</span>
                </th>
                <th style={{ width: '175px' }} className="sortable-th" onClick={() => handleSort('name')}>
                  <span className="th-inner">主機名稱 / 信任 {renderSortIcon('name')}</span>
                </th>
                <th style={{ width: '160px' }}>MAC 與網卡廠商</th>
                <th style={{ width: '126px' }} className="align-right sortable-th" onClick={() => handleSort('rtt')}>
                  <span className="th-inner">延遲 / 趨勢 {renderSortIcon('rtt')}</span>
                </th>
                <th style={{ width: '60px' }} className="align-right sortable-th" onClick={() => handleSort('uptime')}>
                  <span className="th-inner">可用率 {renderSortIcon('uptime')}</span>
                </th>
                <th className="sortable-th" onClick={() => handleSort('ports')}>
                  <span className="th-inner">開放 Port {renderSortIcon('ports')}</span>
                </th>
                <th style={{ width: '74px' }} className="align-right sortable-th" onClick={() => handleSort('lastSeen')}>
                  <span className="th-inner">最後在線 {renderSortIcon('lastSeen')}</span>
                </th>
              </tr>
            </thead>
            <tbody ref={tbodyRef}>
              {filteredAndSorted.map((h) => {
                const isSelected = h.id === selectedHostId;
                const isFocused = h.id === focusedHostId;
                const effType = getEffectiveDeviceType(h);
                const meta = DEVICE_TYPE_META[effType];
                const TypeIcon = meta.icon;
                const suggestion = suggestions.get(h.id);
                const visiblePorts = h.ports.slice(0, 3);
                const extraCount = h.ports.length - visiblePorts.length;
                const uptime = getUptimePct(h);
                const matchedVLAN = findMatchingVLAN(h.ip, vlans);
                const macGroup = h.mac ? sharedMACGroups.get(normalizeMACKey(h.mac)) : undefined;
                const GroupIcon = macGroup?.icon;
                const rowStyle = macGroup
                  ? ({
                      '--mac-group-color': macGroup.color,
                      '--mac-group-bg': macGroup.bg,
                      '--mac-group-bg-hover': macGroup.bgHover,
                      '--mac-group-border': macGroup.border,
                    } as CSSProperties)
                  : undefined;

                return (
                  <tr
                    key={h.id}
                    data-host-id={h.id}
                    className={`${isSelected ? 'selected' : ''} ${isFocused ? 'kbd-focused' : ''} ${!h.online ? 'offline-row' : ''} ${
                      macGroup ? 'shared-mac-row' : ''
                    }`}
                    style={rowStyle}
                    onClick={() => {
                      setFocusedHostId(h.id);
                      onSelectHost(h.id);
                    }}
                  >
                    <td style={{ padding: '0 6px' }}>
                      <button
                        type="button"
                        className={`pin-btn ${h.pinned ? 'pinned' : ''}`}
                        title={h.pinned ? '取消釘選' : '釘選為重要主機（置頂與專屬離線告警）'}
                        aria-label={h.pinned ? '取消釘選' : '釘選主機'}
                        onClick={(e) => {
                          e.stopPropagation();
                          onTogglePin(h.id);
                        }}
                      >
                        <Pin size={12} fill={h.pinned ? 'currentColor' : 'none'} />
                      </button>
                    </td>
                    <td>
                      <span className="status-cell">
                        <span className={`status-dot ${h.online ? 'online' : 'offline'}`} />
                        <span>{h.online ? '在線' : '離線'}</span>
                      </span>
                    </td>
                    <td>
                      <span className="device-type-chip" title={meta.label}>
                        <TypeIcon size={13} />
                        <span>{meta.short}</span>
                      </span>
                    </td>
                    <td
                      className="tabular-mono"
                      style={{
                        fontSize: '14.5px',
                        fontWeight: 600,
                        letterSpacing: '-0.01em',
                        color: 'var(--text-primary)',
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                        <span>{h.ip}</span>
                        {macGroup && GroupIcon && (
                          <button
                            type="button"
                            className="mac-group-badge"
                            title={`同 MAC 群組 ${macGroup.label}（共 ${macGroup.count} 個 IP：${macGroup.ips.join(', ')}）— 點擊篩選此 MAC`}
                            onClick={(e) => {
                              e.stopPropagation();
                              onSearchChange(
                                searchQuery.trim().toUpperCase() === macGroup.mac ? '' : macGroup.mac
                              );
                            }}
                          >
                            <GroupIcon size={11} />
                            <span>{macGroup.label}</span>
                          </button>
                        )}
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '5px', overflow: 'hidden' }}>
                        {!h.trusted ? (
                          <span
                            title="未信任陌生裝置（點擊詳情可標記為已信任）"
                            style={{ color: 'var(--status-warning)', flexShrink: 0, display: 'inline-flex' }}
                          >
                            <ShieldAlert size={13} />
                          </span>
                        ) : (
                          <span
                            title="已信任裝置"
                            style={{ color: 'var(--status-online)', flexShrink: 0, display: 'inline-flex', opacity: 0.85 }}
                          >
                            <ShieldCheck size={13} />
                          </span>
                        )}
                        {matchedVLAN && (
                          <span
                            className="vlan-tag"
                            style={{
                              background: `${matchedVLAN.color}22`,
                              color: matchedVLAN.color,
                              borderColor: `${matchedVLAN.color}55`,
                            }}
                            title={`VLAN ${matchedVLAN.vlanId} · ${matchedVLAN.name} (${matchedVLAN.cidr})`}
                          >
                            V{matchedVLAN.vlanId}
                          </span>
                        )}
                        {h.customName ? (
                          <span
                            style={{
                              fontWeight: 600,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                            }}
                          >
                            {h.customName}
                          </span>
                        ) : suggestion ? (
                          <span
                            className="suggested-name"
                            style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}
                            title={`自動建議名稱（來源：${suggestion.sourceLabel}）— 點擊詳情可一鍵採用`}
                          >
                            {suggestion.name}
                          </span>
                        ) : (
                          <span style={{ color: 'var(--text-muted)' }}>—</span>
                        )}
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', flexDirection: 'column', lineHeight: 1.2 }}>
                        <span
                          className="tabular-mono"
                          style={{
                            fontSize: '11.5px',
                            color: macGroup ? macGroup.color : undefined,
                            fontWeight: macGroup ? 600 : undefined,
                          }}
                        >
                          {h.mac || '—'}
                        </span>
                        <span
                          style={{
                            fontSize: '11px',
                            color: 'var(--text-muted)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                          }}
                        >
                          {h.vendor || '未知廠商'}
                        </span>
                      </div>
                    </td>
                    <td className="align-right">
                      {h.online ? (
                        <div className="rtt-cell">
                          <span className={`tabular-mono ${getRttClass(h.rttMs, h.lossPct)}`}>
                            {h.rttMs.toFixed(1)} ms
                          </span>
                          <Sparkline samples={h.latencyHistory} width={48} height={18} />
                        </div>
                      ) : (
                        <span className="tabular-mono" style={{ color: 'var(--text-muted)' }}>
                          —
                        </span>
                      )}
                    </td>
                    <td
                      className="align-right tabular-mono"
                      style={{
                        fontSize: '11.5px',
                        color:
                          uptime >= 95
                            ? 'var(--status-online)'
                            : uptime >= 70
                              ? 'var(--status-warning)'
                              : 'var(--text-muted)',
                      }}
                      title={`歷史在線 ${h.checksOnline || (h.online ? 1 : 0)} / ${h.checksTotal || 1} 次掃描`}
                    >
                      {uptime}%
                    </td>
                    <td>
                      <div className="port-list-inline">
                        {visiblePorts.length === 0 ? (
                          <span style={{ color: 'var(--text-muted)', fontSize: '12px' }}>無開放埠</span>
                        ) : (
                          <>
                            {visiblePorts.map((p) => (
                              <span
                                key={p.port}
                                className={`port-pill ${p.risk === 'sensitive' ? 'sensitive' : ''}`}
                                title={
                                  p.httpTitle
                                    ? `${p.port}/${p.service} — ${p.httpTitle}`
                                    : p.banner
                                      ? `${p.port}/${p.service} — ${p.banner}`
                                      : `${p.port}/${p.service}`
                                }
                              >
                                {p.risk === 'sensitive' && <span className="port-pill-dot" />}
                                <span>{p.port}</span>
                                <span className="port-pill-svc">{p.service}</span>
                              </span>
                            ))}
                            {extraCount > 0 && (
                              <span className="port-pill port-pill-more">+{extraCount}</span>
                            )}
                          </>
                        )}
                      </div>
                    </td>
                    <td
                      className="align-right tabular-mono"
                      style={{ fontSize: '11.5px', color: 'var(--text-muted)' }}
                    >
                      {formatRelativeTime(h.lastSeen)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
