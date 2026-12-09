import type { RefObject } from 'react';
import { Radar, Search, ShieldAlert, ShieldCheck } from 'lucide-react';
import type { DeviceType, Host } from '../types/lan';
import {
  DEVICE_TYPE_META,
  DEVICE_TYPE_OPTIONS,
  getEffectiveDeviceType,
} from '../lib/deviceTypes';
import { Sparkline } from './Sparkline';

export type DeviceFilter = 'all' | 'online' | 'offline' | 'ports' | 'untrusted';

interface DeviceTableProps {
  hosts: Host[];
  selectedHostId: string | null;
  searchQuery: string;
  filter: DeviceFilter;
  typeFilter: 'all' | DeviceType;
  scanning: boolean;
  searchInputRef: RefObject<HTMLInputElement | null>;
  onSearchChange: (q: string) => void;
  onFilterChange: (f: DeviceFilter) => void;
  onTypeFilterChange: (t: 'all' | DeviceType) => void;
  onSelectHost: (hostId: string) => void;
  onStartScan: () => void;
  onTrustAll: () => void;
}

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

export function DeviceTable({
  hosts,
  selectedHostId,
  searchQuery,
  filter,
  typeFilter,
  scanning,
  searchInputRef,
  onSearchChange,
  onFilterChange,
  onTypeFilterChange,
  onSelectHost,
  onStartScan,
  onTrustAll,
}: DeviceTableProps) {
  const counts = {
    all: hosts.length,
    online: hosts.filter((h) => h.online).length,
    offline: hosts.filter((h) => !h.online).length,
    ports: hosts.filter((h) => h.online && h.ports.length > 0).length,
    untrusted: hosts.filter((h) => !h.trusted).length,
  };

  const q = searchQuery.trim().toLowerCase();
  const filtered = hosts.filter((h) => {
    const effType = getEffectiveDeviceType(h);
    if (filter === 'online' && !h.online) return false;
    if (filter === 'offline' && h.online) return false;
    if (filter === 'ports' && (!h.online || h.ports.length === 0)) return false;
    if (filter === 'untrusted' && h.trusted) return false;
    if (typeFilter !== 'all' && effType !== typeFilter) return false;
    if (!q) return true;
    const portStr = h.ports
      .map((p) => `${p.port} ${p.service} ${p.httpTitle ?? ''} ${p.tlsCn ?? ''}`)
      .join(' ')
      .toLowerCase();
    return (
      h.ip.toLowerCase().includes(q) ||
      h.mac.toLowerCase().includes(q) ||
      h.hostname.toLowerCase().includes(q) ||
      h.customName.toLowerCase().includes(q) ||
      h.vendor.toLowerCase().includes(q) ||
      h.note.toLowerCase().includes(q) ||
      h.discoveryInfo.toLowerCase().includes(q) ||
      DEVICE_TYPE_META[effType].label.toLowerCase().includes(q) ||
      portStr.includes(q)
    );
  });

  return (
    <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
      <div className="filter-bar">
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px', minWidth: 0 }}>
          <div className="search-box" style={{ width: '240px' }}>
            <Search size={14} className="search-box-icon" />
            <input
              ref={searchInputRef}
              type="text"
              className="search-input"
              value={searchQuery}
              onChange={(e) => onSearchChange(e.target.value)}
              placeholder="搜尋 IP、主機、種類、MAC、Port..."
              aria-label="搜尋裝置"
            />
            <span className="search-kbd">⌘K</span>
          </div>

          <select
            className="control-select"
            style={{ height: '30px', fontSize: '12px' }}
            value={typeFilter}
            onChange={(e) => onTypeFilterChange(e.target.value as 'all' | DeviceType)}
            aria-label="依設備種類篩選"
          >
            <option value="all">所有種類</option>
            {DEVICE_TYPE_OPTIONS.map((t) => (
              <option key={t} value={t}>
                {DEVICE_TYPE_META[t].label}
              </option>
            ))}
          </select>
        </div>

        <div className="filter-pills">
          {(
            [
              ['all', '全部', counts.all],
              ['online', '在線', counts.online],
              ['offline', '離線', counts.offline],
              ['ports', '有開放 Port', counts.ports],
              ['untrusted', '陌生未信任', counts.untrusted],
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
        </div>
      </div>

      {hosts.length === 0 ? (
        <div className="empty-state">
          <Radar size={36} style={{ color: 'var(--text-muted)' }} />
          <div style={{ fontSize: '15px', fontWeight: 600, color: 'var(--text-primary)' }}>
            尚未掃描任何內網裝置
          </div>
          <div style={{ maxWidth: '360px', fontSize: '12.5px' }}>
            確認上方目標網段（CIDR）後，點擊「立即掃描」即可探索區域網路內的所有電腦 IP、種類、MAC、延遲與開放 Port。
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
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          <div style={{ fontSize: '14px', fontWeight: 600, color: 'var(--text-primary)' }}>
            沒有符合篩選條件的裝置
          </div>
          <div style={{ fontSize: '12.5px' }}>請調整關鍵字或切換狀態 / 種類篩選條件。</div>
        </div>
      ) : (
        <div className="table-scroll">
          <table className="data-table">
            <thead>
              <tr>
                <th style={{ width: '70px' }}>狀態</th>
                <th style={{ width: '104px' }}>設備種類</th>
                <th style={{ width: '128px' }}>IP 位址</th>
                <th style={{ width: '175px' }}>主機名稱 / 信任</th>
                <th style={{ width: '180px' }}>MAC 與網卡廠商</th>
                <th style={{ width: '142px' }} className="align-right">
                  延遲 / 趨勢
                </th>
                <th>開放 Port 與服務</th>
                <th style={{ width: '82px' }} className="align-right">
                  最後在線
                </th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((h) => {
                const isSelected = h.id === selectedHostId;
                const effType = getEffectiveDeviceType(h);
                const meta = DEVICE_TYPE_META[effType];
                const TypeIcon = meta.icon;
                const displayName = h.customName || h.hostname || '—';
                const visiblePorts = h.ports.slice(0, 3);
                const extraCount = h.ports.length - visiblePorts.length;

                return (
                  <tr
                    key={h.id}
                    className={`${isSelected ? 'selected' : ''} ${!h.online ? 'offline-row' : ''}`}
                    onClick={() => onSelectHost(h.id)}
                  >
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
                    <td className="tabular-mono" style={{ fontWeight: 500 }}>
                      {h.ip}
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '6px', overflow: 'hidden' }}>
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
                        <span
                          style={{
                            fontWeight: h.customName ? 600 : 400,
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                          }}
                        >
                          {displayName}
                        </span>
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', flexDirection: 'column', lineHeight: 1.2 }}>
                        <span className="tabular-mono" style={{ fontSize: '11.5px' }}>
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
                          <Sparkline samples={h.latencyHistory} width={52} height={18} />
                        </div>
                      ) : (
                        <span className="tabular-mono" style={{ color: 'var(--text-muted)' }}>
                          —
                        </span>
                      )}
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
